package ref

import (
	"context"
	"strings"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// KeepRef is the generated form of rx.Keep: the attribute
// data-templstack-keep="TOKEN" for the whole form, "TOKEN NAME ..." for the
// list form. The browser keeps an element only when its mark carries the
// token of the render it came with. It panics on a name the list form does
// not keep (render.KeepName), which templstack generate refuses in a
// template.
func KeepRef(ctx context.Context, names ...string) templ.Attributer {
	for _, name := range names {
		if !render.KeepName(name) {
			panic("rx.Keep: " + keepRefusal(name))
		}
	}
	value := strings.TrimSuffix(render.Marker(ctx, strings.Join(names, " ")), " ")
	return templ.OrderedAttributes{{Key: render.KeepAttribute, Value: value}}
}

// keepRefusal says why name cannot be kept.
func keepRefusal(name string) string {
	return "the attribute " + name + " cannot be kept: Keep keeps class, hidden, open, aria-* but aria-current, and data-* but the framework's"
}
