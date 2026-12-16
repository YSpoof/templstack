// Package masks has a function that reads a package variable, which the
// page of crosspkg calls.
package masks

var table = "-"

// Table reads a package variable.
func Table(s string) string { return s + table }
