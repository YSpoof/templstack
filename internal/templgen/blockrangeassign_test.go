package templgen

import (
	"fmt"
	"strings"
	"testing"
)

// A range loop that assigns variables declared before it, for i, x = range,
// stops the block: the browser's loop declares its own variables, so the
// ones before it would keep their first values, in the rows and after the
// loop, where the server writes each element. A loop that declares its
// variables builds.
func TestBlockRangeAssigns(t *testing.T) {
	const page = `package p

import . "github.com/yspoof/templstack/rx"

templ Page(xs []string) {
	{{ n := State(ctx, 0) }}
	if n.Get() > 0 {
		{{ var i int }}
		{{ var x string }}
		%s {
			<b>{ i }{ x }</b>
		}
		<i>{ i }{ x }</i>
	}
}
`
	const stop = "its body has a for loop the browser cannot run: its range assigns variables declared before the loop, with =: declare the loop's own, with := (at assign.templ:10:"
	for header, stops := range map[string]bool{
		"for i, x = range xs":  true,
		"for _, x = range xs":  true,
		"for i = range xs":     true,
		"for i = range 3":      true,
		"for i, x := range xs": false,
		"for _, _ = range xs":  false, // only blanks: nothing is assigned
	} {
		t.Run(header, func(t *testing.T) {
			_, files, warnings := generateSource(t, "assign.templ", fmt.Sprintf(page, header))
			built := strings.Contains(string(files["assign_templ.go"]), "BlockOpen(")
			switch {
			case !stops && (len(warnings) > 0 || !built):
				t.Errorf("does not build: %v", warnings)
			case stops && (built || len(warnings) != 1 || !strings.Contains(warnings[0].Error(), stop)):
				t.Errorf("built %v, warnings %v, want one that says %q", built, warnings, stop)
			}
		})
	}
}
