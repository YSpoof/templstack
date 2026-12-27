package templgen

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A function called with the results of one call, F(g()), has one argument
// for several parameters: the block stops at a templ.KV so called, and names
// it, where the builder read an argument that is not there. A marker or a
// State so called is an error of the file (argsWritten).
func TestBlockResultsAsArguments(t *testing.T) {
	_, files, warnings := generateSource(t, "results.templ", fmt.Sprintf(resultsPage, `<i class={ templ.KV(pair()) }>x</i>`))
	built := strings.Contains(string(files["results_templ.go"]), "BlockOpen(")
	if stop := "its body writes class item templ.KV(pair()) of type templ.KeyValue[string, bool]: "; built || len(warnings) != 1 || !strings.Contains(warnings[0].Error(), stop) {
		t.Errorf("built %v, warnings %v, want one that says %q", built, warnings, stop)
	}
	for body, want := range map[string]string{
		`<input type="radio" { BindGroup(group(s))... }/>`:  "results.templ:22:25: BindGroup takes its arguments written in the call",
		"{{ m := State(seeded(ctx)) }}\n<b>{ m.Get() }</b>": "results.templ:22:11: State takes its arguments written in the call",
	} {
		if err := generateError(t, "results.templ", fmt.Sprintf(resultsPage, body)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("the error is %v, want %q", err, want)
		}
	}
}

// generateError is generateSource for a source that may be refused: it
// returns the error.
func generateError(t *testing.T, name, src string) error {
	t.Helper()
	dir, err := os.MkdirTemp("testdata", "blocksource")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o666); err != nil {
		t.Fatal(err)
	}
	_, _, err = New().Package(dir)
	return err
}

const resultsPage = `package p

import (
	"context"

	"github.com/a-h/templ"
	. "github.com/yspoof/templstack/rx"
)

var _ templ.Component

func pair() (string, bool) { return "a", true }

func seeded(ctx context.Context) (context.Context, int) { return ctx, 1 }

func group(s Signal[string]) (Signal[string], string) { return s, "v" }

templ Page() {
	{{ n := State(ctx, 0) }}
	{{ s := State(ctx, "") }}
	if n.Get() > 0 || s.Get() == "" {
		%s
	}
}
`
