package ui

import (
	"context"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
)

// The application's words for a file that could not be uploaded travel in
// the page's table (member u) wherever the direct form is placed, so a file
// whose begin gets no answer shows them too: worded for the page's request
// as begin's answer is, only where they differ from the English default.

// TestFormUploadTexts: the words of each stored file field of a direct
// form, for the request; none without ProblemText, for words equal to the
// default, without a request, or for a form without direct uploads; a
// panic of ProblemText is logged, naming the form, and writes nothing.
func TestFormUploadTexts(t *testing.T) {
	pt := httptest.NewRequest(http.MethodGet, "/post", nil)
	inPortugueseLanguage(pt)
	en := httptest.NewRequest(http.MethodGet, "/post", nil)
	if got := render.FormUploadTexts(pt, "formsDirect"); got != nil {
		t.Errorf("without ProblemText: %v", got)
	}
	wordByLanguage(t)
	want := map[string]string{"Cover": "não pôde ser enviado", "Files": "não pôde ser enviado"}
	if got := render.FormUploadTexts(pt, "formsDirect"); !maps.Equal(got, want) {
		t.Errorf("worded: %v, want %v", got, want)
	}
	for _, c := range []struct {
		r    *http.Request
		name string
	}{{en, "formsDirect"}, {nil, "formsDirect"}, {pt, "uiLimitKindsTest.formPlain"}, {pt, "formsNoSuchForm"}} {
		if got := render.FormUploadTexts(c.r, c.name); got != nil {
			t.Errorf("%s: %v", c.name, got)
		}
	}
	logged := captureCallLog(t)
	ProblemText(func(*Cx, string, Problem) string { panic("boom") })
	if got := render.FormUploadTexts(pt, "formsDirect"); got != nil {
		t.Errorf("a panic: %v", got)
	}
	if s := logged.String(); !strings.Contains(s, "ui: ProblemText failed") || !strings.Contains(s, "formsDirect") {
		t.Errorf("log %q", s)
	}
}

// directFormPage places the direct form with ref.FormRef.
var directFormPage = servePage(func(*http.Request) templ.Component {
	return Document(PageRegion(templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, "<form"); err != nil {
			return err
		}
		if err := templruntime.RenderAttributes(ctx, w, w, "form", ref.FormRef(ctx, formDirect)); err != nil {
			return err
		}
		_, err := io.WriteString(w, "></form>")
		return err
	})))
}, pages())

// untokened returns body with the page's token replaced by T: each page
// gets its own.
func untokened(body string) string {
	if m := tokenPattern.FindStringSubmatch(body); m != nil {
		return strings.ReplaceAll(body, m[1], "T")
	}
	return body
}

// A page that places a direct form carries its words in member u; without
// ProblemText, or for a request whose words are the default, it writes no
// member u: the page is as it was.
func TestDirectPageCarriesUploadTexts(t *testing.T) {
	_ = formDirect
	member := `"u":[["formsDirect","Cover","não pôde ser enviado"],["formsDirect","Files","não pôde ser enviado"]]`
	plain := untokened(getPage(directFormPage, "/x", inPortugueseLanguage).Body.String())
	if strings.Contains(plain, `"u":`) || !strings.Contains(plain, "data-ts-form") {
		t.Errorf("without ProblemText: %s", plain)
	}
	wordByLanguage(t)
	if body := getPage(directFormPage, "/x", inPortugueseLanguage).Body.String(); !strings.Contains(body, member) {
		t.Errorf("no member u in %s", body)
	}
	if body := untokened(getPage(directFormPage, "/x", nil).Body.String()); body != plain {
		t.Errorf("the default words changed the page:\n%s\nwant\n%s", body, plain)
	}
}

// twoDirectPage places both direct forms with ref.FormRef.
var twoDirectPage = Page(func(*http.Request) templ.Component {
	return Document(PageRegion(templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		for _, f := range []any{formDirect, formDirectNoSign} {
			if _, err := io.WriteString(w, "<form"); err != nil {
				return err
			}
			if err := templruntime.RenderAttributes(ctx, w, w, "form", ref.FormRef(ctx, f)); err != nil {
				return err
			}
			if _, err := io.WriteString(w, "></form>"); err != nil {
				return err
			}
		}
		return nil
	})))
})

// wordByForm sets, until the test ends, a ProblemText function that words
// UploadFailed with the form's name, ui.FormName(cx.Request()).
func wordByForm(t *testing.T) {
	ProblemText(func(cx *Cx, _ string, p Problem) string {
		if p != UploadFailed {
			return ""
		}
		return "falhou em " + FormName(cx.Request())
	})
	t.Cleanup(func() { ProblemText(nil) })
}

