// Package formhints2 gives ui.DescribedBy constant ids the generator folds
// (go/types): an escape, a raw string, a named constant and a concatenation
// are checked as the one text they make. The last three inputs of
// bad.templ are valid and give no error: a non-constant id is left to
// ref.FormField at run time, and U+00A0 and a vertical tab are no ASCII
// whitespace (space, tab, LF, FF, CR) for isHintID.
package formhints2

import "github.com/yspoof/templstack/ui"

type Account struct {
	Name string
}

var account = ui.NewForm("templgenTest.badhints2", func(cx *ui.Cx, in Account) error { return nil })

const spaced = "x y"
const empty = ""
const half = "hint-"
