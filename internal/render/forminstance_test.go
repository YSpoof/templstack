package render

import (
	"net/url"
	"strings"
	"testing"
)

// The key rule of form instances: 1 to 128 bytes of UTF-8 without control
// characters.
func TestValidFormKey(t *testing.T) {
	for key, want := range map[string]bool{
		"1": true, "a b": true, "ü": true, "<&>\"'": true, strings.Repeat("k", 128): true,
		"": false, "a\nb": false, "\x00": false, "\x7f": false, "a\u0085": false, "\xff": false, strings.Repeat("k", 129): false,
	} {
		if got := ValidFormKey(key); got != want {
			t.Errorf("ValidFormKey(%q) = %v", key, got)
		}
	}
}

// The action of an instance: _key after _form, an existing _form and _key
// removed, also for a keyless form.
func TestFormActionKey(t *testing.T) {
	for _, c := range []struct{ page, key, want string }{
		{"/list?page=2", "7", "/list?page=2&_form=f&_key=7"},
		{"/list?_key=old&_form=old&page=2", "a&b", "/list?page=2&_form=f&_key=a%26b"},
		{"/list?_key=old", "", "/list?_form=f"},
		{"/list?%5Fkey=old", "", "/list?_form=f"},
		{"/_templstack/shard/x", "7", "?_form=f&_key=7"},
	} {
		u, _ := url.Parse(c.page)
		if got := FormAction(u, "f", c.key); got != c.want {
			t.Errorf("FormAction(%q, %q) = %q, want %q", c.page, c.key, got, c.want)
		}
	}
}

// Requirement "Wire forms of an instance": an instance is captured inline
// as [NAME, KEY, ERRORS], and in a table referred to as [NAME, KEY] with the
// entry [NAME, KEY, ERRORS], once per name and key; the keyless form keeps
// its forms beside it.
func TestTableFormInstances(t *testing.T) {
	withFakes(t, map[int]any{})
	errs := map[string]string{"Title": "is required"}
	if got := payloadOf(t, &Context{}, FormCapture{Name: "f"}, FormCapture{Name: "f", Key: "2", Errors: errs}); got != `[["f",{}],["f","2",{"Title":"is required"}]]` {
		t.Errorf("inline %s", got)
	}
	rc := tableRender(t)
	got := payloadOf(t, rc, FormCapture{Name: "f"}, FormCapture{Name: "f", Key: "1"}, FormCapture{Name: "f", Key: "2", Errors: errs}, FormCapture{Name: "f", Key: "1"}, FormCapture{Name: "f"})
	if got != `["f",["f","1"],["f","2"],["f","1"],"f"]` {
		t.Errorf("references %s", got)
	}
	table := rc.SignalTable()
	if want := `<!--ts= {"f":[["f",{}],["f","1",{}],["f","2",{"Title":"is required"}]]}-->`; table != want {
		t.Errorf("table\n%s\nwant\n%s", table, want)
	}
	// The Go test reader reads it, as the browser's does.
	if TableEntries(table, "") == nil {
		t.Error("the reader refused the table")
	}
}
