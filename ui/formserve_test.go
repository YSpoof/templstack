package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui/internal/link"
)

type editInput struct {
	Email string
	Tags  []string
	Terms bool
}

var (
	formRuns atomic.Int64
	formSeen editInput
	formEdit = NewForm("uiFormServe.edit", func(cx *Cx, in editInput) error {
		formRuns.Add(1)
		formSeen = in
		switch in.Email {
		case "taken":
			SetCookie(cx, "tried", "1", 0)
			return Invalid("Email", "is taken")
		case "typo":
			return Invalid("Emial", "x")
		case "panic":
			panic("secret detail")
		case "away":
			cx.Redirect("https://evil.example/")
		case "long":
			cx.Redirect("/done?next=" + strings.Repeat("a", 4100))
		case "redirect and invalid":
			cx.Redirect("/done")
			return Invalid("Email", "ignored")
		}
		return nil
	})
	formOther = NewForm("uiFormServe.other", func(cx *Cx, in struct{ X string }) error { return nil })
)

// editPage shows both forms' errors and values; a 422 render with
// redirectAgain redirects instead.
func editPage(redirectAgain bool) http.Handler {
	return Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if redirectAgain && ref.FormError(ctx, formEdit, "Email") != "" {
				return Redirect("/signin").Render(ctx, w)
			}
			v := ref.FormValues(ctx, formEdit, editInput{Email: "initial@example.com"})
			o := ref.FormValues(ctx, formOther, struct{ X string }{X: "init"})
			_, err := io.WriteString(w, "<p>"+ref.FormError(ctx, formEdit, "Email")+"|"+v.Email+"|"+ref.FormError(ctx, formOther, "X")+"|"+o.X+"</p>")
			return err
		})
	})
}

func TestFormSubmission(t *testing.T) {
	log := captureCallLog(t)
	page := editPage(false)
	const target = "/edit?id=7&_form=uiFormServe.edit"
	for _, test := range []struct {
		name, target, body string
		runtime            bool
		edit               func(r *http.Request)
		status             int
		location, contains string
		runs               int64
	}{
		{name: "no destination", target: target, body: "Email=a", status: 303, location: "/edit?id=7", runs: 1},
		{name: "runtime, no destination", target: target, body: "Email=a", runtime: true, status: 204, runs: 1},
		{name: "refused destination", target: target, body: "Email=away", status: 500, runs: 1},
		{name: "destination too long", target: target, body: "Email=long", status: 414, runs: 1},
		{name: "redirect wins over errors", target: target, body: "Email=redirect+and+invalid", status: 303, location: "/done", runs: 1},
		{name: "taken", target: target, body: "Email=taken", status: 422, contains: "<p>is taken|taken||init</p>", runs: 1},
		{name: "typo in Invalid", target: target, body: "Email=typo", status: 500, runs: 1},
		{name: "panic", target: target, body: "Email=panic", runtime: true, status: 500, runs: 1},
		{name: "unknown form", target: "/edit?_form=nothing", body: "Email=a", status: 404},
		{name: "multipart", target: target, body: "Email=a", status: 415, edit: func(r *http.Request) { r.Header.Set("Content-Type", "multipart/form-data; boundary=x") }},
		{name: "charset utf-8", target: target, body: "Email=a", status: 303, location: "/edit?id=7", runs: 1,
			edit: func(r *http.Request) {
				r.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
			}},
		{name: "charset latin1", target: target, body: "Email=a", status: 415, edit: func(r *http.Request) {
			r.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=latin1")
		}},
		{name: "cross-site", target: target, body: "Email=a", status: 403, edit: func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }},
		{name: "same-site", target: target, body: "Email=a", status: 403, edit: func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "same-site") }},
		// Neither Origin nor Sec-Fetch-Site: a program other than a browser,
		// which carries no visitor's cookies by accident, passes, as for
		// endpoints (docs/security.md says what this leaves open).
		{name: "no browser headers", target: target, body: "Email=a", status: 303, location: "/edit?id=7", runs: 1, edit: func(r *http.Request) {
			r.Header.Del("Sec-Fetch-Site")
		}},
		{name: "other origin", target: target, body: "Email=a", status: 403, edit: func(r *http.Request) {
			r.Header.Del("Sec-Fetch-Site")
			r.Header.Set("Origin", "https://evil.example")
		}},
		{name: "same origin without JavaScript", target: target, body: "Email=a", status: 303, location: "/edit?id=7", runs: 1, edit: func(r *http.Request) {
			r.Header.Del("Sec-Fetch-Site")
			r.Header.Set("Origin", "http://example.com")
		}},
		{name: "unknown field", target: target, body: "Emial=a", status: 400},
		{name: "scalar twice", target: target, body: "Email=a&Email=b", status: 400},
		{name: "too many fields", target: target, body: strings.Repeat("Tags=a&", 1000) + "Tags=a", status: 413},
		// A browser sends a backslash of the query raw: the page's own URL
		// is escaped as the redirect rules escape a query.
		{name: "backslash in the query", target: "/search?q=a\\b&_form=uiFormServe.edit", body: "Email=a", status: 303, location: "/search?q=a%5Cb", runs: 1},
		// A page URL that no destination can hold: 414 before the function.
		{name: "page URL too long", target: target + "&q=" + strings.Repeat("a", 4100), body: "Email=a", status: 414},
		{name: "value in the query", target: target + "&Email=x", body: "Terms=on", status: 303, runs: 1, location: "/edit?id=7&Email=x"},
	} {
		formRuns.Store(0)
		rw := submit(page, test.target, test.body, test.runtime, test.edit)
		if rw.Code != test.status || rw.Header().Get("Location") != test.location || !strings.Contains(rw.Body.String(), test.contains) || formRuns.Load() != test.runs {
			t.Errorf("%s: %d Location %q body %q, %d runs; want %d %q %q, %d runs", test.name, rw.Code, rw.Header().Get("Location"), rw.Body, formRuns.Load(), test.status, test.location, test.contains, test.runs)
		}
		if got := rw.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("%s: Cache-Control %q", test.name, got)
		}
		if strings.Contains(rw.Body.String(), "secret") || strings.Contains(rw.Body.String(), "Emial") {
			t.Errorf("%s: the body holds a detail: %q", test.name, rw.Body)
		}
	}
	if formSeen.Email != "" || formSeen.Terms != true {
		t.Errorf("the query gave a value: %+v", formSeen)
	}
	if strings.Contains(log.String(), "q=a") {
		t.Errorf("a destination built from the page URL was logged: %q", log)
	}
	if !strings.Contains(log.String(), "form=uiFormServe.edit") || !strings.Contains(log.String(), "secret detail") {
		t.Errorf("log %q", log)
	}
	// The edit form on a GET: the initial values.
	rw := httptest.NewRecorder()
	page.ServeHTTP(rw, httptest.NewRequest("GET", "/edit", nil))
	if !strings.Contains(rw.Body.String(), "<p>|initial@example.com||init</p>") {
		t.Errorf("GET: %q", rw.Body)
	}
}

