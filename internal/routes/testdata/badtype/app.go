// Package badtype takes a parameter type without UnmarshalText: generation
// succeeds, and the generated file does not compile.
package badtype

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Home() templ.Component { return templ.Text("home") }
