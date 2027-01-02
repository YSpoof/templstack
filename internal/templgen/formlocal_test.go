package templgen

import (
	"context"
	"net/url"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
)

// localSource is a template whose block reads a form's values twice: through
// a local that holds them and through a call of its own.
const localSource = `package local

import (
	. "github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

type In struct{ Name string }

var f = ui.NewForm("local.f", func(*ui.Cx, In) error { return nil })

templ Page() {
	{{ open := State(ctx, true) }}
	{{ v := f.Values(In{Name: "initial"}) }}
	<form { f.Attrs()... }>
		if open.Get() {
			<p>{ v.Name }</p>
			<p>{ f.Values(In{Name: "initial"}).Name }</p>
		}
	</form>
}
`

// A local that holds f.Values is the server's value, the documented limit: a
// block takes it as a capture, so after a 422 in place the browser shows
// what the server rendered it with, while a call in the block shows the
// failed submission.
func TestValuesHeldInALocal(t *testing.T) {
	_, files, warnings := generateSource(t, "local.templ", localSource)
	if len(warnings) > 0 {
		t.Fatal(warnings)
	}
	generated := string(files["local_templ.go"])
	if !strings.Contains(generated, `, open, v.Name, f)`) {
		t.Fatalf("the block does not capture the local's value: %s", generated)
	}
	m := regexp.MustCompile(`RegisterScript\("[0-9a-f]+", (".*")\)`).FindStringSubmatch(generated)
	if m == nil {
		t.Fatalf("no script: %s", generated)
	}
	table, err := strconv.Unquote(m[1])
	if err != nil {
		t.Fatal(err)
	}
	module := func(name string) string {
		abs, err := filepath.Abs(filepath.Join("../../browser", name))
		if err != nil {
			t.Fatal(err)
		}
		return strconv.Quote((&url.URL{Scheme: "file", Path: abs}).String())
	}
	// The block with the server's captures, its form answered in place.
	program := "const $ = await import(" + module("expr.js") + ");\n" +
		"await import(" + module("formRender.js") + ");\n" +
		"const [[block]] = " + table + ";\n" +
		`const form = { outcome: () => ({ input: { Name: "ann" } }) };` + "\n" +
		`process.stdout.write(block({ get: () => true }, "initial", form)({ esc: String }));`
	ctx, cancel := context.WithTimeout(t.Context(), testscale.Limit(time.Minute))
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", "--input-type=module", "-")
	cmd.Stdin = strings.NewReader(program)
	out, err := cmd.CombinedOutput()
	if want := "<p>initial</p><p>ann</p>"; err != nil || string(out) != want {
		t.Errorf("the browser shows %q, %v; want %q", out, err, want)
	}
}
