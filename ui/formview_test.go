package ui

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/internal/link"
)

// withViewForms makes forms the forms among the handles of the registered
// view key, as its handles give them, for the rest of the test.
func withViewForms(t *testing.T, key string, forms ...any) {
	t.Helper()
	list, err := viewHandles(key, nil, func() []any { return forms })
	if err != nil {
		t.Fatal(err)
	}
	views.Lock()
	defer views.Unlock()
	v := views.byKey[key]
	old := v.handles
	set, err := old()
	set.forms = list.forms
	v.handles = func() (viewHandleSet, error) { return set, err }
	t.Cleanup(func() {
		views.Lock()
		defer views.Unlock()
		v.handles = old
	})
}

// withFormChain puts the form name behind middleware of its own, for the
// rest of the test.
func withFormChain(t *testing.T, name string) {
	t.Helper()
	withFormBehind(t, name, &link.Middleware{Package: "test " + name, Own: []func(http.Handler) http.Handler{passOn}})
}

// withFormBehind puts the form name behind the chain m, for the rest of
// the test.
func withFormBehind(t *testing.T, name string, m *link.Middleware) {
	t.Helper()
	guards.Lock()
	defer guards.Unlock()
	it := item{formEndpoint.key, name}
	old := guards.items[it]
	guards.items[it] = &origin{chain: m}
	t.Cleanup(func() {
		guards.Lock()
		defer guards.Unlock()
		guards.items[it] = old
	})
}

// A view's handles name each form as its capture, which the browser decodes
// as a form's; the view's forms are recorded, each once, sorted.
func TestViewHandlesForms(t *testing.T) {
	const key = "uiFormView.handles"
	registerView(key, "[]", "() => []", []any{formRenderSecret.At("x"), resourceHow, formRenderPlain, formRenderSecret})
	forgetView(t, key)
	set, err := views.byKey[key].handles()
	if err != nil {
		t.Fatal(err)
	}
	if want := `[["uiFormRender.secret","x",{}],"uiResourceTest.how",["uiFormRender.plain",{}],["uiFormRender.secret",{}]]`; set.payload != want {
		t.Errorf("payload %s, want %s", set.payload, want)
	}
	if got := viewForms(key); !slices.Equal(got, []string{"uiFormRender.plain", "uiFormRender.secret"}) {
		t.Errorf("forms %q", got)
	}
}

// descriptorsOf is member d as a page with the view of formRenderPlain and
// formRenderUpload writes it.
const descriptorsOf = `"d":[["uiFormRender.plain",false,0,null,null,null,null],["uiFormRender.upload",true,1048576,null,null,null,null]]`

// Rule "A page with a view carries its forms' descriptors": the first load
// and the frame answer of a view navigation hold member d while views
// navigate; with the default, no page changes.
func TestViewNavigationFormDescriptors(t *testing.T) {
	vh := viewNavHandler(t, nil)
	withViewForms(t, viewIndex, formRenderUpload, formRenderPlain)
	first, frame := navigation(vh, "/posts/3", nil)
	if !strings.Contains(first.Body.String(), descriptorsOf) {
		t.Errorf("first load: %s", first.Body)
	}
	rw := postView(vh, "/posts/3", `[["uiResourceTest.how",["3"]]]`, frame, "", nil)
	if rw.Header().Get(viewHeader) != "1" || !strings.Contains(rw.Body.String(), descriptorsOf) {
		t.Errorf("frame answer: %d %s", rw.Code, rw.Body)
	}
	ServerNavigation(true)
	if body := getPage(vh, "/posts/3", nil).Body.String(); strings.Contains(body, `"d":`) {
		t.Errorf("with the default: %s", body)
	}
}

// Rule "A view's forms are placed at navigation": a form of the view behind
// middleware the page's chain did not run makes the view navigation the
// server navigation's answer.
func TestViewNavigationFormPlaced(t *testing.T) {
	vh := viewNavHandler(t, nil)
	withViewForms(t, viewIndex, formRenderPlain)
	_, frame := navigation(vh, "/posts/3", nil)
	withFormChain(t, "uiFormRender.plain")
	want, _ := navigation(vh, "/posts/3", nil)
	got := postView(vh, "/posts/3", `[["uiResourceTest.how",["3"]]]`, frame, "", nil)
	if !samePage(got, want) {
		t.Errorf("got %d %q %s, want the GET navigation's %d", got.Code, got.Header().Get(viewHeader), got.Body, want.Code)
	}
}

// A form of the view behind middleware the page's chain did not run, which
// the page's render does not write (a branch not taken), is described to no
// one: neither the document nor the page a refused view navigation falls
// back to holds its descriptor (its name, limit, stored and sensitive
// field paths, what it refreshes); the forms that are placed keep theirs.
func TestViewFormDescriptorNeedsPlacement(t *testing.T) {
	vh := viewNavHandler(t, nil)
	withViewForms(t, viewIndex, formRenderSecret, formRenderPlain)
	_, frame := navigation(vh, "/posts/3", nil)
	withFormChain(t, "uiFormRender.secret")
	const placed = `"d":[["uiFormRender.plain",false,0,null,null,null,null]]`
	if body := getPage(vh, "/posts/3", nil).Body.String(); !strings.Contains(body, placed) || strings.Contains(body, "uiFormRender.secret") {
		t.Errorf("document: %s", body)
	}
	rw := postView(vh, "/posts/3", `[["uiResourceTest.how",["3"]]]`, frame, "", nil)
	if body := rw.Body.String(); rw.Header().Get(viewHeader) != "" || !strings.Contains(body, placed) || strings.Contains(body, "uiFormRender.secret") {
		t.Errorf("view navigation's fallback: %d %s", rw.Code, body)
	}
	// Behind the form's own middleware the page describes it.
	m := &link.Middleware{Package: "test guarded", Own: []func(http.Handler) http.Handler{passOn}}
	withFormBehind(t, "uiFormRender.secret", m)
	if body := getPage(viewNavHandler(t, m), "/posts/3", nil).Body.String(); !strings.Contains(body, `["uiFormRender.secret",false,0,null,["Password"],null,null]`) {
		t.Errorf("document behind the form's middleware: %s", body)
	}
}

// Rule "A 422 page carries what its controls show": while the browser
// renders views, the page of a failed submission holds member o with the
// texts sent and the input, without the sensitive field; with the default,
// nothing.
func TestOutcomeMemberOnPage(t *testing.T) {
	const target = "/signin?_form=uiFormField.signIn"
	const member = `"o":[["uiFormField.signIn","",{"Email":["a@b"]},{"Email":"a@b","Password":"","Again":false}]]`
	rw := submit(signInPage(), target, "Email=a%40b&Password=hunter2", false, nil)
	if rw.Code != http.StatusUnprocessableEntity || strings.Contains(rw.Body.String(), `"o":`) {
		t.Errorf("with the default: %d %s", rw.Code, rw.Body)
	}
	withPageData(t)
	rw = submit(signInPage(), target, "Email=a%40b&Password=hunter2", false, nil)
	if body := rw.Body.String(); rw.Code != http.StatusUnprocessableEntity || !strings.Contains(body, member) || strings.Contains(body, "hunter2") {
		t.Errorf("422: %d %s", rw.Code, body)
	}
}
