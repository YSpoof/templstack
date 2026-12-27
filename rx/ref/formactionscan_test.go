package ref_test

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/rx/ref"
)

// Security: the query of a page's address is the visitor's, up to 1 MiB of
// pairs. The forms of one render share one reading of it: after the first,
// a form allocates as it does at a short address, long or not.
func TestFormRefReadsTheQueryOnce(t *testing.T) {
	const forms = 200
	perForm := func(target string) float64 {
		ctx := renderCtx(target)
		ref.FormRef(ctx, refSignup)
		return testing.AllocsPerRun(forms, func() { ref.FormRef(ctx, refSignup) })
	}
	short := perForm("/list?a")
	for what, target := range map[string]string{
		"a long address":                        "/list?" + strings.Repeat("a&", 10_000),
		"a short one beside its reserved pairs": "/list?a&" + strings.Repeat("%5Fform&", 10_000),
		"many pairs under the limit":            "/list?" + strings.Repeat("a&", 2000),
	} {
		if got := perForm(target); got > short+2 {
			t.Errorf("%s: %v allocations per form, %v at a short address", what, got, short)
		}
	}
}