func TestFormRuntimeFailure(t *testing.T) {
	rw := submit(editPage(false), "/edit?_form=uiFormServe.edit", "Email=taken", true, nil)
	if rw.Code != 422 || rw.Body.String() != `{"errors":{"Email":"is taken"}}` || rw.Header().Get("Content-Type") != "application/json" {
		t.Errorf("%d %v %q", rw.Code, rw.Header(), rw.Body)
	}
	// The function's cookies are kept with a 422, as with a 4xx of a
	// procedure: only a 5xx drops them.
	if got := rw.Result().Header.Values("Set-Cookie"); len(got) != 1 || !strings.Contains(got[0], "tried=1") {
		t.Errorf("Set-Cookie %q", got)
	}
}

func TestFormRedirectInThePageAgain(t *testing.T) {
	rw := submit(editPage(true), "/edit?_form=uiFormServe.edit", "Email=taken", false, nil)
	if rw.Code != http.StatusSeeOther || rw.Header().Get("Location") != "/signin" {
		t.Errorf("%d %v", rw.Code, rw.Header())
	}
}

func TestFormValuesNeedARender(t *testing.T) {
	if got := ref.FormError(context.Background(), formEdit, "Email"); got != "" {
		t.Errorf("FormError outside a submission: %q", got)
	}
	if got := ref.FormValues(context.Background(), formEdit, editInput{Email: "x"}); got.Email != "x" {
		t.Errorf("FormValues outside a submission: %+v", got)
	}
	mustPanic(t, "not a form", func() { ref.FormError(context.Background(), callNone, "") }, "ref.FormError: the value is not a ui.Form")
}

