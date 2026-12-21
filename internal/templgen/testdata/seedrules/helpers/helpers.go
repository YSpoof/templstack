// Package helpers is a package of the module whose functions seeds call.
package helpers

// Clamp returns n between low and high.
func Clamp(n, low, high int) int { return min(max(n, low), high) }
