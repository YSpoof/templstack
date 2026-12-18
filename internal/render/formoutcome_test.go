package render

import (
	"mime/multipart"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// outcomeInput is a form's input with a sensitive field and rows;
// outcomeStored one with a stored file field and a file field, which do not
// travel.
type (
	outcomeInput struct {
		Title    string
		Password string
		Count    int
		Agree    bool
		Tags     []string
		Items    []struct{ Name string }
	}
	outcomeStored struct {
		Title  string
		Cover  StoredFile
		Avatar *multipart.FileHeader
	}
)

// outcomeTable returns the table of a render whose request carries o.
func outcomeTable(t *testing.T, o *FormOutcome) string {
	t.Helper()
	rc := tableRender(t)
	rc.Request = httptest.NewRequest("POST", "/p", nil)
	rc.Request = rc.Request.WithContext(WithFormOutcome(rc.Request.Context(), o))
	return rc.SignalTable()
}

// withOutcomeSpec makes T the input of every form for the rest of the test,
// with the fields of paths sensitive, and returns its fields.
func withOutcomeSpec[T any](t *testing.T, sensitive ...string) map[string]FormField {
	t.Helper()
	fields, err := FormFields(reflect.TypeFor[T]())
	if err != nil {
		t.Fatal(err)
	}
	if len(sensitive) > 0 {
		if err := SetSensitive(fields, sensitive); err != nil {
			t.Fatal(err)
		}
	}
	withSpec(t, fields)
	return fields
}

// Rule "A 422 page carries what its controls show": member o holds the
// texts sent and the input, never a sensitive or stored field's; only while
// the browser renders views.
func TestOutcomeMemberLeavesSecretsOut(t *testing.T) {
	withOutcomeSpec[outcomeInput](t, "Password")
	in := outcomeInput{Title: "t<", Password: "hunter2", Count: 3, Agree: true, Tags: []string{"a", "b"}, Items: []struct{ Name string }{{"n0"}}}
	sent := map[string][]string{"Title": {"t<"}, "Password": {"hunter2"}, "Count": {"3x"}, "Agree": {"on"}, "Tags": {"a", "b"},
		"Items.0.Name": {"n0"}, "Items.5.Name": {"gone"}, "Nope": {"x"}}
	o := &FormOutcome{Name: "f", Key: "k", Input: reflect.ValueOf(in), Errors: map[string]string{"Title": "bad"}, Texts: sent}

	withFormsInBrowser(t, false, nil)
	if got := outcomeTable(t, o); got != "" {
		t.Errorf("with the default: %s", got)
	}
	withFormsInBrowser(t, true, nil)
	got := outcomeTable(t, o)
	want := `<!--ts= {"o":[["f","k",{"Agree":["on"],"Count":["3x"],"Items.0.Name":["n0"],"Tags":["a","b"],"Title":["t\u003c"]},` +
		`{"Title":"t\u003c","Password":"","Count":"3","Agree":true,"Tags":["a","b"],"Items":[{"Name":"n0"}]}]]}-->`
	if got != want {
		t.Errorf("422:\n got %s\nwant %s", got, want)
	}
	for _, secret := range []string{"hunter2"} {
		if strings.Contains(got, secret) {
			t.Errorf("%q in %s", secret, got)
		}
	}
	if in.Password != "hunter2" {
		t.Error("the outcome's input changed")
	}
	if _, ok := parseTable(strings.TrimSuffix(strings.TrimPrefix(got, "<!--ts= "), "-->")); !ok {
		t.Error("the reader refuses member o")
	}

	// After ui.Again: the input's values as Format writes them.
	o.Texts = nil
	got = outcomeTable(t, o)
	if want := `{"Agree":["true"],"Count":["3"],"Items.0.Name":["n0"],"Tags":["a","b"],"Title":["t\u003c"]}`; !strings.Contains(got, want) {
		t.Errorf("again: %s, want texts %s", got, want)
	}
	for _, secret := range []string{"hunter2"} {
		if strings.Contains(got, secret) {
			t.Errorf("again: %q in %s", secret, got)
		}
	}
}

// A stored file field and a file field never reach member o: not as a
// text, and the input travels without them: the other fields come back.
func TestOutcomeMemberLeavesStoredOut(t *testing.T) {
	withOutcomeSpec[outcomeStored](t)
	withFormsInBrowser(t, true, nil)
	in := outcomeStored{Title: "t", Cover: StoredFile{Ref: "secret-ref", Name: "c.png"}, Avatar: &multipart.FileHeader{Filename: "a.png"}}
	o := &FormOutcome{Name: "f", Input: reflect.ValueOf(in), Texts: map[string][]string{"Title": {"t"}, "Cover": {"secret-ref"}, "Avatar": {"a.png"}}}
	if got, want := outcomeTable(t, o), `<!--ts= {"o":[["f","",{"Title":["t"]},{"Title":"t"}]]}-->`; got != want {
		t.Errorf("got %s, want %s", got, want)
	}
	fields, _ := FormSpec("f")
	if got := Shown(o.Input, fields).Interface().(outcomeStored); got.Cover != (StoredFile{}) || got.Avatar != nil || got.Title != "t" {
		t.Errorf("input %+v", got)
	}
}
