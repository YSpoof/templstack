package ui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui/internal/link"
)

// textRefused ends every error of text that is not valid UTF-8.
const textRefused = " holds text that is not valid UTF-8: the browser would read another text; pass it through ui.ValidText where it enters"

const badText = "secret\xff"

type badTextRow struct {
	N    int
	Name string
}

// badTextForm is the input of the form of these tests.
type badTextForm struct {
	Case, Note string
	Count      int
}

// The declarations of these tests, with names unique in the package's tests.
var (
	badTextRows = NewProc0("uiBadText.rows", func(cx *Cx) []badTextRow { return []badTextRow{{1, "ok"}, {2, badText}} })

	_ = NewStream0("uiBadText.stream", badTextStream)
	_ = NewStream0("uiBadText.first", func(cx *Cx, send func(string) error) error { return send(badText) })
	_ = NewStream0("uiBadText.attached", badTextStream, Restart)

	// badTextShard's state is read by a marker, or by none.
	badTextShard = NewShard1("uiBadText.shard", func(read bool) templ.Component {
		return readState(func(ctx context.Context) any { return rx.State(ctx, badText) }, read)
	})

	_ = NewForm("uiBadText.form", func(cx *Cx, in badTextForm) error {
		switch in.Case {
		case "error":
			return Invalid("Note", badText)
		case "again":
			in.Note = badText
			return errors.Join(Invalid("Note", "is short"), Again(in))
		}
		return Invalid("Note", "é "+ValidText("a\xff"))
	})
)

func badTextStream(cx *Cx, send func(badTextRow) error) error {
	if err := send(badTextRow{1, "é"}); err != nil {
		return err
	}
	return send(badTextRow{2, badText})
}

// readState writes a marker that captures the state make declares, or
// nothing when read is false.
func readState(state func(ctx context.Context) any, read bool) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		s := state(ctx)
		if !read {
			return nil
		}
		return ref.TextRef("0000000a.1", "x", s).Render(ctx, w)
	})
}

// wantRefused checks an answer refused for text of the application's and the
// one failure told of it: the error's end, and that neither the error, the
// log nor the answer holds the text or its replacement.
func wantRefused(t *testing.T, what string, rw *httptest.ResponseRecorder, told []Failure, want Failure, reason string) {
	t.Helper()
	if rw.Code != want.Status {
		t.Errorf("%s: %d %q, want %d", what, rw.Code, rw.Body, want.Status)
	}
	wantFailures(t, what, told, want)
	texts := map[string]string{"answer": rw.Body.String() + fmt.Sprint(rw.Header())}
	for _, f := range told {
		texts["error"] = fmt.Sprint(f.Err)
		if !strings.HasSuffix(texts["error"], reason+textRefused) {
			t.Errorf("%s: error %q, want it to end with %q", what, f.Err, reason+textRefused)
		}
	}
	for where, text := range texts {
		if strings.Contains(text, "\xff") || strings.Contains(text, "\ufffd") || strings.Contains(text, "secret") {
			t.Errorf("%s: the %s holds the text: %q", what, where, text)
		}
	}
}

// A page whose value would travel with text that is not valid UTF-8 fails
// as one with a value of a type that cannot: 500, the error hook told.
func TestInvalidTextFailsThePage(t *testing.T) {
	log := captureCallLog(t)
	failures := recordFailures(t)
	state := func(ctx context.Context) any { return rx.State(ctx, []string{"ok", badText}) }
	for _, c := range []struct {
		what   string
		page   templ.Component
		reason string
	}{
		{"a signal", readState(state, true), "capture 0: signal 0: value[1]"},
		{"a captured local", readState(func(context.Context) any { return badTextRow{Name: badText} }, true), "capture 0: value.Name"},
		{"a shard's argument", badTextArg.Component(badText), "capture 0: value"},
		{"a shard's state no marker reads", badTextShard.Component(false), "signal 1:0: value"},
		{"a consumer's resource", readText(func(ctx context.Context) string { return resourceHow.Get(ref.Consumed(ctx), "bad text") }),
			`ui: resource "uiResourceTest.how": value`},
	} {
		seen := len(failures())
		rw := getPage(pageOf(c.page), "/", nil)
		wantRefused(t, c.what, rw, failures()[seen:], Failure{Kind: "page", Status: http.StatusInternalServerError}, c.reason)
	}
	if got := log.String(); strings.Contains(got, "secret") || strings.Contains(got, `\xff`) {
		t.Errorf("the log holds the text: %s", got)
	}
}

