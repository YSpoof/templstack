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
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/coherence/blocks/view"
	"github.com/yspoof/templstack/internal/coherence/blocks/view/kit"
	"github.com/yspoof/templstack/internal/coherence/payload"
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
		"about:blank", "\u2028\u2029", "é😀", "a\tb\nc", "<!-- -->", "\x00", "a\x00b", strings.Repeat("long ", 200),
		// A safe scheme in upper and mixed case, a colon after a slash; what
		// a style's value may not hold, one character of it per text: a
		// function, a second declaration, an escape, a comment's star and
		// slash, a priority, a list, a quote.
		"HTTPS://Example.com/a?b=c", "MailTo:a@b.c", "a/b:c", "url(x)", "red;blue", `a\62 c`, "a*b", "a/b", "1px !important", "a,b", "a'b"}
	ints   = []int{0, 1, -1, 42, math.MaxInt64, math.MinInt64}
	floats = []float64{0, math.Copysign(0, -1), 1.5, 0.1 + 0.2, 123456, 1234567, 1e21, 1e-7, 1e-5, 0.0001, 5e-324, math.MaxFloat64, math.NaN(), math.Inf(1), math.Inf(-1)}
	lists  = [][]string{nil, {"a"}, {"a", "b", "c"}, {"x&y", `"q"`, "<b>"}}
)

