// Package masks holds input masks that the page of crosspkg calls from
// another package of the module.
package masks

import "strings"

// Digits keeps the digits of s.
func Digits(s string) string {
	out := ""
	for _, c := range strings.Split(s, "") {
		if strings.Contains("0123456789", c) {
			out += c
		}
	}
	return out
}

// Phone writes the digits of s as (00) 00000-0000.
func Phone(s string) string {
	out := ""
	for i, c := range strings.Split(Digits(s), "") {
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
