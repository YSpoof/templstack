package dotimport

import (
	"github.com/yspoof/templstack/rx"

	. "github.com/yspoof/templstack/ui"
)

// deviceComponent stands for a template component that imports ui with a
// dot: its shared function copies, and its handlers wait for CopyText as
// for ui.CopyText.
func deviceComponent() map[string]any {
	copyCode := func() { CopyText(label.Get()) }
	return map[string]any{
		"dotCopyShared": func() { copyCode(); flag.Set(true) },
		"dotCopyPrevent": func(e rx.Event) {
			CopyText("x")
			e.PreventDefault()
		},
		"dotCopyOrder": func() {
			a := 0
			bump := func() { a++ }
			bump()
			count.Set(a + rx.If(CopyText("x"), 1, 0))
		},
	}
}
