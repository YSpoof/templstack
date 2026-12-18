package store

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest"
)

// TestSaveBoundsTheDraft: the draft comes from the visitor and is kept and
// shown to every visitor: a name or a note that is too long saves nothing.
func TestSaveBoundsTheDraft(t *testing.T) {
	Reset()
	t.Cleanup(Reset)
	c := uitest.New(t, ui.Assets())
	if answer := c.Call(Save, 7, Draft{Name: "Teapot", Note: "Enamel."}); uitest.Value[string](answer) != "Saved" {
		t.Fatalf("a short draft: %d %q", answer.Status, answer.Body)
	}
	for what, d := range map[string]Draft{
		"a long name": {Name: strings.Repeat("a", 41), Note: "x"},
		"a long note": {Name: "Teapot", Note: strings.Repeat("a", MaxNote+1)},
	} {
		if answer := c.Call(Save, 7, d); answer.Status != 200 || uitest.Value[string](answer) != "" {
			t.Errorf("%s: %d %q", what, answer.Status, answer.Body)
		}
	}
	if shown := uitest.Value[Shown](c.Resource(Detail, 7)); shown.Name != "Teapot" || shown.Note != "Enamel." {
		t.Errorf("kept: %+v", shown)
	}
}
