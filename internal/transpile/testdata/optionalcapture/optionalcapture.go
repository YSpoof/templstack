// Package optionalcapture holds expressions that capture an optional
// string, a *string, which travels as null or the string (type ?t, code o).
package optionalcapture

import (
	"strconv"

	"github.com/yspoof/templstack/rx"
)

var (
	lang  *string
	shown rx.Signal[string]
)

// Cases maps a test name to the expression under test.
var Cases = map[string]any{
	// A handler that captures the optional string.
	"handler": func() { shown.Set(*lang) },
	// A function value that captures it, given to a component.
	"funcValue": func(n int) string {
		if lang == nil {
			return "/" + strconv.Itoa(n)
		}
		return "/" + *lang + "/" + strconv.Itoa(n)
	},
}
