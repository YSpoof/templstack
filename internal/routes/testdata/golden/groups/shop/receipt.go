package shop

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Receipt is inside the root layout only.
//
//templstack:page root
func Receipt() templ.Component { return templ.Panic("receipt") }
