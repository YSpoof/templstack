package templgen

import (
	"strings"

	"github.com/a-h/templ/parser/v2"
)

// ariaState reports an aria-* attribute written name?={ ... }: templ writes
// it with no value when the condition holds, and WAI-ARIA reads an empty
// state or property as its default, false or undefined, so a control marked
// aria-disabled?={ true } is announced as usable. A warning, not an error:
// the attribute builds, it only says the wrong thing.
func (f *file) ariaState(key parser.AttributeKey) {
	k, ok := key.(parser.ConstantAttributeKey)
	if !ok || !strings.HasPrefix(strings.ToLower(k.Name), "aria-") {
		return
	}
	f.warns = append(f.warns, Error{
		File: f.templPath, Line: int(k.NameRange.From.Line) + 1, Column: int(k.NameRange.From.Col) + 1,
		Msg: k.Name + "?={ ... } writes " + k.Name + " with no value, which assistive technology reads as false: write " + k.Name + "={ strconv.FormatBool(...) }",
	})
}
