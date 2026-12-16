package blocks_test

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"go/ast"
	"go/parser"
	"go/token"
	"math"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/coherence/blocks/view"
	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/internal/templgen"
	"github.com/yspoof/templstack/ui"
)

//go:embed driver.js
var driver string

// Inputs of the cases: hostile and edge text, numbers at their limits.
var (
	texts = []string{"", "plain", `& < > " '`, `"><script>alert(1)</script>`, "javascript:alert(1)", "JAVASCRIPT:x", " javascript:x",
		"java\tscript:x", "httpſ://x", "ſcript:x", "\u212Aelvin:x", "mailto:a@b.c", "tel:1", "ftp://x", "/a/b?c=1&d=2#e", "a:b/c", "data:text/html,x",
		"about:blank", "\u2028\u2029", "é😀", "a\tb\nc", "<!-- -->", "\x00", "a\x00b", strings.Repeat("long ", 200)}
	ints   = []int{0, 1, -1, 42, math.MaxInt64, math.MinInt64}
	floats = []float64{0, math.Copysign(0, -1), 1.5, 0.1 + 0.2, 123456, 1234567, 1e21, 1e-7, 1e-5, 0.0001, 5e-324, math.MaxFloat64, math.NaN(), math.Inf(1), math.Inf(-1)}
	lists  = [][]string{nil, {"a"}, {"a", "b", "c"}, {"x&y", `"q"`, "<b>"}}
)

// cases renders every case with every input.
func cases() map[string][]templ.Component {
	c := map[string][]templ.Component{"Elements": {view.Elements()}, "ConstantAttributes": {view.ConstantAttributes()}}
	for _, s := range texts {
		c["Texts"] = append(c["Texts"], view.Texts(s))
		c["Spaces"] = append(c["Spaces"], view.Spaces(s))
		c["Escaping"] = append(c["Escaping"], view.Escaping(s))
		c["URLs"] = append(c["URLs"], view.URLs(s))
		c["Declarations"] = append(c["Declarations"], view.Declarations(s))
		c["Components"] = append(c["Components"], view.Components(s))
		c["Markers"] = append(c["Markers"], view.Markers(s))
		c["Toggles"] = append(c["Toggles"], view.Toggles(len(s)%2 == 0, s), view.Toggles(len(s)%2 == 1, s))
		c["Binds"] = append(c["Binds"], view.Binds(s, len(s)%2 == 0))
		c["CondAttrs"] = append(c["CondAttrs"], view.CondAttrs(s, true), view.CondAttrs(s, false))
		c["StaticAttrs"] = append(c["StaticAttrs"], view.StaticAttrs(s, len(s), float64(len(s))/3, len(s)%2 == 0))
		c["Events"] = append(c["Events"], view.Events(s))
		c["Named"] = append(c["Named"], view.Named(view.Label(s), view.Count(len(s)), view.Ratio(len(s))/7, view.Flag(len(s)%2 == 0)))
	}
	for i, n := range ints {
		c["Branches"] = append(c["Branches"], view.Branches(n))
		c["Switch"] = append(c["Switch"], view.Switch(n))
		c["BranchState"] = append(c["BranchState"], view.BranchState(n))
		for _, f := range floats {
			c["Numbers"] = append(c["Numbers"], view.Numbers(n, f, i%2 == 0))
		}
	}
	c["Branches"] = append(c["Branches"], view.Branches(11), view.Branches(5))
	c["Switch"] = append(c["Switch"], view.Switch(2), view.Switch(3), view.Switch(101))
	for _, b := range []bool{true, false} {
		c["BoolAttributes"] = append(c["BoolAttributes"], view.BoolAttributes(b))
	}
	for _, l := range lists {
		c["Rows"] = append(c["Rows"], view.Rows(l))
		c["RowState"] = append(c["RowState"], view.RowState(l))
		c["RowLists"] = append(c["RowLists"], view.RowLists(l))
	}
	return c
}

// region is one block in a render: its reference, payload, identities of
// state and the markup between its comments.
type region struct {
	Case    string         `json:"-"`
	Body    string         `json:"-"`
	Token   string         `json:"token"`
	Ref     string         `json:"ref"`
	Payload jsontext.Value `json:"payload"`
	States  jsontext.Value `json:"states"`
}

// regions returns the blocks of html, rendered with token.
func regions(t *testing.T, name, html, token string) []region {
	var out []region
	open, close := "<!--ts% "+token+" ", "<!--/ts% "+token
	for {
		i := strings.Index(html, open)
		if i < 0 {
			return out
		}
		html = html[i+len(open):]
		head, rest, _ := strings.Cut(html, "-->")
		ref, payload, _ := strings.Cut(head, " ")
		j := strings.Index(rest, close)
		if j < 0 {
			t.Fatalf("%s: no end comment", name)
		}
		tail, after, _ := strings.Cut(rest[j+len(close):], "-->")
		states := strings.TrimSpace(tail)
		if states == "" {
			states = "[]"
		}
		out = append(out, region{Case: name, Body: rest[:j], Token: token, Ref: ref, Payload: jsontext.Value(payload), States: jsontext.Value(states)})
		html = after
	}
}

// payloads matches the payload of each marker, JSON on the server and @N in
// the browser, which differ by design.
var payloads = []struct {
	re   *regexp.Regexp
	with string
}{
	{regexp.MustCompile(`<!--ts\$ ([^ ]+) ([^ ]+) [^>]*-->`), "<!--ts$ $1 $2 P-->"},
	{regexp.MustCompile(`<!--ts! ([^ ]+) ([^ ]+) ([^ ]+) [^>]*-->`), "<!--ts! $1 $2 $3 P-->"},
	{regexp.MustCompile(`(data-ts-[0-9a-f]+\.[0-9]+="[^ "]+ [^ "]+ [^ "]+) [^"]*"`), `$1 P"`},
	{regexp.MustCompile(`(data-ts-model="[^ "]+) [^"]*?((?: (?:lazy|debounce:[0-9]+))?)"`), `$1 P$2"`},
}

