// Package lib is checked again with its bodies (Loader.Source).
package lib

import "github.com/yspoof/templstack/internal/gosrc/testdata/source/dep"

// Double returns twice c.
func Double(c dep.Cents) dep.Cents { return c * 2 }
