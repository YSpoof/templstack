// Package statekeys is a route tree of a page whose States are seeded from
// constants, from keys of URL state, through a Derived value, and from what
// the generator cannot classify: it marks each by its seed.
package statekeys

import (
	"context"
	"strconv"

	"github.com/yspoof/templstack/rx"
)

// start is a constant seed.
const start = 3

// fromContext is a helper the generator does not follow.
func fromContext(ctx context.Context) string { return "" }

// kind is a value of a type a type switch tells.
var kind any = 1

// double is a package-level function.
func double(n int) int { return 2 * n }

// goOpen makes a State in a Go file: no wrapper, unknown.
func goOpen(ctx context.Context) rx.Signal[bool] { return rx.State(ctx, false) }

// docTitle is the title of the document id.
func docTitle(id int) string { return "doc " + strconv.Itoa(id) }
