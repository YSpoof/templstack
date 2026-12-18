// Package format writes dates, numbers, money and case the same way on the
// server and in the browser: each function has a JavaScript twin in
// browser/format.js, and a reactive expression that calls one runs the twin.
// Both are tested against the same tables (browser/testdata/format.json and a
// generated differential), so a page renders the same text on both sides.
//
// The functions are total: an argument outside the domain gives "", never a
// panic. Nothing reads a locale, a time zone database or the clock; names of
// months and weekdays, separators and currency signs are literal tables.
//
//	format.Date(t.DueMs, format.DMY, -180)  // "17/12/2026"
//	format.Money(-123456, format.BRL)       // "-R$ 1.234,56" (U+00A0 after R$)
//	format.Fixed(2.5, 0, format.PT)         // "3": half away from zero
//
// An application wraps a fixed argument in its own function, which an
// expression may call too:
//
//	func Dia(ms int) string { return format.Date(ms, format.DMY, -180) }
//
// Reactive expressions also map strings.ToUpper, strings.ToLower,
// url.QueryEscape, url.PathEscape and templ.URL to exact twins; see
// docs/functions.md, "Formatting".
package format

//go:generate go run ./internal/casetable/gen