var badTextArg = NewShard1("uiBadText.arg", func(string) templ.Component { return text("x") })

// Text that never travels as a value is shown: a read no consumer makes, and
// on a csr=false page, which carries no table, a consumer's too.
func TestInvalidTextThatDoesNotTravelIsShown(t *testing.T) {
	failures := recordFailures(t)
	read := func(consumed bool) http.Handler {
		return pageOf(readText(func(ctx context.Context) string {
			if consumed {
				ctx = ref.Consumed(ctx)
			}
			return render.Format(resourceHow.Get(ctx, "bad text"))
		}))
	}
	check := func(what string, h http.Handler) {
		t.Helper()
		if rw := getPage(h, "/", nil); rw.Code != http.StatusOK || !strings.HasPrefix(rw.Body.String(), "secret\ufffd") || len(failures()) != 0 {
			t.Errorf("%s: %d %q, told %+v", what, rw.Code, rw.Body, failures())
		}
	}
	check("a read of the server alone", read(false))
	old := routeMode
	routeMode = func(*http.Request) link.PageMode { return link.CSROff }
	t.Cleanup(func() { routeMode = old })
	check("a consumer's on a csr=false page", read(true))

	// A marker's capture is refused there too, as a value of a type outside
	// the vocabulary is.
	rw := getPage(pageOf(readState(func(context.Context) any { return badText }, true)), "/", nil)
	wantRefused(t, "a capture on a csr=false page", rw, failures(), Failure{Kind: "page", Status: http.StatusInternalServerError}, "capture 0: value")
}

// The endpoints refuse a result, an item, a frame and a shard's state with
// such text, each as a failure of its function.
func TestInvalidTextFailsTheEndpoint(t *testing.T) {
	log := captureCallLog(t)
	failures := recordFailures(t)
	for _, c := range []struct {
		what   string
		send   func() *httptest.ResponseRecorder
		want   Failure
		reason string
	}{
		{"a procedure", func() *httptest.ResponseRecorder { return postCall("uiBadText.rows", `[]`, nil) },
			Failure{Kind: "procedure", Name: "uiBadText.rows", Status: 500}, "value[1].Name"},
		{"a shard", func() *httptest.ResponseRecorder {
			return postShard("uiBadText.shard", `{"instance":"1","args":[true],"signals":{}}`, nil)
		}, Failure{Kind: "shard", Name: "uiBadText.shard", Status: 500}, "capture 0: signal 1:0: value"},
		{"a shard's state no marker reads", func() *httptest.ResponseRecorder {
			return postShard("uiBadText.shard", `{"instance":"1","args":[false],"signals":{}}`, nil)
		}, Failure{Kind: "shard", Name: "uiBadText.shard", Status: 500}, "signal 1:0: value"},
	} {
		seen := len(failures())
		wantRefused(t, c.what, c.send(), failures()[seen:], c.want, c.reason)
	}

	// A resource's set fails alone.
	seen := len(failures())
	rw := postResource("uiResourceTest.how", `[["fine"],["bad text"]]`, nil)
	if !strings.HasSuffix(rw.Body.String(), `],[500]]`) {
		t.Errorf("a resource: %d %q", rw.Code, rw.Body)
	}
	wantTold(t, "a resource", rw.Body.String(), failures()[seen:], Failure{Kind: "resource", Name: "uiResourceTest.how", Status: 500}, "value")

	// One that rides in a procedure's answer too; the answer stands.
	seen = len(failures())
	rw = flightCall("uiRideTest.add", rideBody(`["x"]`, postsRead(14)))
	if _, items, _ := rideAnswer(t, rw); len(items) != 1 || items[0] != "[500]" {
		t.Errorf("a riding resource: %q", items)
	}
	wantTold(t, "a riding resource", rw.Body.String(), failures()[seen:], Failure{Kind: "resource", Name: "uiRideTest.posts", Status: 500}, "value")

	// A stream ends with fail at the value it cannot send.
	seen = len(failures())
	rw = postStream("uiBadText.stream", `[]`, nil)
	if got := frames(rw); rw.Code != http.StatusOK || len(got) != 2 || got[1] != `["fail"]` {
		t.Errorf("a stream: %d %q", rw.Code, got)
	}
	wantTold(t, "a stream", rw.Body.String(), failures()[seen:], Failure{Kind: "stream", Name: "uiBadText.stream", Status: 200}, "a value cannot be encoded: value.Name")

	// Its first value too, as any stream that fails otherwise than by a panic
	// before one: 200 and the fail frame.
	seen = len(failures())
	rw = postStream("uiBadText.first", `[]`, nil)
	if rw.Code != http.StatusOK || rw.Body.String() != "[\"fail\"]\n" {
		t.Errorf("a stream's first value: %d %q", rw.Code, rw.Body)
	}
	wantTold(t, "a stream's first value", rw.Body.String(), failures()[seen:], Failure{Kind: "stream", Name: "uiBadText.first", Status: 200}, "a value cannot be encoded: value")

	// And on the live connection.
	seen = len(failures())
	server := liveServer(t)
	c, id := openRaw(t, server, `{"shards":{}}`, nil)
	wantAttach(t, "attach", attachTo(t, server, "uiBadText.attached", `[]`, id+".3", nil), http.StatusOK, attachAttached)
	lines := ""
	for _, want := range []string{`["attach",3,"{N:i,Name:t}"]`, `["value",3,{"N":"1","Name":"é"}]`, `["fail",3]`} {
		line := c.next(t, 5*time.Second)
		if line != want {
			t.Errorf("%s, want %s", line, want)
		}
		lines += line + "\n"
	}
	wantTold(t, "an attached stream", lines, failures()[seen:], Failure{Kind: "stream", Name: "uiBadText.attached", Status: 200}, "a value cannot be encoded: value.Name")
	if got := log.String(); strings.Contains(got, "secret") {
		t.Errorf("the log holds the text: %s", got)
	}
}