// While a page renders the words of a direct form (member u), FormName is
// that form's: on a GET and on the document 422 page of another form, each
// form's words are those its begin answers.
func TestUploadTextsNameTheirForm(t *testing.T) {
	captureCallLog(t)
	resetDirect()
	wordByForm(t)
	member := `"u":[["formsDirect","Cover","falhou em formsDirect"],["formsDirect","Files","falhou em formsDirect"],["formsDirectNoSign","Cover","falhou em formsDirectNoSign"],["formsDirectNoSign","Files","falhou em formsDirectNoSign"]]`
	if body := getPage(twoDirectPage, "/x", nil).Body.String(); !strings.Contains(body, member) {
		t.Errorf("GET: no %s in %s", member, body)
	}
	rw := submit(twoDirectPage, "/x?_form=formsDirectNoSign", "Title=t&Cover=a.png", false, nil)
	if rw.Code != http.StatusUnprocessableEntity || !strings.Contains(rw.Body.String(), member) {
		t.Errorf("the 422 page of formsDirectNoSign: %d, no %s in %s", rw.Code, member, rw.Body)
	}
	for _, name := range []string{"formsDirect", "formsDirectNoSign"} {
		if got := begun(t, "Cover", "a.png", 3, name).Failed; got != "falhou em "+name {
			t.Errorf("%s: begin answers %q", name, got)
		}
	}
}

// pageMark is the key of a value a test puts on the page request's context.
type pageMark struct{}

// markedPage hands h the request with pageMark's value on its context.
func markedPage(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), pageMark{}, "page")))
	})
}

// While a page words a direct form (member u), the request ProblemText gets
// is the page's: its method (GET; POST on the 422 page of another form),
// FormName the form worded, no form key, and the page request's context with
// the mark only, whose values are still there.
func TestUploadTextsHandProblemTextThePageRequest(t *testing.T) {
	captureCallLog(t)
	resetDirect()
	var got []string
	ProblemText(func(cx *Cx, _ string, p Problem) string {
		if p != UploadFailed {
			return ""
		}
		same := cx.Context() == cx.Request().Context()
		got = append(got, fmt.Sprintf("%s %s key=%q page=%v same=%t", cx.Request().Method, FormName(cx.Request()), cx.FormKey(), cx.Context().Value(pageMark{}), same))
		return "falhou"
	})
	t.Cleanup(func() { ProblemText(nil) })
	page := markedPage(twoDirectPage)
	for _, c := range []struct {
		name   string
		method string
		rw     func() *httptest.ResponseRecorder
	}{
		{"GET", http.MethodGet, func() *httptest.ResponseRecorder { return getPage(page, "/x", nil) }},
		{"the 422 page of formsDirectNoSign", http.MethodPost, func() *httptest.ResponseRecorder {
			return submit(page, "/x?_form=formsDirectNoSign", "Title=t&Cover=a.png", false, nil)
		}},
	} {
		got = nil
		rw := c.rw()
		if !strings.Contains(rw.Body.String(), `"u":[["formsDirect"`) {
			t.Fatalf("%s: no words in %d %s", c.name, rw.Code, rw.Body)
		}
		slices.Sort(got)
		var want []string
		for _, name := range []string{"formsDirect", "formsDirect", "formsDirectNoSign", "formsDirectNoSign"} {
			want = append(want, fmt.Sprintf(`%s %s key="" page=page same=true`, c.method, name))
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: ProblemText saw %q, want %q", c.name, got, want)
		}
	}
}

// The mark of the form worded changes FormName nowhere else: a form's post,
// a hook's request and a page's GET name what they did.
func TestFormNameOutsideTheWording(t *testing.T) {
	for _, c := range []struct {
		r    *http.Request
		want string
	}{
		{httptest.NewRequest(http.MethodPost, "/x?_form=formsDirect", nil), "formsDirect"},
		{httptest.NewRequest(http.MethodPost, "/x?_form=formsDirect&_upload=begin", nil), "formsDirect"},
		{httptest.NewRequest(http.MethodGet, "/x?_form=formsDirect", nil), ""},
	} {
		if got := FormName(c.r); got != c.want {
			t.Errorf("%s %s: %q, want %q", c.r.Method, c.r.URL, got, c.want)
		}
	}
	var seen []string
	ProblemText(func(cx *Cx, _ string, p Problem) string {
		seen = append(seen, FormName(cx.Request()))
		return ""
	})
	t.Cleanup(func() { ProblemText(nil) })
	r := httptest.NewRequest(http.MethodPost, "/x?_form=formsDirectNoSign", nil)
	render.FormUploadTexts(r, "formsDirect")
	if FormName(r) != "formsDirectNoSign" || len(seen) != 2 || seen[0] != "formsDirect" || seen[1] != "formsDirect" {
		t.Errorf("seen %q, the request's %q", seen, FormName(r))
	}
}

// A panic of ProblemText while a page renders a form's words is the
// failure of the form worded, of status 0: no answer carries it.
func TestUploadTextsPanicIsTheWordedForms(t *testing.T) {
	captureCallLog(t)
	failures := recordFailures(t)
	ProblemText(func(*Cx, string, Problem) string { panic("boom") })
	t.Cleanup(func() { ProblemText(nil) })
	r := httptest.NewRequest(http.MethodPost, "/x?_form=formsDirectNoSign", nil)
	render.FormUploadTexts(r, "formsDirect")
	got := failures()
	if len(got) != 2 {
		t.Fatalf("failures %+v", got)
	}
	for _, f := range got {
		if f.Kind != "form" || f.Name != "formsDirect" || f.Status != 0 {
			t.Errorf("failure %+v", f)
		}
	}
}
