package rx

import "github.com/yspoof/templstack/internal/render"

// Format returns the text form of v, the same text the browser shows for
// the value: integers in decimal, booleans as true or false, strings
// unchanged, and floating-point numbers as JavaScript writes them. Use it
// for a static value that has to match what a reactive one shows; templ's
// own { v } formats numbers differently. It takes the scalars of the wire
// format, bool, string, int and float64, and int64, the type reflect gives
// for every integer.
func Format[T render.Scalar | ~int64](v T) string { return render.Format(v) }
