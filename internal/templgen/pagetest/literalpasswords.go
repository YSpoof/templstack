package pagetest

import "github.com/yspoof/templstack/ui"

// LiteralInput is the input of a form whose template writes its password
// inputs by hand; LooseInput one whose template names one at run time;
// TypedInput one whose template takes a type from a function; and
// RawInput one whose password input is in HTML no template writes.
type (
	LiteralInput struct {
		Email, Pin, Hidden string
		Users              []LiteralUser
	}
	LiteralUser struct{ Name, Pin string }
	LooseInput  struct{ Email, Pin string }
	TypedInput  struct{ Email, Since string }
	RawInput    struct{ Email, Pin, Spare string }
)

var (
	literalForm = ui.NewForm("pagetest.literal", func(*ui.Cx, LiteralInput) error { return ui.Invalid("Email", "is taken") })
	looseForm   = ui.NewForm("pagetest.loose", func(*ui.Cx, LooseInput) error { return ui.Invalid("Email", "is taken") })
	typedForm   = ui.NewForm("pagetest.typed", func(*ui.Cx, TypedInput) error { return ui.Invalid("Email", "is taken") })
	rawForm     = ui.NewForm("pagetest.raw", func(*ui.Cx, RawInput) error { return ui.Invalid("Email", "is taken") })
)

// looseName is a control's name the generator cannot read.
func looseName() string { return "Pin" }

// dateType is the type of a control, a constant other than password
// whichever it returns.
func dateType(native bool) string {
	if native {
		return "date"
	}
	return "text"
}

// rawInputs is HTML a component of Go code writes: password inputs, one
// quoted, escaped and in capitals, one for a browser without scripting.
const rawInputs = `<INPUT value="" TYPE='PassWord' name="P&#105;n"><noscript><input type=password name=Spare></noscript>`
