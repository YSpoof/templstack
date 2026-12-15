package ref

import (
	"fmt"
	"strings"

	"github.com/a-h/templ"
)

// managers name, for an attribute that Class or Style writes whole, the
// marker that writes it and what a component passes it instead.
var managers = map[string][2]string{"class": {"Class", "classes"}, "style": {"Style", "styles"}}

// Beside is the generated form of a spread that stands next to Class or
// Style on the element named element, when the generator cannot see the
// spread's attribute names: a component's parameter, a variable, a call.
// managed are the attributes those markers write whole, class or style or
// both. The attributes of attrs are read when templ renders the spread, so
// that a forwarded handler stays built only then, and one named as a
// managed attribute, in any case, panics: HTML keeps the first of two, so
// one would be dropped or would replace the one the browser toggles. The
// names compare with Unicode case folding, a little wider than HTML's
// ASCII one (claſſ panics too), which only refuses more.
func Beside(element string, attrs templ.Attributer, managed ...string) templ.Attributer {
	return beside{element, attrs, managed}
}

type beside struct {
	element string
	attrs   templ.Attributer
	managed []string
}

func (b beside) Items() []templ.KeyValue[string, any] {
	items := b.attrs.Items()
	for _, item := range items {
		for _, name := range b.managed {
			if strings.EqualFold(item.Key, name) {
				m := managers[name]
				panic(fmt.Sprintf("rx.%s: the attributes spread on <%s> carry %s, which %s manages here: pass %s as a component parameter and give them to %s, or set them on an element around it",
					m[0], b.element, name, m[0], m[1], m[0]))
			}
		}
	}
	return items
}
