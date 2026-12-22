package main

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

func values(name, age, city string, terms bool) url.Values {
	v := url.Values{"Name": {name}, "Age": {age}, "Address.City": {city}, "Password": {"correct horse"}, "Newsletter": {"true"}}
	if terms {
		v.Set("Terms", "true")
	}
	return v
}

// TestPage: the form posts to the page itself.
func TestPage(t *testing.T) {
	page := uitest.New(t, Handler()).Get("/")
	if page.Status != 200 || !strings.Contains(page.Body, `<form method="post" action="/?_form=forms.signUp"`) {
		t.Errorf("%d\n%s", page.Status, page.Body)
	}
}

// flashCookie reports whether setCookie is the Set-Cookie of the welcome
// flash for linus: its value ends in a tag made with the process's key, so
// only the parts around the tag are fixed.
func flashCookie(setCookie string) bool {
	return strings.HasPrefix(setCookie, "__Host-flash=success%3AWelcome%2C+linus%21+Newsletter%3A+yes|") &&
		strings.HasSuffix(setCookie, "; Path=/; Max-Age=60; HttpOnly; Secure; SameSite=Lax")
}

// TestWithoutJavaScript: success is a redirect that carries the flash, a
// failure the page again with 422, the errors next to the fields and the
// input kept.
func TestWithoutJavaScript(t *testing.T) {
	c := uitest.New(t, Handler())
	answer := c.Submit("/", signUp, values("linus", "042", "Lisbon", true))
	if answer.Status != http.StatusSeeOther || answer.Redirect() != "/" || !flashCookie(answer.Header.Get("Set-Cookie")) {
		t.Errorf("success: %d %v", answer.Status, answer.Header)
	}
	answer = c.Submit("/", signUp, values("linus", "12", "", false))
	for _, want := range []string{"must be from 13 to 150", "is required", "must be accepted", `value="linus"`, `value="12"`} {
		if answer.Status != 422 || !strings.Contains(answer.Body, want) {
			t.Errorf("failure: %d, no %q in\n%s", answer.Status, want, answer.Body)
		}
	}
	// A number that does not parse: the function does not run.
	if answer := c.Submit("/", signUp, values("linus", "abc", "Lisbon", true)); answer.Status != 422 || !strings.Contains(answer.Body, "is not a whole number") {
		t.Errorf("not a number: %d", answer.Status)
	}
}

// TestFieldHelper: the page rendered again for a 422 marks the field in
// error, whose aria-describedby names its error element; a field without an
// error has neither; the explicit City keeps its value; the password, a
// sensitive field, never comes back.
func TestFieldHelper(t *testing.T) {
	c := uitest.New(t, Handler())
	sent := values("", "42", "Lisbon", true)
	sent.Set("Password", "hunter2")
	answer := c.Submit("/", signUp, sent)
	body := answer.Clean()
	for _, want := range []string{
		`<input name="Name" aria-invalid="true" aria-describedby="ts:forms.signUp:Name" autocomplete="name">`,
		`<span class="name-error" aria-live="polite" id="ts:forms.signUp:Name">is required, at most 40 characters</span>`,
		`<input type="number" name="Age" value="42">`,
		`<input name="Address.City" value="Lisbon">`,
		`<input type="password" name="Password" aria-invalid="true" aria-describedby="passwordHint ts:forms.signUp:Password" autocomplete="new-password">`,
		`<input type="checkbox" value="true" name="Terms" checked>`,
	} {
		if answer.Status != 422 || !strings.Contains(body, want) {
			t.Errorf("%d: no %s in\n%s", answer.Status, want, body)
		}
	}
	if strings.Contains(answer.Body, "hunter2") {
		t.Error("the password came back")
	}
}

