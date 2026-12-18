// Package viewfields has pages whose views read resources, each with a
// field of the result that only something the page does not render reads.
package viewfields

import "github.com/yspoof/templstack/ui"

// Person is what the resources return.
type Person struct{ Name, Email, Secret string }

// A to D are the results of one page each.
type A struct{ Name, Email string }
type B struct{ Name, Email string }
type C struct{ Name, Email string }
type D struct{ Name, Email string }

var person = ui.NewResource0("viewfields.person", func(cx *ui.Cx) (Person, error) { return Person{}, nil })
var ra = ui.NewResource0("viewfields.a", func(cx *ui.Cx) (A, error) { return A{}, nil })
var rb = ui.NewResource0("viewfields.b", func(cx *ui.Cx) (B, error) { return B{}, nil })
var rc = ui.NewResource0("viewfields.c", func(cx *ui.Cx) (C, error) { return C{}, nil })
var rd = ui.NewResource0("viewfields.d", func(cx *ui.Cx) (D, error) { return D{}, nil })

func (b B) Display() string { return b.Name }

func mail(c C) string { return c.Email }
