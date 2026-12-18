package rejected

import "github.com/yspoof/templstack/rx"

// Listing holds an int64, which translated code holds but which does not
// travel.
type Listing struct {
	Count int64
}

// File holds an int64 inside a slice.
type File struct {
	Name string
	Size int64
}

var (
	listing Listing
	files   []File
)

// Ints lists integer forms that stay refused: a value that would travel,
// uintptr, and float to integer conversions.
var Ints = []any{
	func() int { return int(listing.Count) },         // want "capturing listing.Count of type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)"
	func(s rx.Signal[[]int64]) {},                    // want "parameter of type rx.Signal[[]int64]"
	func() int { return len(files) },                 // want "capturing files of type []rejected.File with the field File.Size of type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)"
	func() int8 { return 1 },                         // want "result of type int8 is not supported in a reactive expression; use int"
	func() { var p uintptr; _ = p },                  // want "var of type uintptr is not supported in a reactive expression; use int"
	func(f float64) int { return int(f) },            // want "conversion from float64 to int is not supported in a reactive expression: Go's result for a float out of range or not a number depends on the processor"
	func(f float64) int { return int(int32(f) + 1) }, // want "conversion from float64 to int32"
}