// A middleware's redirect of a runtime submission becomes the redirect
// answer, with the cookies it set; a document submission gets it as
// written.
func TestFormBehindMiddleware(t *testing.T) {
	setDev(t, false)
	guard := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			SetCookie(r.Context(), "next", "/edit", 0)
			http.Redirect(w, r, "/signin", http.StatusSeeOther)
		})
	}
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w, r = install(w, r)
		formPost(behind(&link.Middleware{Own: []func(http.Handler) http.Handler{guard}}, editPage(false))).ServeHTTP(w, r)
	})
	for _, runtime := range []bool{false, true} {
		formRuns.Store(0)
		rw := submit(h, "/edit?_form=uiFormServe.edit", "Email=a", runtime, nil)
		want, to := http.StatusSeeOther, rw.Header().Get("Location")
		if runtime {
			want, to = http.StatusNoContent, rw.Header().Get(redirectHeader)
		}
		if rw.Code != want || to != "/signin" || formRuns.Load() != 0 || len(rw.Result().Header.Values("Set-Cookie")) != 1 {
			t.Errorf("runtime %v: %d %v, %d runs", runtime, rw.Code, rw.Header(), formRuns.Load())
		}
	}
}

var formEmit = NewForm("uiFormServe.emit", func(cx *Cx, in struct{ To string }) error {
	cx.Emit("app:saved", "x")
	cx.Refresh(shardNone)
	switch in.To {
	case "empty":
		cx.Redirect("")
	case "stay":
		cx.Stay()
	}
	return nil
})

// cx.Emit in a form's function reaches a submission of the runtime with its
// 204; a document submission drops the events. cx.Refresh reaches the
// runtime's stay answer only: a redirect's destination renders anew.
// cx.Redirect("") is refused, not taken for none.
func TestFormEmitAndRefresh(t *testing.T) {
	captureCallLog(t)
	page := editPage(false)
	rw := submit(page, "/edit?_form=uiFormServe.emit", "", true, nil)
	if rw.Code != http.StatusNoContent || rw.Header().Get(emitHeader) != `[["app:saved","x"]]` || rw.Header().Get(refreshHeader) != "" {
		t.Errorf("runtime: %d %v", rw.Code, rw.Header())
	}
	rw = submit(page, "/edit?_form=uiFormServe.emit", "", false, nil)
	if rw.Code != http.StatusSeeOther || rw.Header().Get(emitHeader) != "" || rw.Header().Get(refreshHeader) != "" {
		t.Errorf("document: %d %v", rw.Code, rw.Header())
	}
	rw = submit(page, "/edit?_form=uiFormServe.emit", "To=stay", true, nil)
	if rw.Code != http.StatusNoContent || rw.Header().Get(emitHeader) != `[["app:saved","x"]]` || rw.Header().Get(refreshHeader) != "uiShardTest.none" {
		t.Errorf("runtime stay: %d %v", rw.Code, rw.Header())
	}
	if rw := submit(page, "/edit?_form=uiFormServe.emit", "To=empty", true, nil); rw.Code != http.StatusInternalServerError {
		t.Errorf("Redirect(\"\"): %d %v", rw.Code, rw.Header())
	}
}

var formBadFail = NewForm("uiFormServe.badFail", func(cx *Cx, _ struct{}) error {
	cx.Fail(http.StatusOK)
	return nil
})

// cx.Fail with a status outside 400 to 599 is a 500 logged with the form's
// name, as for a procedure.
func TestFormFailOutOfRange(t *testing.T) {
	log := captureCallLog(t)
	rw := submit(editPage(false), "/edit?_form=uiFormServe.badFail", "", false, nil)
	if rw.Code != http.StatusInternalServerError || !strings.Contains(log.String(), "form=uiFormServe.badFail") {
		t.Errorf("%d, log %q", rw.Code, log)
	}
}

// The page function runs once for a submission that succeeds, outside a
// route tree too, and Cache-Control is written once.
func TestFormPageFunctionOnce(t *testing.T) {
	var calls atomic.Int64
	page := Page(func(*http.Request) templ.Component {
		calls.Add(1)
		return text("page")
	})
	rw := submit(page, "/edit?_form=uiFormServe.edit", "Email=a", false, nil)
	if rw.Code != http.StatusSeeOther || calls.Load() != 1 || len(rw.Header().Values("Cache-Control")) != 1 {
		t.Errorf("%d, %d calls, Cache-Control %q", rw.Code, calls.Load(), rw.Header().Values("Cache-Control"))
	}
}

var formSession = NewForm("uiFormServe.session", func(cx *Cx, _ struct{}) error {
	Session(cx)
	return Invalid("", "no")
})

// The 422 page of a request that read the session is no-store, as every 422.
func TestFormFailureOfASession(t *testing.T) {
	rw := submit(editPage(false), "/edit?_form=uiFormServe.session", "", false, nil)
	if got := rw.Header().Values("Cache-Control"); rw.Code != 422 || len(got) != 1 || got[0] != "no-store" {
		t.Errorf("%d, Cache-Control %q", rw.Code, got)
	}
}

