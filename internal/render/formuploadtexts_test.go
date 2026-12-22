package render

import (
	"net/http"
	"strings"
	"testing"
)

// withUploadTexts sets FormDirect to give the stored file fields Cover and
// Files to every form but b, and FormUploadTexts to texts, for the rest of
// the test.
func withUploadTexts(t *testing.T, texts map[string]map[string]string) {
	direct, worded := FormDirect, FormUploadTexts
	FormDirect = func(name string) []string {
		if name == "b" {
			return nil
		}
		return []string{"Cover", "Files"}
	}
	FormUploadTexts = func(_ *http.Request, name string) map[string]string { return texts[name] }
	t.Cleanup(func() { FormDirect, FormUploadTexts = direct, worded })
}

// Member u holds the application's words for a file that could not be
// uploaded ([FORM, FIELD, TEXT] each), for the direct forms the render
// placed (UseDirectForm) and those whose descriptor it carries (member d),
// sorted by form then field; a form without such words, or without direct
// uploads, writes nothing. The table's reader takes it.
func TestUploadMember(t *testing.T) {
	withUploadTexts(t, map[string]map[string]string{
		"a": {"Files": "não pôde ser enviado", "Cover": "falhou"},
		"c": {"Cover": "falhou"},
		"z": {},
	})
	withFormsInBrowser(t, false, map[string][]string{"view": {"c"}})
	rc := tableRender(t)
	rc.RouteView = "view"
	rc.UseDirectForm("a")
	rc.UseDirectForm("a")
	rc.UseDirectForm("z")
	rc.UseForm("b")
	resume := rc.PauseTable()
	rc.UseDirectForm("paused")
	resume()
	want := `<!--ts= {"d":[["b",false,0,null,null,null,null]],"u":[["a","Cover","falhou"],["a","Files","não pôde ser enviado"]]}-->`
	if got := rc.SignalTable(); got != want {
		t.Errorf("placed: %s, want %s", got, want)
	}

	// The forms of a view the browser renders carry theirs too.
	withFormsInBrowser(t, true, map[string][]string{"view": {"c"}})
	got := rc.SignalTable()
	if want := `<!--ts= {"d":[["b",false,0,null,null,null,null],["c",false,0,["Cover","Files"],null,null,null]],"u":[["a","Cover","falhou"],["a","Files","não pôde ser enviado"],["c","Cover","falhou"]]}-->`; got != want {
		t.Errorf("with the view's: %s, want %s", got, want)
	}
	if _, ok := parseTable(strings.TrimSuffix(strings.TrimPrefix(got, "<!--ts= "), "-->")); !ok {
		t.Error("the reader refuses member u")
	}

	// No words: no member, no table.
	plain := tableRender(t)
	plain.UseDirectForm("z")
	plain.UseDirectForm("b")
	if got := plain.SignalTable(); got != "" {
		t.Errorf("no words: %q", got)
	}
}
