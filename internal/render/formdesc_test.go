package render

import (
	"encoding/json/v2"
	"strings"
	"testing"
)

// withFormsInBrowser sets FormsInBrowser to on and ViewForms to forms, for
// the rest of the test.
func withFormsInBrowser(t *testing.T, on bool, forms map[string][]string) {
	inBrowser, viewForms := FormsInBrowser, ViewForms
	FormsInBrowser = func() bool { return on }
	ViewForms = func(key string) []string { return forms[key] }
	t.Cleanup(func() { FormsInBrowser, ViewForms = inBrowser, viewForms })
}

// Member d holds the descriptors of the forms UseForm noted and, while the
// browser renders views, of the forms the route's view reaches: each once,
// sorted by name, read back by the table's reader.
func TestFormMember(t *testing.T) {
	upload, refreshes := FormUpload, FormRefreshes
	FormUpload = func(name string) (int64, bool) { return 9, name == "b" }
	FormRefreshes = func(name string) ([]string, []string) {
		if name == "c" {
			return nil, []string{"posts.list"}
		}
		return nil, nil
	}
	t.Cleanup(func() { FormUpload, FormRefreshes = upload, refreshes })
	withFormsInBrowser(t, false, map[string][]string{"view": {"c", "a"}})

	rc := tableRender(t)
	rc.RouteView = "view"
	rc.UseForm("b")
	rc.UseForm("a")
	rc.UseForm("b")
	resume := rc.PauseTable()
	rc.UseForm("paused")
	resume()
	if got, want := rc.SignalTable(), `<!--ts= {"d":[["a",false,9,null,null,null,null],["b",true,9,null,null,null,null]]}-->`; got != want {
		t.Errorf("used: %s, want %s", got, want)
	}

	withFormsInBrowser(t, true, map[string][]string{"view": {"c", "a"}})
	got := rc.SignalTable()
	if want := `<!--ts= {"d":[["a",false,9,null,null,null,null],["b",true,9,null,null,null,null],["c",false,9,null,null,null,["posts.list"]]]}-->`; got != want {
		t.Errorf("with the view's: %s, want %s", got, want)
	}
	if _, ok := parseTable(strings.TrimSuffix(strings.TrimPrefix(got, "<!--ts= "), "-->")); !ok {
		t.Error("the reader refuses member d")
	}

	// Without a view, or while the browser renders none, nothing.
	plain := tableRender(t)
	plain.RouteView = "view"
	withFormsInBrowser(t, false, map[string][]string{"view": {"c"}})
	if got := plain.SignalTable(); got != "" {
		t.Errorf("no form noted: %q", got)
	}
}

// A route the browser renders whatever the program's setting (BrowserView)
// writes the view's forms in member d while FormsInBrowser is off.
func TestFormMemberForABrowserView(t *testing.T) {
	withFormsInBrowser(t, false, map[string][]string{"view": {"a"}})
	rc := tableRender(t)
	rc.RouteView, rc.BrowserView = "view", true
	if got, want := rc.SignalTable(), `<!--ts= {"d":[["a",false,0,null,null,null,null]]}-->`; got != want {
		t.Errorf("%s, want %s", got, want)
	}
}

// A descriptor's marker grows as ref.FormRef documents it.
func TestFormDescriptorMarker(t *testing.T) {
	for _, c := range []struct {
		d    FormDescriptor
		key  string
		want []any
	}{
		{FormDescriptor{Name: "f"}, "", []any{"f"}},
		{FormDescriptor{Name: "f", Multipart: true, Limit: 5}, "", []any{"f", int64(5)}},
		{FormDescriptor{Name: "f"}, "k", []any{"f", int64(0), "k"}},
		{FormDescriptor{Name: "f", Sensitive: []string{"P"}}, "", []any{"f", int64(0), "", []string{}, []string{"P"}}},
		{FormDescriptor{Name: "f", Resources: []string{"r"}}, "", []any{"f", int64(0), "", []string{}, []string{}, []string{}, []string{"r"}}},
	} {
		got, _ := json.Marshal(c.d.Marker(c.key))
		want, _ := json.Marshal(c.want)
		if string(got) != string(want) {
			t.Errorf("%+v %q: %s, want %s", c.d, c.key, got, want)
		}
	}
}