// wantTold is wantRefused for a failure inside body, an answer that stands
// whatever status the failure is told with.
func wantTold(t *testing.T, what, body string, told []Failure, want Failure, reason string) {
	t.Helper()
	rw := httptest.NewRecorder()
	rw.Code = want.Status
	rw.Body.WriteString(body)
	wantRefused(t, what, rw, told, want, reason)
}

// A view navigation whose read gave such text is answered as the page's GET
// navigation, which fails on the same read: told once.
func TestInvalidTextOfAViewNavigation(t *testing.T) {
	vh := viewNavHandler(t, nil)
	local := func(r *http.Request) { r.Host = "localhost" }
	_, frame := navigation(vh, "/posts/3", local)
	failures := recordFailures(t)
	rw := postView(vh, "/posts/bad%20text", `[["uiResourceTest.how",["bad text"]]]`, frame, "", local)
	wantRefused(t, "a view navigation", rw, failures(), Failure{Kind: "page", Status: http.StatusInternalServerError}, `ui: resource "uiResourceTest.how": value`)
}

// A read of the page's view that the browser does not follow is shown in
// development as in production, with a warning that names the resource: the
// GET navigation tells no failure, a view navigation the resource's, once.
func TestInvalidTextOfAnUnfollowedReadInDevelopment(t *testing.T) {
	withRouteView(t, viewIndex)
	withPageData(t)
	setDev(t, true)
	page := Page(func(*http.Request) templ.Component {
		return Wrap(layoutOf(shownFrame), PageRegion(templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if err := render.RecordView(ctx, viewIndex, nil); err != nil {
				return err
			}
			_, err := io.WriteString(w, "<p>"+render.Format(resourceHow.Get(ctx, "bad text"))+"</p>")
			return err
		})))
	})
	h := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		if r.Method == http.MethodPost {
			formPost(page).ServeHTTP(rw, r)
			return
		}
		page.ServeHTTP(rw, r)
	})
	log := captureCallLog(t)
	failures := recordFailures(t)
	local := func(r *http.Request) { r.Host = "localhost" }
	rw, frame := navigation(h, "/", local)
	if rw.Code != http.StatusOK || !strings.Contains(rw.Body.String(), "<p>secret\ufffd</p>") || strings.Contains(rw.Body.String(), `"v":[`) || len(failures()) != 0 {
		t.Errorf("the page: %d %q, told %+v", rw.Code, rw.Body, failures())
	}
	if got := log.String(); strings.Count(got, "level=WARN") != 1 || !strings.Contains(got, "resource=uiResourceTest.how") || !strings.Contains(got, "value"+textRefused) || strings.Contains(got, "secret") {
		t.Errorf("log %q", got)
	}
	rw = postView(h, "/", `[["uiResourceTest.how",["bad text"]]]`, frame, "", local)
	if rw.Code != http.StatusOK || !strings.Contains(rw.Body.String(), "<p>secret\ufffd</p>") {
		t.Errorf("a view navigation: %d %q", rw.Code, rw.Body)
	}
	wantFailures(t, "a view navigation", failures(), Failure{Kind: "resource", Name: "uiResourceTest.how", Status: http.StatusInternalServerError})
}

