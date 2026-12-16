// Package masks holds the input masks that the pages of two packages call
// from their handlers: the browser runs them translated, the server runs
// them as Go.
package masks

import "strings"

// CPF writes the first eleven digits of s as a CPF: 000.000.000-00.
func CPF(s string) string {
	out := ""
	for i, c := range strings.Split(digits(s), "") {
		switch i {
		case 3, 6:
			out += "."
		case 9:
			out += "-"
		case 11:
			return out
		}
		out += c
	}
	return out
}

// Phone writes the first eleven digits of s as a Brazilian mobile number:
// (00) 00000-0000.
func Phone(s string) string {
	out := ""
	for i, c := range strings.Split(digits(s), "") {
		switch i {
		case 0:
			out += "("
		case 2:
			out += ") "
		case 7:
			out += "-"
		case 11:
			return out
		}
		out += c
	}
	return out
}

// digits keeps the digits of s. Only the functions of this package call it.
func digits(s string) string {
	out := ""
	for _, c := range strings.Split(s, "") {
		if strings.Contains("0123456789", c) {
			out += c
		}
	}
	return out
}
