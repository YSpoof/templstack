package templgen

import (
	"context"
	"fmt"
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

const ownValueSource = `package own

import (
	. "github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

type In struct{ Tags []string }

var f = ui.NewForm("own.f", func(*ui.Cx, In) error { return nil })

templ Page() {
	{{ open := State(ctx, true) }}
	<form { f.Attrs()... }>
		if open.Get() {
			<input type="checkbox" value="R&amp;D" { f.Field("Tags")... }/>
		}
	</form>
}
`

// ownValueProgram renders the block of a table with the browser's code, on a
// page that shows a failed submission of its form that sent R&D.
const ownValueProgram = `
globalThis.document ??= { baseURI: "http://localhost/" };
const $ = await import(%s);
await import(%s);
const { renderContext } = await import(%s);
const [[block]] = %s;
const form = { name: "own.f", key: "", errors: () => ({}), outcome: () => ({ texts: { Tags: ["R&D"] } }) };
const b = renderContext({ table: {}, token: "T", signals: new Map() });
process.stdout.write(block({ get: () => true }, form)(b));
`

// Rule: the browser's render checks a box whose value is written with
// character references as the server does (pagetest TestOwnValueWithReferences):
// by the text a browser reads there.
func TestOwnValueWithReferencesInBlock(t *testing.T) {
	src := generatedGo(t, "own.templ", ownValueSource)
	m := regexp.MustCompile(`RegisterScript\("[0-9a-f]+", (".*")\)`).FindStringSubmatch(src)
	if m == nil {
		t.Fatalf("no script: %s", src)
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
	ctx, cancel := context.WithTimeout(t.Context(), testscale.Limit(time.Minute))
	defer cancel()
	cmd := exec.CommandContext(ctx, "node", "--input-type=module", "-")
	cmd.Stdin = strings.NewReader(fmt.Sprintf(ownValueProgram, module("expr.js"), module("formRender.js"), module("blockRender.js"), table))
	out, err := cmd.CombinedOutput()
	if want := `<input type="checkbox" value="R&amp;D" name="Tags" checked`; err != nil || !strings.HasPrefix(string(out), want) {
		t.Errorf("the browser shows %s, %v; want %s", out, err, want)
	}
}