// A redirect rule over a page that has a form: a submission to the old
// path gets the rule's 308 with _form kept in the query, so a browser posts
// the same body to the destination, where the form is served. (The
// runtime posts to its document's URL, which a GET already moved to the
// destination; a 308 met by its fetch would be a failure, network.)
func TestFormBehindARedirectRule(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("/new", editPage(false))
	h := Rules(mux, Rule{Path: "/old", Redirect: "/new", Status: http.StatusPermanentRedirect})
	formRuns.Store(0)
	rw := submit(h, "/old?_form=uiFormServe.edit", "Email=a", false, nil)
	if rw.Code != http.StatusPermanentRedirect || rw.Header().Get("Location") != "/new?_form=uiFormServe.edit" || formRuns.Load() != 0 {
		t.Fatalf("%d %v, %d runs", rw.Code, rw.Header(), formRuns.Load())
	}
	rw = submit(h, rw.Header().Get("Location"), "Email=a", false, nil)
	if rw.Code != http.StatusSeeOther || rw.Header().Get("Location") != "/new" || formRuns.Load() != 1 {
		t.Errorf("at the destination: %d %v, %d runs", rw.Code, rw.Header(), formRuns.Load())
	}
}

// A runtime submission of a page of another build is refused with 412,
// the server's build and no-store, before anything is read or run, as a
// procedure call is; a document submission carries no build and is served.
func TestFormStalePage(t *testing.T) {
	captureCallLog(t)
	got := recordFailuresAgain(t)
	formRuns.Store(0)
	stale := func(r *http.Request) { r.Header.Set(pageHeader, "an old build") }
	rw := submit(editPage(false), "/edit?_form=uiFormServe.edit", "Email=a", true, stale)
	if rw.Code != http.StatusPreconditionFailed || rw.Header().Get(pageHeader) != currentBuild() || rw.Header().Get("Cache-Control") != "no-store" || formRuns.Load() != 0 {
		t.Errorf("runtime: %d %v, %d runs", rw.Code, rw.Header(), formRuns.Load())
	}
	if rw := submit(editPage(false), "/edit?_form=uiFormServe.edit", "Email=a", true, func(r *http.Request) { r.Header.Set(pageHeader, currentBuild()) }); rw.Code != http.StatusNoContent {
		t.Errorf("runtime of this build: %d", rw.Code)
	}
	if rw := submit(editPage(false), "/edit?_form=uiFormServe.edit", "Email=a", false, nil); rw.Code != http.StatusSeeOther || formRuns.Load() != 2 {
		t.Errorf("document: %d, %d runs", rw.Code, formRuns.Load())
	}
	wantFailures(t, "stale", got())
}

type yesNoInput struct{ Yes, Agree bool }

var formYesNo = NewForm("uiFormServe.yesNo", func(cx *Cx, in yesNoInput) error {
	formRuns.Add(1)
	return nil
})

// yesNoPage writes a select of formYesNo's Yes, whose first option is a
// disabled placeholder its author selects, a text input of its Agree, and
// both errors.
func yesNoPage() http.Handler {
	return Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if err := templruntime.RenderAttributes(ctx, w, w, "select", ref.FormField(ctx, formYesNo, "Yes", "select", "")); err != nil {
				return err
			}
			ref.OpenSelectRef(ctx)
			for _, v := range []string{"", "true", "false"} {
				attrs := append(templ.OrderedAttributes{{Key: "value", Value: v}}, ref.OptionSelectedRef(ctx, v).Items()...)
				if v == "" {
					attrs = append(attrs, templ.KeyValue[string, any]{Key: "disabled", Value: true})
				}
				if err := templruntime.RenderAttributes(ctx, w, w, "option", append(attrs, ref.OptionInitialRef(ctx, v == "").Items()...)); err != nil {
					return err
				}
			}
			ref.CloseSelectRef(ctx)
			if err := templruntime.RenderAttributes(ctx, w, w, "input", ref.FormField(ctx, formYesNo, "Agree", "value", "")); err != nil {
				return err
			}
			_, err := io.WriteString(w, "<p>"+ref.FormError(ctx, formYesNo, "Yes")+"|"+ref.FormError(ctx, formYesNo, "Agree")+"</p>")
			return err
		})
	})
}

