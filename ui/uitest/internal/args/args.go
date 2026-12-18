// Package args is a route tree for the tests of package uitest whose
// resources take a slice, a struct, a bool and a float64. Regenerate its Go
// with
//
//	go run ./cmd/templstack generate ui/uitest/internal/args
package args

import (
	"fmt"

	"github.com/yspoof/templstack/ui"
)

// Point is a struct argument.
type Point struct{ X, Y int }

// Sum adds the numbers of a slice.
var Sum = ui.NewResource1("args.sum", func(cx *ui.Cx, numbers []int) (int, error) {
	total := 0
	for _, n := range numbers {
		total += n
	}
	return total, nil
})

// Where writes a point.
var Where = ui.NewResource1("args.where", func(cx *ui.Cx, p Point) (string, error) {
	return fmt.Sprintf("%d,%d", p.X, p.Y), nil
})

// Flag writes a bool.
var Flag = ui.NewResource1("args.flag", func(cx *ui.Cx, on bool) (string, error) {
	return fmt.Sprintf("flag %t", on), nil
})

// Scale doubles a float64.
var Scale = ui.NewResource1("args.scale", func(cx *ui.Cx, x float64) (float64, error) { return 2 * x, nil })