// TestNewsletter: a choice that must be made is a *bool. The placeholder
// sent (nothing) is refused at the field and the select shows it again; "no"
// is a choice, which the welcome names, as does "yes"; a text no option holds
// shows the placeholder again.
func TestNewsletter(t *testing.T) {
	c := uitest.New(t, Handler())
	const placeholder = `<option value="" disabled selected>Choose…</option>`
	sent := values("linus", "42", "Lisbon", true)
	sent.Del("Newsletter")
	answer := c.Submit("/", signUp, sent)
	if answer.Status != 422 || !strings.Contains(answer.Clean(), placeholder) || strings.Contains(answer.Clean(), `value="true" selected`) ||
		!strings.Contains(answer.Clean(), `<span class="newsletter-error" aria-live="polite" id="ts:forms.signUp:Newsletter">choose yes or no</span>`) {
		t.Errorf("not chosen: %d\n%s", answer.Status, answer.Clean())
	}
	if errs := c.Submit("/", signUp, sent, uitest.InPlace()).FormErrors(); !maps.Equal(errs, map[string]string{"Newsletter": "choose yes or no"}) {
		t.Errorf("in place: %v", errs)
	}
	sent.Set("Newsletter", "maybe")
	if answer := c.Submit("/", signUp, sent); answer.Status != 422 || !strings.Contains(answer.Clean(), placeholder) {
		t.Errorf("maybe: %d\n%s", answer.Status, answer.Clean())
	}
	for _, tc := range []struct{ sent, welcome string }{{"false", "no"}, {"true", "yes"}} {
		sent.Set("Newsletter", tc.sent)
		answer := c.Submit("/", signUp, sent)
		if _, text := answer.Flash(); answer.Status != http.StatusSeeOther || text != "Welcome, linus! Newsletter: "+tc.welcome {
			t.Errorf("%s: %d %q", tc.sent, answer.Status, text)
		}
	}
	// A failure for another field keeps the choice made.
	sent.Set("Newsletter", "false")
	sent.Set("Age", "5")
	answer = c.Submit("/", signUp, sent)
	if want := `<option value="false" selected>no</option>`; answer.Status != 422 || !strings.Contains(answer.Clean(), want) {
		t.Errorf("kept: no %s in\n%s", want, answer.Clean())
	}
}

// TestInPlace: with JavaScript, success is the redirect answer and a
// failure the errors alone.
func TestInPlace(t *testing.T) {
	c := uitest.New(t, Handler())
	if answer := c.Submit("/", signUp, values("linus", "42", "Lisbon", true), uitest.InPlace()); answer.Status != http.StatusNoContent || answer.Redirect() != "/" ||
		!flashCookie(answer.Header.Get("Set-Cookie")) {
		t.Errorf("success: %d %v", answer.Status, answer.Header)
	}
	if answer := c.Submit("/", signUp, values("ada", "42", "Lisbon", true), uitest.InPlace()); answer.Status != 422 ||
		!maps.Equal(answer.FormErrors(), map[string]string{"": "This name is taken: try another."}) {
		t.Errorf("failure: %d %q", answer.Status, answer.Body)
	}
}

