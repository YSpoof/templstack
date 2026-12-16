package api

import (
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// FieldOptions cannot be captured as a whole: it holds a form and a signal.
type FieldOptions struct {
	Form  ui.Form[struct{ Email string }]
	Name  string
	Value rx.Signal[string]
	Inner Inner
}

// Inner holds a form one level down, and a value struct.
type Inner struct {
	Form ui.Form[struct{ Email string }]
	Size Size
}

// Size can be captured as a whole.
type Size struct{ Width, Height int }

// Hidden cannot be captured as a whole: it has an unexported field.
type Hidden struct {
	Name   string
	secret int
}

// WithBase promotes Label from the embedded Base; the embedded field keeps
// it from being captured as a whole.
type WithBase struct {
	Base
	Value rx.Signal[string]
}

// Base is embedded in WithBase.
type Base struct{ Label string }

var (
	wb          WithBase
	opts, other FieldOptions
	size        Size
	hidden      Hidden
)

// Paths maps a test name to an expression that reads field paths.
var Paths = map[string]any{
	"pathForm":       opts.Form.Error(opts.Name) != "",
	"pathSignal":     opts.Value.Get() + opts.Name,
	"pathSame":       opts.Name + opts.Name,
	"pathNested":     opts.Inner.Form.Error("Email") + rx.Format(opts.Inner.Size.Width),
	"pathTwo":        opts.Form.Error(opts.Name) + other.Form.Error(other.Name),
	"pathStruct":     opts.Inner.Size.Width + opts.Inner.Size.Height,
	"pathValue":      opts.Inner.Size,
	"pathHandler":    func() { opts.Value.Set(opts.Name) },
	"pathSizeFields": size.Width + size.Height,
	"pathHidden":     hidden.Name,
	"pathPromoted":   wb.Label + wb.Base.Label,
	"pathFormState":  rx.If(opts.Form.Pending(), "sending", opts.Form.Failed()),
}