// A field error and the input of Again are the application's text: refused
// as an error of the form's function, on the page and in place.
func TestInvalidTextOfAForm(t *testing.T) {
	failures := recordFailures(t)
	page := pageOf(text("page"))
	for _, runtime := range []bool{false, true} {
		for _, c := range []struct{ how, reason string }{
			{"error", `the error of field "Note"`},
			{"again", "the input shown again: value.Note"},
		} {
			seen := len(failures())
			rw := submit(page, "/?_form=uiBadText.form", "Case="+c.how, runtime, nil)
			wantRefused(t, fmt.Sprint(c.how, ", in place ", runtime), rw, failures()[seen:],
				Failure{Kind: "form", Name: "uiBadText.form", Status: http.StatusInternalServerError}, c.reason)
		}
	}
	rw := submit(page, "/?_form=uiBadText.form", "Case=ok", true, nil)
	if rw.Code != http.StatusUnprocessableEntity || rw.Body.String() != "{\"errors\":{\"Note\":\"é a\ufffd\"}}" {
		t.Errorf("valid text: %d %q", rw.Code, rw.Body)
	}
}

// A text of ProblemText that is not valid UTF-8 leaves the English one, the
// form's failure told, as a panic of the function does.
func TestInvalidTextOfProblemText(t *testing.T) {
	ProblemText(func(*Cx, string, Problem) string { return badText })
	t.Cleanup(func() { ProblemText(nil) })
	failures := recordFailures(t)
	rw := submit(pageOf(text("page")), "/?_form=uiBadText.form", "Count=x", true, nil)
	if errs := fieldErrorsOf(t, rw.Code, rw.Body.String()); errs["Count"] != NotWholeNumber.String() {
		t.Errorf("errors %v", errs)
	}
	wantRefused(t, "ProblemText", rw, failures(), Failure{Kind: "form", Name: "uiBadText.form", Status: http.StatusUnprocessableEntity}, "ui: the text of ProblemText")
}

// ValidText gives the text a browser's decoder reads: U+FFFD for each
// maximal part of a sequence and for each other stray byte.
func TestValidText(t *testing.T) {
	for in, want := range map[string]string{
		"":                       "",
		"plain é 中 😀 \ufffd\x00": "plain é 中 😀 \ufffd\x00",
		"\xff":                   "\ufffd",
		"a\xffb":                 "a\ufffdb",
		"a\xc3":                  "a\ufffd",                  // cut after the lead byte
		"\xe2\x82x":              "\ufffdx",                  // cut in three
		"\xf0\x9f\x98":           "\ufffd",                   // cut in four
		"\xf0\x9f\x98\xe2\x82":   "\ufffd\ufffd",             // two cut
		"\x80\xbf":               "\ufffd\ufffd",             // stray continuations
		"\xed\xa0\x80":           "\ufffd\ufffd\ufffd",       // a surrogate half
		"\xc0\xaf":               "\ufffd\ufffd",             // an overlong slash
		"\xe0\x80\xaf":           "\ufffd\ufffd\ufffd",       // overlong in three
		"\xf4\x90\x80\x80":       "\ufffd\ufffd\ufffd\ufffd", // beyond U+10FFFF
	} {
		if got := ValidText(in); got != want {
			t.Errorf("ValidText(%q) = %q, want %q", in, got, want)
		}
	}
}