// TestRefused: what the framework refuses before the function runs.
func TestRefused(t *testing.T) {
	c := uitest.New(t, Handler())
	for _, tc := range []struct {
		what, body, header, value string
		status                    int
	}{
		{"from another site", values("linus", "42", "Lisbon", true).Encode(), "Sec-Fetch-Site", "cross-site", http.StatusForbidden},
		{"a field the form does not have", "Emial=x", "", "", http.StatusBadRequest},
		{"a file upload", "x", "Content-Type", "multipart/form-data; boundary=x", http.StatusUnsupportedMediaType},
	} {
		r := httptest.NewRequest(http.MethodPost, "/?_form=forms.signUp", strings.NewReader(tc.body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		if tc.header != "" {
			r.Header.Set(tc.header, tc.value)
		}
		if answer := c.Do(r); answer.Status != tc.status {
			t.Errorf("%s: %d, want %d", tc.what, answer.Status, tc.status)
		}
	}
}

// TestFlashShownOnce: the page after the redirect shows the flash, deletes
// its cookie and is not stored; the next page shows none.
func TestFlashShownOnce(t *testing.T) {
	c := uitest.New(t, Handler())
	c.SetCookie("flash", "success:Welcome, linus! Newsletter: yes")
	page := c.Get("/")
	if !strings.Contains(page.Body, `<p class="flash flash-success" role="status">Welcome, linus! Newsletter: yes</p>`) ||
		page.Header.Get("Cache-Control") != "private, no-store" || !strings.HasPrefix(page.Header.Get("Set-Cookie"), "__Host-flash=; Path=/; Max-Age=0;") {
		t.Errorf("with the flash: %v\n%s", page.Header, page.Body)
	}
	page = c.Get("/")
	if strings.Contains(page.Body, `class="flash`) || page.Header.Get("Cache-Control") != "private, no-cache" || page.Header.Get("Set-Cookie") != "" {
		t.Errorf("without: %v", page.Header)
	}
}

// TestDialogStays: the dialog's form stays on the page in place, renders
// the list again and carries the flash in a header, no cookie; without
// JavaScript it goes back to the page with the flash's cookie. A name on
// the list is refused. The page's toast is on.Flash's.
func TestDialogStays(t *testing.T) {
	emptyList(t)
	c := uitest.New(t, Handler())
	answer := c.Submit("/", addItem, url.Values{"Name": {"Tea"}}, uitest.InPlace())
	stayed, keep := answer.Stayed()
	kind, text := answer.Flash()
	events := answer.Emitted()
	if answer.Status != http.StatusNoContent || !stayed || keep || !answer.Refreshes(itemList) ||
		kind != "success" || text != "Added Tea." || len(events) != 1 || events[0] != (uitest.Event{Name: "app:added", Detail: "Tea"}) || answer.Header.Get("Set-Cookie") != "" {
		t.Errorf("in place: %d %v", answer.Status, answer.Header)
	}
	// Showing the list: the stay answer carries its new content.
	list := c.Get("/").Shard(itemList, 1)
	shown := c.Showing(list).Submit("/", addItem, url.Values{"Name": {"Rice"}}, uitest.InPlace())
	if stayed, _ := shown.Stayed(); !stayed || shown.Rendered(list) == nil || !strings.Contains(shown.Rendered(list).Clean(), "<li>Tea</li><li>Rice</li>") {
		t.Errorf("showing the list: %d %q", shown.Status, shown.Body)
	}
	answer = c.Submit("/", addItem, url.Values{"Name": {"Milk"}})
	kind, text = answer.Flash()
	if answer.Status != http.StatusSeeOther || answer.Redirect() != "/" || kind != "success" || text != "Added Milk." ||
		!strings.HasPrefix(answer.Header.Get("Set-Cookie"), "__Host-flash=success%3AAdded+Milk.|") || answer.Header.Get("X-Templstack-Flash") != "" {
		t.Errorf("document: %d %v", answer.Status, answer.Header)
	}
	if answer := c.Submit("/", addItem, url.Values{"Name": {"Tea"}}, uitest.InPlace()); answer.Status != 422 ||
		!maps.Equal(answer.FormErrors(), map[string]string{"Name": "is already on the list"}) {
		t.Errorf("twice: %d %q", answer.Status, answer.Body)
	}
	// The toast is filled by on.Flash, a trigger: no script of the page's
	// own.
	page := uitest.New(t, Handler()).Get("/")
	clean := page.Clean()
	for _, want := range []string{"<li>Tea</li><li>Rice</li><li>Milk</li>", `<p class="toast" role="status" hidden data-kind=""></p>`} {
		if !strings.Contains(clean, want) {
			t.Errorf("the page lacks %s", want)
		}
	}
	if strings.Contains(clean, "<script") || !strings.Contains(page.Body, " t flash ") {
		t.Errorf("a script of the page's own, or no flash trigger:\n%s", page.Body)
	}
}

// emptyList empties the list for a test, and again after it.
func emptyList(t *testing.T) {
	empty := func() {
		items.Lock()
		defer items.Unlock()
		items.names = nil
	}
	empty()
	t.Cleanup(empty)
}

// TestFlashEscaped: the flash's cookie is the visitor's to write. Its text
// is shown escaped, and a kind outside a to z, 0 to 9 and -, which the page
// writes into a class, reads as no flash and deletes the cookie.
func TestFlashEscaped(t *testing.T) {
	c := uitest.New(t, Handler())
	c.SetCookie("flash", `error:</p><script>alert(1)</script>"'&`)
	page := c.Get("/")
	if !strings.Contains(page.Body, `<p class="flash flash-error" role="status">&lt;/p&gt;&lt;script&gt;alert(1)&lt;/script&gt;&#34;&#39;&amp;</p>`) || strings.Contains(page.Body, "<script>alert") {
		t.Errorf("the text:\n%s", page.Body)
	}
	for _, kind := range []string{`x"><script>alert(1)</script>`, `x y`, `X`, ``} {
		c.SetCookie("flash", kind+":text")
		page = c.Get("/")
		if strings.Contains(page.Body, `class="flash`) || strings.Contains(page.Body, "<script>alert") || !strings.HasPrefix(page.Header.Get("Set-Cookie"), "__Host-flash=; Path=/; Max-Age=0;") {
			t.Errorf("kind %q: %v\n%s", kind, page.Header, page.Body)
		}
	}
}

// TestShelf: each row's form is its own instance of renameRow: it posts
// with its key, its failure shows on its row only, and a key that names no
// row is refused like any input.
func TestShelf(t *testing.T) {
	c := uitest.New(t, Handler())
	if page := c.Get("/"); !strings.Contains(page.Body, `action="/?_form=forms.renameRow&amp;_key=2"`) {
		t.Errorf("no form for row 2 in\n%s", page.Body)
	}
	answer := c.Submit("/", renameRow.At("2"), url.Values{"Title": {" "}})
	if answer.Status != 422 || strings.Count(answer.Clean(), "is required, at most 40 characters</span>") != 1 {
		t.Errorf("row 2 without JavaScript: %d\n%s", answer.Status, answer.Clean())
	}
	if errs := c.Submit("/", renameRow.At("9"), url.Values{"Title": {"Tea"}}, uitest.InPlace()).FormErrors(); errs[""] != "no such row" {
		t.Errorf("a key of no row: %v", errs)
	}
	if answer := c.Submit("/", renameRow.At("2"), url.Values{"Title": {"Rye"}}, uitest.InPlace()); answer.Status != http.StatusNoContent {
		t.Errorf("rename: %d", answer.Status)
	}
	if page := c.Get("/").Clean(); !strings.Contains(page, `<input name="Title" value="Rye">`) {
		t.Errorf("the renamed row is not shown:\n%s", page)
	}
}

// TestFieldKeepsWhatWasTyped: Field writes back the text that was sent, a
// number that does not parse included.
func TestFieldKeepsWhatWasTyped(t *testing.T) {
	answer := uitest.New(t, Handler()).Submit("/", signUp, values("linus", "abc", "Lisbon", true))
	if want := `<input type="number" name="Age" value="abc" aria-invalid="true" aria-describedby="ts:forms.signUp:Age">`; answer.Status != 422 || !strings.Contains(answer.Clean(), want) {
		t.Errorf("%d: no %s in\n%s", answer.Status, want, answer.Clean())
	}
}

// TestJoinBoundsTheName: the name goes into the flash, whose text has a
// limit ui.Flash enforces by panicking, so the form refuses a long one as a
// field error, never a 500.
func TestJoinBoundsTheName(t *testing.T) {
	c := uitest.New(t, Handler())
	for _, name := range []string{strings.Repeat("a", 41), strings.Repeat("a", 2000)} {
		answer := c.Submit("/join", join, url.Values{"Name": {name}, "Terms": {"true"}}, uitest.InPlace())
		if answer.Status != http.StatusUnprocessableEntity || answer.FormErrors()["Name"] == "" {
			t.Errorf("a name of %d bytes: %d %v", len(name), answer.Status, answer.FormErrors())
		}
	}
}

// TestFlashOfBytesThatAreNoText: a name that is not UTF-8 never reaches
// ui.Flash, which panics for one.
func TestFlashOfBytesThatAreNoText(t *testing.T) {
	c := uitest.New(t, Handler())
	if answer := c.Submit("/join", join, url.Values{"Name": {"\xff\xfe"}, "Terms": {"true"}}, uitest.InPlace()); answer.Status >= 500 {
		t.Errorf("join: %d", answer.Status)
	}
	if answer := c.Submit("/", signUp, values("\xff\xfe", "42", "Lisbon", true), uitest.InPlace()); answer.Status >= 500 {
		t.Errorf("signUp: %d", answer.Status)
	}
}

// TestPasswordHint: the hint names itself in aria-describedby always, the
// error's id after it only while one shows (ui.DescribedBy).
func TestPasswordHint(t *testing.T) {
	c := uitest.New(t, Handler())
	page := c.Get("/")
	if want := `<input type="password" name="Password" aria-describedby="passwordHint" autocomplete="new-password">`; !strings.Contains(page.Clean(), want) ||
		!strings.Contains(page.Clean(), `<p id="passwordHint" class="password-hint">At least 8 characters.</p>`) {
		t.Errorf("without an error: no %s in\n%s", want, page.Clean())
	}
	sent := values("linus", "42", "Lisbon", true)
	sent.Set("Password", "short")
	answer := c.Submit("/", signUp, sent)
	if want := `<input type="password" name="Password" aria-invalid="true" aria-describedby="passwordHint ts:forms.signUp:Password" autocomplete="new-password">`; !strings.Contains(answer.Clean(), want) {
		t.Errorf("with an error: no %s in\n%s", want, answer.Clean())
	}
}

// TestProblemText: a number that does not parse is worded in English by
// default and in Portuguese for an Accept-Language that starts with pt.
func TestProblemText(t *testing.T) {
	c := uitest.New(t, Handler())
	for _, tc := range []struct{ language, want string }{
		{"", "is not a whole number"},
		{"en-US", "is not a whole number"},
		{"pt-BR", "não é um número inteiro"},
	} {
		c.Header.Set("Accept-Language", tc.language)
		answer := c.Submit("/", signUp, values("linus", "abc", "Lisbon", true), uitest.InPlace())
		if got := answer.FormErrors()["Age"]; answer.Status != 422 || got != tc.want {
			t.Errorf("Accept-Language %q: %d %q, want %q", tc.language, answer.Status, got, tc.want)
		}
	}
}
