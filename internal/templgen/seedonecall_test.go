package templgen_test

import (
	"strings"
	"testing"
)

// TestSeedOfQueryFromOneCall: a State seeded with q.Get(), where one call
// supplies every argument of q's Query, meets no seed: the Query is refused
// (TestArgumentsFromOneCall), as a Derived written so is, before the seed
// is read. So is a State whose own arguments one call supplies.
func TestSeedOfQueryFromOneCall(t *testing.T) {
	const head = `package page

import (
	"context"

	. "github.com/yspoof/templstack/rx"
)

func args(ctx context.Context) (context.Context, string, string) { return ctx, "q", "" }

func pair(ctx context.Context) (context.Context, string) { return ctx, "" }

`
	for name, c := range map[string]struct{ body, refused string }{
		"query":   {"{{ q := Query(args(ctx)) }}\n\t{{ draft := State(ctx, q.Get()) }}\n\t<p>{ draft.Get() }</p>", "Query takes its arguments written in the call"},
		"state":   {"{{ draft := State(pair(ctx)) }}\n\t<p>{ draft.Get() }</p>", "State takes its arguments written in the call"},
		"derived": {"{{ q := Query(ctx, \"q\", \"\") }}\n\t{{ d := Derived(pair(ctx)) }}\n\t{{ draft := State(ctx, d.Get() + q.Get()) }}\n\t<p>{ draft.Get() }</p>", "Derived takes its arguments written in the call"},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := generateTemplate(t, head+"//templstack:page\ntempl Page() {\n\t"+c.body+"\n}\n")
			if err == nil || !strings.Contains(err.Error(), c.refused) {
				t.Errorf("error %v, want %s", err, c.refused)
			}
		})
	}
}