// A bool sent with a value other than on, true and false is a field error,
// as a number that does not parse: 422, the function does not run, the
// form comes back with the error at the field and the text sent, never
// coerced; a select whose options hold no such text keeps its author's
// placeholder.
func TestFormBoolNotYesNo(t *testing.T) {
	for body, want := range map[string][]string{
		"Yes=&Agree=maybe": {` value="" selected disabled`, `name="Agree" value="maybe"`, "<p>is not yes or no|is not yes or no</p>"},
		"Yes=1&Agree=on":   {` value="" disabled selected`, "<p>is not yes or no|</p>"},
		"Yes=true&Agree=1": {` value="true" selected`, `name="Agree" value="1"`, "<p>|is not yes or no</p>"},
	} {
		formRuns.Store(0)
		rw := submit(yesNoPage(), "/yes?_form=uiFormServe.yesNo", body, false, nil)
		got := rw.Body.String()
		if rw.Code != http.StatusUnprocessableEntity || formRuns.Load() != 0 {
			t.Errorf("%s: %d, %d runs", body, rw.Code, formRuns.Load())
		}
		for _, w := range want {
			if !strings.Contains(got, w) {
				t.Errorf("%s: no %s in %q", body, w, got)
			}
		}
	}
}

type purchaseInput struct{ PurchaseOnly *bool }

var (
	purchaseSeen *bool
	formPurchase = NewForm("uiFormServe.purchase", func(cx *Cx, in purchaseInput) error {
		formRuns.Add(1)
		if in.PurchaseOnly == nil {
			return Invalid("PurchaseOnly", "choose one")
		}
		purchaseSeen = in.PurchaseOnly
		return nil
	})
)

// purchasePage writes a select of formPurchase's PurchaseOnly, whose first
// option is a disabled placeholder its author selects, and its error.
func purchasePage() http.Handler {
	return Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if err := templruntime.RenderAttributes(ctx, w, w, "select", ref.FormField(ctx, formPurchase, "PurchaseOnly", "select", "")); err != nil {
				return err
			}
			ref.OpenSelectRef(ctx)
			for _, v := range []string{"", "true", "false"} {
				attrs := append(templ.OrderedAttributes{{Key: "value", Value: v}}, ref.OptionSelectedRef(ctx, v).Items()...)
				if v == "" {
					attrs = append(attrs, templ.KeyValue[string, any]{Key: "disabled", Value: true})
				}
				if err := templruntime.RenderAttributes(ctx, w, w, "option", append(attrs, ref.OptionInitialRef(ctx, v == "").Items()...)); err != nil {
					return err
				}
			}
			ref.CloseSelectRef(ctx)
			_, err := io.WriteString(w, "<p>"+ref.FormError(ctx, formPurchase, "PurchaseOnly")+"</p>")
			return err
		})
	})
}

// Requirement "A choice that must be made": a *bool field is nil when the
// select sends nothing (its disabled placeholder is chosen) or the empty
// text, and the function's own error comes back at the field with the
// placeholder shown; a choice reaches the function; a text that is no
// bool is the bool's field error, and the function does not run.
func TestFormChoiceThatMustBeMade(t *testing.T) {
	for _, test := range []struct {
		body   string
		status int
		runs   int64
		want   []string
	}{
		{"", 422, 1, []string{` value="" disabled selected`, "<p>choose one</p>"}},
		{"PurchaseOnly=", 422, 1, []string{` value="" selected disabled`, "<p>choose one</p>"}},
		{"PurchaseOnly=maybe", 422, 0, []string{` value="" disabled selected`, "<p>is not yes or no</p>"}},
		{"PurchaseOnly=false", 303, 1, nil},
	} {
		formRuns.Store(0)
		purchaseSeen = nil
		rw := submit(purchasePage(), "/buy?_form=uiFormServe.purchase", test.body, false, nil)
		if rw.Code != test.status || formRuns.Load() != test.runs {
			t.Errorf("%q: %d, %d runs; want %d, %d runs", test.body, rw.Code, formRuns.Load(), test.status, test.runs)
		}
		for _, w := range test.want {
			if !strings.Contains(rw.Body.String(), w) {
				t.Errorf("%q: no %s in %q", test.body, w, rw.Body)
			}
		}
	}
	if purchaseSeen == nil || *purchaseSeen {
		t.Errorf("the function got %v, want false", purchaseSeen)
	}
}

// A submission of another visitor's page is refused before its body is
// decoded.
func TestFormVisitor(t *testing.T) {
	testActVisitor(t, "N=1", "N=%zz", countRuns, func(body string, edit func(r *http.Request)) *httptest.ResponseRecorder {
		return submit(visitorPage, "/?_form=uiVisitorTest.form", body, true, edit)
	})
}
