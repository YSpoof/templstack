package rx

import (
	"fmt"
	"strings"

	"github.com/a-h/templ"
)

// Join returns the attributes of its parts as one templ.Attributer, in
// order: what a caller passes to a component that takes one, when it
// forwards several, @Dialog(Join(dlg.Attr(), on.Close(...))). A nil part
// adds nothing, and Join() is the empty list, for a caller with nothing
// to forward. templ.Join joins components; this one joins attributes.
//
// A ref names one element, and HTML keeps only the first of two data-ts-ref
// attributes: two refs among the parts fail the render. A component that
// spreads a ref of its own next to forwarded attributes joins them,
// <dialog { Join(own.Attr(), attrs)... }>, so that this check sees both.
func Join(parts ...templ.Attributer) templ.Attributer { return joined(parts) }

// joined is the list Join returns. It reads its parts when templ renders
// the spread, so that a part that builds its attributes then (a handler or
// a trigger) builds nothing for a component that never spreads the list.
type joined []templ.Attributer

func (j joined) Items() []templ.KeyValue[string, any] {
	var items templ.OrderedAttributes
	ref := ""
	for _, part := range j {
		if part == nil {
			continue
		}
		for _, item := range part.Items() {
			if item.Key == "data-ts-ref" {
				id := refID(item.Value)
				if ref != "" {
					panic(fmt.Sprintf("rx.Join: refs %s and %s on one element; a ref names one element, and an element has one ref", ref, id))
				}
				ref = id
			}
			items = append(items, item)
		}
	}
	return items
}

// refID is the identity of a ref in the value of its data-ts-ref attribute,
// without the render's token, which a message must not show.
func refID(value any) string {
	text := fmt.Sprint(value)
	return text[strings.LastIndexByte(text, ' ')+1:]
}