// cases renders every case with every input.
func cases() map[string][]templ.Component {
	c := map[string][]templ.Component{"Elements": {view.Elements()}, "ConstantAttributes": {view.ConstantAttributes()}}
	for _, s := range texts {
		c["Texts"] = append(c["Texts"], view.Texts(s))
		c["Raw"] = append(c["Raw"], view.Raw(s))
		c["Spaces"] = append(c["Spaces"], view.Spaces(s))
		c["Escaping"] = append(c["Escaping"], view.Escaping(s))
		c["URLs"] = append(c["URLs"], view.URLs(s))
		c["Declarations"] = append(c["Declarations"], view.Declarations(s))
		c["Statements"] = append(c["Statements"], view.Statements(s))
		c["Components"] = append(c["Components"], view.Components(s))
		c["SignalParams"] = append(c["SignalParams"], view.SignalParams(s))
		c["OtherFileComponents"] = append(c["OtherFileComponents"], view.OtherFileComponents(s))
		c["OtherFileSignal"] = append(c["OtherFileSignal"], view.OtherFileSignal(s))
		c["OtherFileStruct"] = append(c["OtherFileStruct"], view.OtherFileStruct([]view.Member{{Name: s, Email: s + "@example.com"}, {Name: "b"}}))
		c["HandleParams"] = append(c["HandleParams"], view.HandleParams(s))
		c["OtherHandleParams"] = append(c["OtherHandleParams"], view.OtherHandleParams(s))
		c["PackageComponents"] = append(c["PackageComponents"], view.PackageComponents(s))
		c["PackageStruct"] = append(c["PackageStruct"], view.PackageStruct([]kit.Person{{Name: s, Email: s + "@example.com"}, {Name: "b" + s}}))
		c["PackageHandle"] = append(c["PackageHandle"], view.PackageHandle(s))
		c["Markers"] = append(c["Markers"], view.Markers(s))
		c["Toggles"] = append(c["Toggles"], view.Toggles(len(s)%2 == 0, s), view.Toggles(len(s)%2 == 1, s))
		c["Binds"] = append(c["Binds"], view.Binds(s, len(s)%2 == 0))
		c["CondAttrs"] = append(c["CondAttrs"], view.CondAttrs(s, true), view.CondAttrs(s, false))
		c["StaticAttrs"] = append(c["StaticAttrs"], view.StaticAttrs(s, len(s), float64(len(s))/3, len(s)%2 == 0))
		c["Events"] = append(c["Events"], view.Events(s))
		c["Named"] = append(c["Named"], view.Named(view.Label(s), view.Count(len(s)), view.Ratio(len(s))/7, view.Flag(len(s)%2 == 0)))
		// Shard handles a block holds (cases_shards.templ), function values
		// given to components (cases_funcargs.templ), options structs
		// holding components (cases_structs.templ), server events' window
		// handlers (cases_serverevents.templ) and a state only a component's
		// argument reads (cases_argstate.templ).
		c["ShardHandles"] = append(c["ShardHandles"], view.ShardHandles(s))
		c["FuncArgs"] = append(c["FuncArgs"], view.FuncArgs(s))
		c["StructComponents"] = append(c["StructComponents"], view.StructComponents(s))
		c["ServerEvents"] = append(c["ServerEvents"], view.ServerEvents(s))
		c["ArgState"] = append(c["ArgState"], view.ArgState(s))
		// The URL rule by attribute name and a style's value and escaping
		// (cases_urlnames.templ).
		c["URLNames"] = append(c["URLNames"], view.URLNames(s))
		c["StyleText"] = append(c["StyleText"], view.StyleText(s))
		c["CustomProps"] = append(c["CustomProps"], view.CustomProps(s, s+"x"))
	}
	for i, n := range ints {
		c["Branches"] = append(c["Branches"], view.Branches(n))
		c["NotFound"] = append(c["NotFound"], view.NotFound(texts[i], n))
		c["Switch"] = append(c["Switch"], view.Switch(n))
		c["BranchState"] = append(c["BranchState"], view.BranchState(n))
		c["Initializers"] = append(c["Initializers"], view.Initializers(n))
		for j, f := range floats {
			c["Numbers"] = append(c["Numbers"], view.Numbers(n, f, i%2 == 0))
			c["Formats"] = append(c["Formats"], view.Formats(n, f, texts[(i+j)%len(texts)]))
		}
	}
	c["Branches"] = append(c["Branches"], view.Branches(11), view.Branches(5))
	for _, n := range []int{0, 1, 3, -2} {
		c["Loops"] = append(c["Loops"], view.Loops(n))
	}
	c["Switch"] = append(c["Switch"], view.Switch(2), view.Switch(3), view.Switch(101))
	for _, b := range []bool{true, false} {
		c["BoolAttributes"] = append(c["BoolAttributes"], view.BoolAttributes(b))
	}
	for _, l := range lists {
		for _, s := range []string{"", "a", "b c", `x"&<`} {
			c["Classes"] = append(c["Classes"], view.Classes(s, l))
		}
		c["Rows"] = append(c["Rows"], view.Rows(l))
		c["RowState"] = append(c["RowState"], view.RowState(l))
		c["RowLists"] = append(c["RowLists"], view.RowLists(l))
		c["OtherFileRows"] = append(c["OtherFileRows"], view.OtherFileRows(l))
	}
	componentCases(c)
	handleCases(c)
	markerCases(c)
	boundSelectCases(c)
	optionTextCases(c)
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
	// Table and Location are, for a block that writes forms, the page's
	// table (its forms' descriptors) and address (forms_test.go).
	Table    string `json:"table"`
	Location string `json:"location"`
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

// normalized returns html without the payloads of its markers, JSON on the
// server and @N in the browser, which differ by design.
func normalized(html string) string { return payload.Strip(html, payload.Markers) }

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
		case !signalsMatch(r.Body, got.Signals):
			t.Errorf("%s: block %s: the signals of its markers: browser %s, server %s", r.Case, r.Ref, got.Signals, serverSignalsText(r.Body))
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
	for name, want := range files {
		have, err := os.ReadFile(filepath.Join("view", name))
		if err != nil || !bytes.Equal(have, want) {
			t.Errorf("view/%s is stale (%v): run templstack generate internal/coherence/blocks/view", name, err)
		}
	}
}

// templ's version pins the builder's rules (internal/templgen/blockjs.go):
// an upgrade must run this suite on purpose.
func TestTemplVersion(t *testing.T) {
	if v := templ.Version(); v != "v0.3.1118" {
		t.Fatalf("templ changed from v0.3.1118 to %s: check the block builder's rules", v)
	}
}

