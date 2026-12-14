// Package other registers an expression table that the tree app never
// imports.
package other

import "github.com/yspoof/templstack/ui/gen"

func init() { gen.RegisterScript("cdcd", "[]") }