func normalized(html string) string {
	for _, p := range payloads {
		html = p.re.ReplaceAllString(html, p.with)
	}
	return html
}

// TestBlocksCoherence renders every case on the server and every block of
// it with the browser's function, with the captures the server's payload
// carries, and compares the markup byte for byte, payloads aside.
func TestBlocksCoherence(t *testing.T) {
	var plan []region
	for name, list := range cases() {
		for _, c := range list {
			ctx := ui.NewContext(context.Background())
			var b bytes.Buffer
			if err := c.Render(ctx, &b); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			found := regions(t, name, b.String(), render.From(ctx).Token())
			if len(found) == 0 {
				t.Fatalf("%s: no block in %s", name, b.String())
			}
			plan = append(plan, found...)
		}
	}
	results := runNode(t, plan)
	failures := 0
	for i, r := range plan {
		got := results[i]
		switch {
		case got.Error != "":
			t.Errorf("%s: block %s failed in the browser: %s", r.Case, r.Ref, got.Error)
		case normalized(got.HTML) != normalized(r.Body):
			t.Errorf("%s: block %s:\nserver  %q\nbrowser %q", r.Case, r.Ref, normalized(r.Body), normalized(got.HTML))
		default:
			continue
		}
		if failures++; failures > 20 {
			t.Fatal("too many failures")
		}
	}
	t.Logf("%d blocks compared", len(plan))
}

// The generated Go of the cases is what the generator writes now.
func TestBlocksCasesCurrent(t *testing.T) {
	dir, _ := filepath.Abs("view")
	files, _, err := templgen.New().Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	have, err := os.ReadFile("view/cases_templ.go")
	if err != nil || !bytes.Equal(have, files["cases_templ.go"]) {
		t.Fatalf("view/cases_templ.go is stale (%v): run templstack generate internal/coherence/blocks/view", err)
	}
}

// templ's version pins the builder's rules (internal/templgen/blockjs.go):
// an upgrade must run this suite on purpose.
func TestTemplVersion(t *testing.T) {
	if v := templ.Version(); v != "v0.3.1118" {
		t.Fatalf("templ changed from v0.3.1118 to %s: check the block builder's rules", v)
	}
}

// table returns the key and the source of the expression table of the cases.
func table(t *testing.T) (key, source string) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "view/cases_templ.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if sel, isSel := callFun(call); ok && isSel && sel.Sel.Name == "RegisterScript" {
			key, _ = strconv.Unquote(call.Args[0].(*ast.BasicLit).Value)
			source, _ = strconv.Unquote(call.Args[1].(*ast.BasicLit).Value)
		}
		return true
	})
	if source == "" {
		t.Fatal("no expression table in view/cases_templ.go")
	}
	return key, source
}

func callFun(call *ast.CallExpr) (*ast.SelectorExpr, bool) {
	if call == nil {
		return nil, false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return sel, ok
}

type result struct {
	HTML  string `json:"html"`
	Error string `json:"error"`
}

// runNode runs the driver for plan and returns one result per region.
func runNode(t *testing.T, plan []region) []result {
	key, source := table(t)
	urls := map[string]string{}
	for name, file := range map[string]string{"expr": "expr.js", "render": "blockRender.js", "wire": "wire.js", "reactive": "reactive.js"} {
		abs, _ := filepath.Abs(filepath.Join("../../../browser", file))
		urls[name] = (&url.URL{Scheme: "file", Path: abs}).String()
	}
	planJSON, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	urlsJSON, _ := json.Marshal(urls)
	program := "const urls = " + string(urlsJSON) + ";\nconst $ = await import(urls.expr);\nconst table = { " + strconv.Quote(key) + ": " + source + " };\nconst plan = " + string(planJSON) + ";\n" + driver
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatalf("node is not installed; the coherence suite needs it and never skips: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "--input-type=module", "-")
	cmd.Stdin = strings.NewReader(program)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("node failed: %v\n%s", err, stderr.String())
	}
	var results []result
	for line := range strings.Lines(stdout.String()) {
		var r result
		if err := json.Unmarshal([]byte(line), &r, jsontext.AllowInvalidUTF8(true)); err != nil {
			t.Fatalf("decoding %.200q: %v", line, err)
		}
		results = append(results, r)
	}
	if len(results) != len(plan) {
		t.Fatalf("%d results for %d blocks:\n%s", len(results), len(plan), stderr.String())
	}
	return results
}

// A block whose capture holds fields it does not show stops: the page holds
// the names it shows and no email, and no block comment.
func TestUnreadFieldsStayOnTheServer(t *testing.T) {
	members := []view.Member{{Name: "ann", Email: "ann@example.com"}}
	for name, c := range map[string]templ.Component{
		"Unread": view.Unread(members), "UnreadWhole": view.UnreadWhole(members), "UnreadAlias": view.UnreadAlias(members),
		"UnreadBesideState": view.UnreadBesideState(members),
	} {
		ctx := ui.NewContext(context.Background())
		var b bytes.Buffer
		if err := c.Render(ctx, &b); err != nil {
			t.Fatal(err)
		}
		page := b.String()
		if strings.Contains(page, "ann@example.com") || strings.Contains(page, "ts%") || !strings.Contains(page, "ann") && !strings.Contains(page, "1 members") {
			t.Errorf("%s: the page publishes the unread field or has a block:\n%s", name, page)
		}
	}
}
