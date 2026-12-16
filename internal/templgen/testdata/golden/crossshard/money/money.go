// Package money has functions that the page of crossshard calls where the
// server renders them: no translation, as before functions of other
// packages could be called.
package money

import "strconv"

// Format writes n cents.
func Format(n int) string { return strconv.Itoa(n) + " cents" }

// Title is the title in lang.
func Title(lang string) string { return "title-" + lang }
