// Package templ stands in for github.com/a-h/templ in the tests, so that
// generated handlers type-check and run without that module. A component
// renders to a text that records what was rendered, so tests can read
// which functions ran, in which order and with which arguments.
package templ

// Component is the type pages return. children is what support.Wrap gives
// it, and nil otherwise.
type Component interface {
	Render(children Component) string
}

// Func makes a Component from a function.
type Func func(children Component) string

// Render calls f.
func (f Func) Render(children Component) string { return f(children) }

// Text returns a component that renders text.
func Text(text string) Component {
	return Func(func(Component) string { return text })
}

// Layout returns a component that renders name{children}.
func Layout(name string) Component {
	return Func(func(children Component) string {
		inner := ""
		if children != nil {
			inner = children.Render(nil)
		}
		return name + "{" + inner + "}"
	})
}

// Panic returns a component that panics when rendered, as a failing page.
func Panic(what string) Component {
	return Func(func(Component) string { panic(what) })
}

// SafeURL is a URL that needs no sanitising, as templ's.
type SafeURL string
