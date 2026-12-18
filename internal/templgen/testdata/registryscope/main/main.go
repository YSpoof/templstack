// Package main joins the packages left and right, which declare one
// procedure name between them: the program panics at start. No generation
// reads this package's imports: neither left nor right imports the other.
package main

import (
	"github.com/yspoof/templstack/internal/templgen/testdata/registryscope/left"
	"github.com/yspoof/templstack/internal/templgen/testdata/registryscope/right"
)

func main() { _, _ = left.Joined, right.Joined }