// tables returns the JavaScript object of the expression tables of the
// cases' files, by key: a block refers to the markers of a component of
// another file in that file's table.
func tables(t *testing.T) string {
	names, _ := filepath.Glob("view/*_templ.go")
	others, _ := filepath.Glob("view/*/*_templ.go")
	names = append(names, others...)
	var entries []string
	fset := token.NewFileSet()
	for _, name := range names {
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if sel, isSel := callFun(call); ok && isSel && sel.Sel.Name == "RegisterScript" {
				key, _ := strconv.Unquote(call.Args[0].(*ast.BasicLit).Value)
				source, _ := strconv.Unquote(call.Args[1].(*ast.BasicLit).Value)
				entries = append(entries, strconv.Quote(key)+": "+source)
			}
			return true
		})
	}
	if len(entries) == 0 {
		t.Fatal("no expression table in view")
	}
	return "{ " + strings.Join(entries, ", ") + " }"
}

func callFun(call *ast.CallExpr) (*ast.SelectorExpr, bool) {
	if call == nil {
		return nil, false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	return sel, ok
}

type result struct {
	HTML    string         `json:"html"`
	Signals jsontext.Value `json:"signals"`
	Error   string         `json:"error"`
}

// runNode runs the driver for plan with the expression tables of the
// cases' files and returns one result per region.
func runNode(t *testing.T, plan []region) []result {
	t.Helper()
	return runNodeTable(t, plan, tables(t))
}

// runNodeTable is runNode with the expression tables table.
func runNodeTable(t *testing.T, plan []region, table string) []result {
	t.Helper()
	var results []result
	for _, line := range runDriver(t, driver, plan, table) {
		var r result
		if err := json.Unmarshal([]byte(line), &r, jsontext.AllowInvalidUTF8(true)); err != nil {
			t.Fatalf("decoding %.200q: %v", line, err)
		}
		results = append(results, r)
	}
	if len(results) != len(plan) {
		t.Fatalf("%d results for %d blocks", len(results), len(plan))
	}
	return results
}

// runDriver runs program, a driver, after the constants it starts with:
// urls, $, table, the expression tables, and plan; it returns the lines
// the program printed.
func runDriver(t *testing.T, program string, plan any, table string) []string {
	t.Helper()
	urls := map[string]string{}
	for name, file := range map[string]string{"expr": "expr.js", "render": "blockRender.js", "wire": "wire.js", "wireValues": "wireValues.js", "reactive": "reactive.js",
		"forms": "formRender.js", "table": "signalTable.js", "dom": "test/fakeDom.mjs", "resource": "resource.js"} {
		abs, _ := filepath.Abs(filepath.Join("../../../browser", file))
		urls[name] = (&url.URL{Scheme: "file", Path: abs}).String()
	}
	planJSON, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	urlsJSON, _ := json.Marshal(urls)
	program = "const urls = " + string(urlsJSON) + ";\nconst $ = await import(urls.expr);\nconst table = " + table + ";\nconst plan = " + string(planJSON) + ";\n" + program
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
	if stderr.Len() > 0 {
		t.Logf("node wrote to stderr:\n%s", stderr.String())
	}
	return slices.Collect(strings.Lines(stdout.String()))
}

// A block whose capture holds fields it does not show stops: the page holds
// the names it shows and no email, and no block comment.
func TestUnreadFieldsStayOnTheServer(t *testing.T) {
	members := []view.Member{{Name: "ann", Email: "ann@example.com"}}
	for name, c := range map[string]templ.Component{
		"Unread": view.Unread(members), "UnreadWhole": view.UnreadWhole(members), "UnreadAlias": view.UnreadAlias(members),
		"UnreadBesideState": view.UnreadBesideState(members), "UnreadOther": view.UnreadOther(members),
		"UnreadKit": view.UnreadKit([]kit.Person{{Name: "ann", Email: "ann@example.com"}}),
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

// A block that does not build is rendered once by the server: the page has
// no block comment.
func TestStoppedBlocksStayOnTheServer(t *testing.T) {
	for name, c := range map[string]templ.Component{
		"OtherFileStops": view.OtherFileStops(),
	} {
		ctx := ui.NewContext(context.Background())
		var b bytes.Buffer
		if err := c.Render(ctx, &b); err != nil {
			t.Fatal(err)
		}
		if page := b.String(); strings.Contains(page, "ts%") {
			t.Errorf("%s: the page has a block:\n%s", name, page)
		}
	}
}
