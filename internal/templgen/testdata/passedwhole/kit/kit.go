// Package kit is a package of Go functions that pages hand structs to.
package kit

import "fmt"

// Describe is a Go function of another package: what it reads of its
// argument is unknown to the generator.
func Describe(v any) string { return fmt.Sprint(v) }
