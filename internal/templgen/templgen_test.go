package templgen_test

import (
	"bytes"
	"flag"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ/parser/v2"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/templgen"
)

// update rewrites the golden files and the expected errors. scripts/test.sh
// puts the packages after its arguments, where go test no longer reads
// flags, so the environment variable UPDATE_GOLDEN=1 does the same.
var update = flag.Bool("update", os.Getenv("UPDATE_GOLDEN") == "1", "rewrite the golden files")

// generator is shared, so imports are type-checked once for all tests.
var generator = templgen.New()

func caseDirs(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, filepath.Join(root, entry.Name()))
		}
	}
	return dirs
}

// TestGolden generates every package under testdata/golden, compares each
// file with name_templ.go.golden beside its template, and type-checks the
// package with the generated files.
func TestGolden(t *testing.T) {
	loader := gosrc.NewLoader()
	for _, dir := range caseDirs(t, "testdata/golden") {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			files, _, err := generator.Package(dir)
			if err != nil {
				t.Fatal(err)
			}
			// FormsFile, the fingerprints of the package's forms, has the
			// tests of foreign components (formprints_test.go).
			goldens, _ := filepath.Glob(filepath.Join(dir, "*.golden"))
			if _, ok := files[templgen.FormsFile]; !*update && (ok && len(goldens) != len(files)-1 || !ok && len(goldens) != len(files)) {
				t.Errorf("%d golden files for %d generated files", len(goldens), len(files))
			}
			for name, got := range files {
				if name == templgen.FormsFile {
					continue
				}
				golden := filepath.Join(dir, name+".golden")
				if *update {
					if err := os.WriteFile(golden, got, 0o666); err != nil {
						t.Fatal(err)
					}
				}
				want, err := os.ReadFile(golden)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(got, want) {
					t.Errorf("%s differs from %s:\n%s", name, golden, got)
				}
			}
			overlay := gosrc.Overlay{Files: files, Skip: templgen.IsOutput}
			if _, err := loader.Load(dir, overlay); err != nil {
				t.Errorf("generated files do not type-check:\n%v", err)
			}
			if again, _, err := generator.Package(dir); err != nil || !maps.EqualFunc(again, files, bytes.Equal) {
				t.Errorf("second generation differs (%v)", err)
			}
		})
	}
}

// TestPageTest generates package pagetest and compares the result with the
// generated file on disk, which the package's own test renders.
// UPDATE_GOLDEN=1 writes it.
func TestPageTest(t *testing.T) {
	files, _, err := generator.Package("pagetest")
	if err != nil {
		t.Fatal(err)
	}
	for name, got := range files {
		path := filepath.Join("pagetest", name)
		if *update {
			if err := os.WriteFile(path, got, 0o666); err != nil {
				t.Fatal(err)
			}
		}
		if want, err := os.ReadFile(path); err != nil || !bytes.Equal(got, want) {
			t.Errorf("%s is not what the generator writes (%v); run the test with UPDATE_GOLDEN=1", path, err)
		}
	}
}

// TestErrors generates every package under testdata/errors. Each holds the
// expected errors in a file named errors, one per line, with paths relative
// to the package directory.
func TestErrors(t *testing.T) {
	for _, dir := range caseDirs(t, "testdata/errors") {
		t.Run(filepath.Base(dir), func(t *testing.T) {
			files, _, err := generator.Package(dir)
			if files != nil {
				t.Error("got files, want none")
			}
			list, ok := err.(templgen.ErrorList)
			if !ok {
				t.Fatalf("error %v is not an ErrorList", err)
			}
			abs, _ := filepath.Abs(dir)
			var got strings.Builder
			for _, e := range list {
				e.File, _ = filepath.Rel(abs, e.File)
				got.WriteString(filepath.ToSlash(e.Error()) + "\n")
			}
			path := filepath.Join(dir, "errors")
			if *update {
				if err := os.WriteFile(path, []byte(got.String()), 0o666); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if got.String() != string(want) {
				t.Errorf("errors:\n%s\nwant:\n%s", got.String(), want)
			}
		})
	}
}

// TestSameBytesAsTempl generates templates without markers with templ's own
// command and with templgen, and requires the same bytes: one without
// state, and one that reads state only where it stays as templ writes it,
// which gives warnings but no change, each in a directory and once more two
// levels deeper. It depends on the options templgen copies from `templ
// generate -path root` at the module's root (-f generates one file there):
// the version header (-include-version, on by default), no timestamp
// (-include-timestamp, off by default), and the template's path relative to
// the module's root in templ's run-time errors. A templ upgrade that changes
// generation fails here.
func TestSameBytesAsTempl(t *testing.T) {
	const root = "testdata/tmpidentity"
	if err := os.RemoveAll(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(root) })
	module, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{
		"plain/plain":               "plain/plain",
		"plainstate/state":          "plainstate/state",
		"nested/deeper/plain":       "plain/plain",
		"nested/deeper/state/state": "plainstate/state",
	}
	for name, from := range names {
		if err := os.MkdirAll(filepath.Join(root, filepath.Dir(name)), 0o777); err != nil {
			t.Fatal(err)
		}
		src, err := os.ReadFile("testdata/golden/" + from + ".templ")
		if err != nil {
			t.Fatal(err)
		}
		path, err := filepath.Abs(filepath.Join(root, name+".templ"))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, src, 0o666); err != nil {
			t.Fatal(err)
		}
		out, err := exec.Command("go", "run", "github.com/a-h/templ/cmd/templ@"+templVersion(t), "generate", "-path", module, "-f", path).CombinedOutput()
		if err != nil {
			t.Fatalf("templ generate: %v\n%s", err, out)
		}
	}
	for name := range names {
		want, err := os.ReadFile(filepath.Join(root, name+"_templ.go"))
		if err != nil {
			t.Fatal(err)
		}
		files, _, err := generator.Package(filepath.Join(root, filepath.Dir(name)))
		if err != nil {
			t.Fatal(err)
		}
		if got := files[filepath.Base(name)+"_templ.go"]; !bytes.Equal(got, want) {
			t.Errorf("%s: templgen:\n%s\ntempl generate:\n%s", name, got, want)
		}
	}
}

// templVersion returns the templ version in go.mod, so the test runs the
// command of the same version.
func templVersion(t *testing.T) string {
	t.Helper()
	gomod, err := os.ReadFile("../../go.mod")
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.Lines(string(gomod)) {
		if f := strings.Fields(line); slices.Contains(f, "github.com/a-h/templ") && len(f) >= 2 {
			return f[slices.Index(f, "github.com/a-h/templ")+1]
		}
	}
	t.Fatal("no github.com/a-h/templ in go.mod")
	return ""
}

// TestWarnings checks that template code that reads state where the browser
// cannot follow it is reported, without failing generation.
// frameworkNames lists the runtime's events in the warning for a name it
// does not dispatch.
const frameworkNames = "templstack:navigate, templstack:leave, templstack:shard, templstack:beforeshard, templstack:error and templstack:flash"

// The texts of the warnings for if, for and switch.
const (
	hint           = "; to render it again when the state changes, make the component a shard with ui.NewShard1 (or NewShard0 to NewShard3) and pass the signal as its argument"
	rule           = "; a component is treated as a shard when its package passes it directly to ui.NewShard0 to NewShard3"
	shardLocalText = "reads state that is not an argument of this shard, so a change of it does not render the shard again; pass the signal as an argument of the shard, or read it in a reactive text"
)

// besideRef is the warning for the ref named ref spread on el beside a
// value that may carry a ref.
func besideRef(el, ref string) string {
	return "<" + el + "> spreads ref " + ref + " and another value that may carry a ref, and HTML keeps only the first data-ts-ref: " +
		"a ref in that value would be dropped; write { Join(" + ref + ".Attr(), attrs)... } with that value as attrs, which fails the render when both carry one"
}

// shardLocalText2 and shardLocalHint2 are the two halves of the shard's
// warning, around what stops a block.
const (
	shardLocalText2 = "reads state that is not an argument of this shard, so a change of it does not render the shard again"
	shardLocalHint2 = "; pass the signal as an argument of the shard, or read it in a reactive text"
)

// stops is the part of the warning of a block that names what stops it.
func stops(what, where string) string {
	return "; the browser cannot render it again because its body " + what + " (at " + where + ")"
}

// waits ends the warning for a derived value of the resource price, named
// v, read in a handler.
func waits(v string) string {
	return "reads a value derived from the resource price: while the value waits for the resource's answer, the read stops this function; read the resource here (price.Get, which waits for it), or show " + v + " on the page"
}

// published is the warning for a followed resource whose result holds a
// field the file never reads.
func published(resource, field string) string {
	return "the resource " + resource + " is followed by the browser, so its whole result is written into the page: field " + field + " is read nowhere in this file; return a view type that holds only what the page shows"
}

// statement is the construct of a block whose {{ }} statement the
// translator rejects with msg.
func statement(msg string) string {
	return "has a {{ }} statement the browser cannot run: " + msg
}

// initializer is the construct of a block whose initializer of an if or a
// switch the translator rejects with msg.
func initializer(msg string) string {
	return "has an initializer the browser cannot run: " + msg
}

// noRun is the construct of a block that the translator rejects.
func noRun(what string) string {
	return "has an expression the browser cannot run: " + what + " is not supported in a reactive expression"
}

// rowWrite is the warning for the per-row signal named name set after a
// wait.
func rowWrite(name string) string {
	return name + " is set after the handler waited for a procedure call, a stream, ui.CopyText or a resource read, and " + name +
		" is State declared inside a loop, which follows the row's position: when the list changes while the call waits, " +
		"the write lands on another row's state; keep row state in the list's signal (BindAt) or refresh the shard from the procedure (cx.Refresh)"
}

func TestWarnings(t *testing.T) {
	for name, want := range map[string][]string{
		"rowstate": {
			"rows.templ:18:31: " + rowWrite("shown"),
			"rows.templ:19:64: " + rowWrite("shown"),
			"rows.templ:20:56: " + rowWrite("shown"),
			"rows.templ:26:60: " + rowWrite("shown"),
			"rows.templ:27:31: " + rowWrite("shown"), // a resource read waits
		},
		"implicit": { // 22:5 and 25:6 are blocks
			"implicit.templ:28:13: reads state but is rendered once on the server; class does not follow state, write it with { Class(static, name, condition)... }",
			"implicit.templ:29:17: reads state but is rendered once on the server; write data-flag?={ ... } for an attribute that follows it",
		},
		"stringer": {
			"status.templ:13:13: reads state but is rendered once on the server; its type stringer.Status has a String or Error method, whose text templ prints but the browser cannot compute",
			"status.templ:13:25: reads state but is rendered once on the server; its type stringer.Status has a String or Error method, whose text templ prints but the browser cannot compute",
		},
		"plaintext": nil,
		"shards": {
			// Blocks: helpers 17, 33, 48 and 54, results 24, 27, 30, 33 and 42.
			"helpers.templ:42:5: reads state but is rendered once on the server" + stops("reads q of type rx.Signal[T], which holds a type parameter: a generic component may only pass such values on to a component", "helpers.templ:42:16") + hint + rule, // Generic
		},
		"indirectstate": {
			"state.templ:10:5: reads state but is rendered once on the server" + stops(noRun("receiver of store.Count of type indirectstate.store with the unexported field count of indirectstate.store"), "state.templ:10:5") + hint,
			"state.templ:13:5: reads state but is rendered once on the server" + stops(noRun("indexing a []rx.Signal[int]"), "state.templ:13:5") + hint,
			"state.templ:16:14: reads state but is rendered once on the server; write data-a?={ ... } for an attribute that follows it",
			"state.templ:16:45: reads state but is rendered once on the server; write data-b?={ ... } for an attribute that follows it",
		},
		"reactivity": {
			"dot.templ:13:27: this derived value reads no state, so it never changes; it stays a constant",
		},
		"customevents": {
			`events.templ:14:16: event "zzzzzz" is not a known event; if it is a standard event of elements, report it; binding it as written`,
			`events.templ:14:63: event "webkitanimationend" is not a known event; if it is a standard event of elements, report it; binding it as written`,
		},
		"blocks": nil,
		"switchblocks": { // every other switch builds
			"switch.templ:55:3: reads state but is rendered once on the server" + stops("has a fallthrough: list the values in one case, or repeat the markup", "switch.templ:57:4") + hint,
			"switch.templ:100:3: reads state but is rendered once on the server" + stops(noRun("capturing x of type any"), "switch.templ:99:9") + hint,
		},
		"blockcaptures": {
			"captures.templ:13:5: reads state but is rendered once on the server" + stops("reads users, whose fields User.Email, User.Admin, User.Team, User.Phone, User.Office and 1 more the block does not show; they would be written into the page: range a view type that holds only what the block shows, keep the value in state knowingly with State, or write //templstack:static", "captures.templ:14:21") + hint,
			"captures.templ:43:5: reads state but is rendered once on the server" + stops("reads projects, whose field Owner.Email the block does not show; they would be written into the page: range a view type that holds only what the block shows, keep the value in state knowingly with State, or write //templstack:static", "captures.templ:44:21") + hint,
			"captures.templ:53:5: reads state but is rendered once on the server" + stops("has an expression the browser cannot run: indexing a map[string]blockcaptures.Card is not supported in a reactive expression", "captures.templ:54:8") + hint,
			"captures.templ:62:5: reads state but is rendered once on the server" + stops("reads users, whose fields User.Name, User.Email, User.Admin, User.Team, User.Phone and 2 more the block does not show; they would be written into the page: range a view type that holds only what the block shows, keep the value in state knowingly with State, or write //templstack:static", "captures.templ:63:8") + hint,
			"captures.templ:70:5: reads state but is rendered once on the server" + stops("reads users, whose fields User.Email, User.Admin, User.Team, User.Phone, User.Office and 1 more the block does not show; they would be written into the page: range a view type that holds only what the block shows, keep the value in state knowingly with State, or write //templstack:static", "captures.templ:71:21") + hint,
			"captures.templ:98:5: reads state but is rendered once on the server" + stops("has an expression the browser cannot run: capturing secrets of type []blockcaptures.secret with the unexported field token of blockcaptures.secret is not supported in a reactive expression", "captures.templ:99:21") + hint,
			"captures.templ:107:5: reads state but is rendered once on the server" + stops("has an expression the browser cannot run: capturing tags of type []blockcaptures.tagged with the tagged field Name of blockcaptures.tagged is not supported in a reactive expression", "captures.templ:108:21") + hint,
			"captures.templ:154:6: reads state but is rendered once on the server" + stops("reads users, whose fields User.Email, User.Admin, User.Team, User.Phone, User.Office and 1 more the block does not show; they would be written into the page: range a view type that holds only what the block shows, keep the value in state knowingly with State, or write //templstack:static", "captures.templ:154:20") + hint,
			"captures.templ:182:5: reads state but is rendered once on the server" + stops("reads contacts, whose field Contact.Email the block does not show; they would be written into the page: range a view type that holds only what the block shows, keep the value in state knowingly with State, or write //templstack:static", "captures.templ:183:21") + hint,
			"captures.templ:204:5: reads state but is rendered once on the server" + stops("reads owners, whose field Owner.Email the block does not show; they would be written into the page: range a view type that holds only what the block shows, keep the value in state knowingly with State, or write //templstack:static", "captures.templ:205:21") + hint,
			"captures.templ:217:5: reads state but is rendered once on the server" + stops("reads users, whose fields User.Email, User.Admin, User.Team, User.Phone, User.Office and 1 more the block does not show; they would be written into the page: range a view type that holds only what the block shows, keep the value in state knowingly with State, or write //templstack:static", "captures.templ:218:21") + hint,
			"captures.templ:230:5: reads state but is rendered once on the server" + stops("reads users, whose fields User.Email, User.Admin, User.Team, User.Phone, User.Office and 1 more the block does not show; they would be written into the page: range a view type that holds only what the block shows, keep the value in state knowingly with State, or write //templstack:static", "captures.templ:231:21") + hint,
			"captures.templ:244:5: reads state but is rendered once on the server" + stops("reads users, whose fields User.Email, User.Admin, User.Team, User.Phone, User.Office and 1 more the block does not show; they would be written into the page: range a view type that holds only what the block shows, keep the value in state knowingly with State, or write //templstack:static", "captures.templ:245:21") + hint,
			"captures.templ:301:5: reads state but is rendered once on the server" + stops("reads residents, whose field Resident.Email the block does not show; they would be written into the page: range a view type that holds only what the block shows, keep the value in state knowingly with State, or write //templstack:static", "captures.templ:302:21") + hint,
		},
		"blockstops": {
			"forms.templ:7:5: reads state but is rendered once on the server" + stops(`spreads answers.Field("Agree") on a checkbox or radio whose value "on" its field reads as true: write value="true", as a failed submission writes it back`, "forms.templ:8:28") + hint,
			"forms.templ:10:5: reads state but is rendered once on the server" + stops(`spreads answers.Field("Score") on a checkbox or radio of a field of type float64, whose values a failed submission writes back in a form the browser does not compare: use a string or an int field`, "forms.templ:11:40") + hint,
			"forms.templ:13:5: reads state but is rendered once on the server" + stops(`spreads answers.Field("Count") on a checkbox or radio whose value, of type string, its field of type int may read in another form: write a value of the field's type`, "forms.templ:14:44") + hint,
			"forms.templ:16:5: reads state but is rendered once on the server" + stops("spreads answers.Field(path) with a path the generator cannot follow: write a constant path, or f.Name with constant parts", "forms.templ:17:24") + hint,
			"forms.templ:19:5: reads state but is rendered once on the server" + stops("spreads the attributes of held.Form, which is no variable: bind the form first, {{ rf := f.At(key) }}, or pass it as a parameter", "forms.templ:20:11") + hint,
			"forms.templ:22:5: reads state but is rendered once on the server" + stops(`spreads answers.Field("Picks") on a checkbox or radio whose value "01" its field reads as 1: write value="1", as a failed submission writes it back`, "forms.templ:23:39") + hint,
			"forms.templ:25:5: reads state but is rendered once on the server" + stops(`writes a password input with answers.Field(path + ""), whose path the generator cannot follow to keep it from ever being given back: pass a constant path (or f.Name with constant parts) and a form of a named input type, or write the input in the explicit style and name its field in ui.Sensitive`, "forms.templ:26:28") + hint,
			"marked.templ:14:5: reads state but is rendered once on the server" + stops("calls serverOnly, which is marked //templstack:server, so the browser cannot render it; place it as an island: a shard of serverOnly with at most three arguments (ui.NewShard0 to ui.NewShard3), or mark the page //templstack:server", "marked.templ:15:4") + hint,
			"raw.templ:12:5: reads state but is rendered once on the server" + stops("writes templ.Raw of HTML the browser cannot compute (calling fmt.Sprint is not supported in a reactive expression): return the HTML from a resource, or place it through a shard", "raw.templ:13:14") + hint,
			"raw.templ:15:5: reads state but is rendered once on the server" + stops("writes templ.Raw with errors: pass the HTML alone, and handle the errors where it is made", "raw.templ:16:4") + hint,
			"shadow.templ:8:5: reads state but is rendered once on the server" + stops("writes a <template> that has, or through a spread may have, shadowrootmode: only a document's own markup attaches a declared shadow root; render it on the server: keep the element outside the block, or attach the shadow root from a script", "shadow.templ:9:8") + hint,
			"static.templ:9:5: reads state but is rendered once on the server" + stops("holds a block marked //templstack:static, which only the server renders: the whole block stays on the server; move the marked block out of this one, or, to keep its markup out of public code (a page's view renders a marked block too), mark the page //templstack:server REASON or place the markup through a shard", "static.templ:10:3") + hint,
			"stops.templ:14:5: reads state that is not an argument of this shard, so a change of it does not render the shard again" + stops("declares state inside a shard", "stops.templ:15:6") + "; pass the signal as an argument of the shard, or read it in a reactive text",
			"stops.templ:47:5: reads state but is rendered once on the server" + stops("renders { children... }", "stops.templ:48:1") + hint,
			"stops.templ:56:5: reads state but is rendered once on the server" + stops("places a shard inside a block, which renders again in the browser: place it at page level, inside an element that state hides (hidden?={ … }), and with Lazy it loads when first shown", "stops.templ:57:4") + hint,
			"stops.templ:62:5: reads state but is rendered once on the server" + stops("calls ui.Scripts, which belongs to the head of a layout or of the framework's document", "stops.templ:63:4") + hint,
			"stops.templ:76:5: reads state but is rendered once on the server" + stops("declares LocalStorage inside a block, which renders again in the browser: declare it at page level", "stops.templ:77:6") + hint,
			"stops.templ:80:6: reads state but is rendered once on the server" + stops("declares state in a row whose element has no data-templstack-key or id", "stops.templ:80:6") + hint,
			"stops.templ:89:5: reads state but is rendered once on the server" + stops("calls elsewhere, whose body writes class item map[string]bool{…} of type map[string]bool: write templ.KV(name, on) per class", "other.templ:4:13") + hint,
			"stops.templ:92:5: reads state but is rendered once on the server" + stops("calls c with children", "stops.templ:93:4") + hint,
			"stops.templ:100:5: reads state but is rendered once on the server" + stops("calls rec, which calls itself", "stops.templ:30:4") + hint,
			"stops.templ:103:5: reads state but is rendered once on the server" + stops("calls ownBlock, which renders a block of its own", "stops.templ:104:4") + hint,
			"stops.templ:106:5: reads state but is rendered once on the server" + stops("passes a templ.Component", "stops.templ:107:3") + hint,
			"stops.templ:109:5: reads state but is rendered once on the server" + stops("writes a <script> element", "stops.templ:110:3") + hint,
			"stops.templ:112:5: reads state but is rendered once on the server" + stops("writes a <style> element", "stops.templ:113:3") + hint,
			"stops.templ:115:5: reads state but is rendered once on the server" + stops("writes Class={ ... }: write the name class in lower case", "stops.templ:116:6") + hint,
			"stops.templ:118:5: reads state but is rendered once on the server" + stops("writes style={ ... }, which is removed: write { Style(\"STATIC\", \"property\", value)... } (reactive or not), a constant style=\"…\", or a class", "stops.templ:119:6") + hint,
			"stops.templ:124:5: reads state but is rendered once on the server" + stops("writes an attribute in the srcdoc context", "stops.templ:125:11") + hint,
			"stops.templ:127:5: reads state but is rendered once on the server" + stops(statement("a, b := 1, 2 assigns several values in one statement: write one assignment per statement"), "stops.templ:128:6") + hint,
			"stops.templ:131:6: reads state but is rendered once on the server" + stops("has a for loop the browser cannot run: range loop over map[string]int is not supported in a reactive expression: a map's order differs between runs; range a slice in the order wanted", "stops.templ:131:6") + hint,
			"stops.templ:134:5: reads state but is rendered once on the server" + stops(initializer("m, k := n.Get(), 2 assigns several values in one statement: write one assignment per statement"), "stops.templ:134:5") + hint,
			"stops.templ:137:9: reads state but is rendered once on the server" + stops("has a type switch: switch on a value", "stops.templ:137:9") + hint,
			"stops.templ:141:9: reads state but is rendered once on the server" + stops("has a fallthrough: list the values in one case, or repeat the markup", "stops.templ:144:4") + hint,
			"stops.templ:148:5: reads state but is rendered once on the server" + stops("writes { lvl }, which templ writes with blockstops.level.String: write { lvl.String() }, or format it in the resource", "stops.templ:149:8") + hint,
			"stops.templ:151:5: reads state but is rendered once on the server" + stops("uses ConfirmLeave with a message the browser cannot compute (calling fmt.Sprint is not supported in a reactive expression): write the message from constants and parameters, or compute it in the resource", "stops.templ:152:11") + hint,
			"stops.templ:154:5: reads state but is rendered once on the server" + stops("calls outside, which reads prefix, a variable outside its parameters", "stops.templ:42:7") + hint,
			"stops.templ:157:5: reads state but is rendered once on the server" + stops("has an expression the browser cannot run: calling fmt.Sprint is not supported in a reactive expression", "stops.templ:158:14") + hint,
			"stops.templ:168:2: templstack:static stands before a block that reads no state: the mark only keeps this markup out of the blocks that render this component",
			"stops.templ:172:2: templstack:static stands before no if, for or switch; remove it",
			"stops.templ:174:5: reads state but is rendered once on the server" + stops("calls a component inside <textarea>", "stops.templ:175:3") + hint,
			"stops.templ:177:5: reads state but is rendered once on the server" + stops("writes a doctype", "stops.templ:178:3") + hint,
			"stops.templ:180:5: reads state but is rendered once on the server" + stops("computes an attribute name", "stops.templ:181:6") + hint,
			"stops.templ:183:6: this loop's rows have no data-templstack-key or id: when the list changes, rows are matched by position, so typed text and focus may move to another item",
			"stops.templ:186:5: reads state but is rendered once on the server" + stops("writes a <script> element", "stops.templ:187:3") + hint,
			"stops.templ:189:5: reads state but is rendered once on the server" + stops("writes a <style> element", "stops.templ:190:3") + hint,
			"stops.templ:192:5: reads state but is rendered once on the server" + stops("calls a component inside <textarea>", "stops.templ:193:3") + hint,
			// stateful is built for Before first, then called from the shard Later.
			"stops.templ:213:5: " + shardLocalText2 + stops("declares state inside a shard", "stops.templ:214:4") + shardLocalHint2,
			"stops.templ:225:5: " + shardLocalText2 + stops("declares state inside a shard", "stops.templ:226:4") + shardLocalHint2,
			"stops.templ:240:6: reads state but is rendered once on the server" + stops("declares state in a row whose element has no data-templstack-key or id", "stops.templ:240:6") + hint,
			"stops.templ:257:7: reads state but is rendered once on the server" + stops("is inside <svg>, whose markup the browser cannot render again there", "stops.templ:257:7") + hint,
			"stops.templ:273:6: reads state but is rendered once on the server" + stops("is inside <math>, whose markup the browser cannot render again there", "stops.templ:273:6") + hint,
			"stops.templ:287:5: reads state but is rendered once on the server" + stops("calls scaled, which multiplies floating-point values: a block does not change the Go of a component", "stops.templ:288:4") + hint,
			"stops.templ:295:5: reads state but is rendered once on the server" + stops("reads people, whose field person.Email the block does not show; they would be written into the page: range a view type that holds only what the block shows, keep the value in state knowingly with State, or write //templstack:static", "stops.templ:296:21") + hint,
			"stops.templ:305:5: reads state but is rendered once on the server" + stops("calls ui.Fail: decide in the resource, with cx.Fail(status) or cx.Redirect(to), and read it; ui.NotFound(c) may stay in a template; or mark the page //templstack:server", "stops.templ:306:4") + hint,
			"stops.templ:313:5: reads state but is rendered once on the server" + stops("calls written, a component written in Go", "stops.templ:314:4") + hint,
			"stops.templ:320:5: reads state but is rendered once on the server" + stops("writes class item map[string]bool{…} of type map[string]bool: write templ.KV(name, on) per class", "stops.templ:321:19") + hint,
			"stops.templ:328:5: reads state but is rendered once on the server" + stops("declares a derived value that reads no state: write {{ x := expr }}", "stops.templ:329:6") + hint,
			"stops.templ:329:24: this derived value reads no state, so it never changes; it stays a constant",
			"stops.templ:341:5: reads state but is rendered once on the server" + stops("uses m, attributes from outside the block or the view: a map does not travel; write the templ.Attributes literal inside it", "stops.templ:342:13") + hint,
			"stops.templ:350:5: reads state but is rendered once on the server" + stops("spreads templ.Attributes with the key k: write each key as a constant attribute name", "stops.templ:351:25") + hint,
			"stops.templ:353:5: reads state but is rendered once on the server" + stops(`spreads templ.Attributes with the key "onclick", an attribute in the event context: use a handler of package on`, "stops.templ:354:25") + hint,
			"stops.templ:356:5: reads state but is rendered once on the server" + stops(`spreads templ.Attributes with the key "data-l" of type level, which templ skips or the browser cannot write: give it a string, an int, a float64, a bool, a templ.SafeURL or templ.KV(string, bool)`, "stops.templ:357:35") + hint,
			"stops.templ:367:5: reads state but is rendered once on the server" + stops("calls templ.GetChildren: write { children... } where the children go", "stops.templ:368:14") + hint,
			"stops.templ:376:5: reads state but is rendered once on the server" + stops("calls ui.Head inside a block, which renders again in the browser: call it at page level, outside an if, a for or a switch over state", "stops.templ:377:4") + hint,
			"stops.templ:394:5: reads state but is rendered once on the server" + stops("uses a inside a for loop, attributes made outside it that may hold a handler or a trigger: make them inside the loop, or spread them outside it", "stops.templ:388:35") + hint,
			"stops.templ:397:5: reads state but is rendered once on the server" + stops("spreads linkAttrs(), attributes a Go function makes: write the templ.Attributes literal in the template", "stops.templ:398:8") + hint,
			"stops.templ:400:5: reads state but is rendered once on the server" + stops("makes a component value of attrsArg with attributes that may hold a handler or a trigger: call the component with @ where it renders", "stops.templ:406:19") + hint,
			"stops.templ:420:5: reads state but is rendered once on the server" + stops("renders shownOptions.Actions, a templ.Component in a field of a struct, which the browser cannot hold: pass the component as the children of the call, or as an argument of its own", "stops.templ:421:4") + hint,
		},
		// Names, Contacts and the page Home build with components of
		// rows.templ and label.templ.
		"othercomponents": {
			"list.templ:22:5: reads state but is rendered once on the server" + stops("calls greet, whose body viewer(ctx) reads the request through ctx: a universal template reads data only through resources; call a resource and pass what it returns, or mark the component //templstack:server", "rows.templ:17:7") + hint,
			"list.templ:31:5: reads state but is rendered once on the server" + stops("calls ping, whose body calls pong, whose body calls ping, which calls itself", "list.templ:38:4") + hint,
			"list.templ:46:5: reads state but is rendered once on the server" + stops("reads people, whose field Person.Email the block does not show; they would be written into the page: range a view type that holds only what the block shows, keep the value in state knowingly with State, or write //templstack:static", "list.templ:47:21") + hint,
		},
		"statewarnings": { // 10, 13 and 16 are blocks
			"state.templ:19:21: reads state but is rendered once on the server; write data-big?={ ... } for an attribute that follows it",
			"state.templ:19:47: reads state but is rendered once on the server; class does not follow state, write it with { Class(static, name, condition)... }",
		},
		"crossform": nil,
		"boundselect": {
			"selects.templ:13:19: reads state but is rendered once on the server; an option's value in a select with a binding or a form's Field is written once: to follow the state, write the options in a block inside the select, a for over the signal's list",
			// FormMultipleState: a form's multiple select warns as a bound one.
			"selects.templ:159:20: reads state but is rendered once on the server; an option's value in a select with a binding or a form's Field is written once: to follow the state, write the options in a block inside the select, a for over the signal's list",
		},
		"sharedhandlers": {
			"shared.templ:58:7: reads state but is rendered once on the server; it calls label, a shared handler function, which a reactive text cannot call; call a package function with the values instead",
		},
		"frameworkevents": {
			`names.templ:14:26: event "templstack:flash" carries its detail as an object, which never reaches a handler: spread { on.Flash(func(f on.FlashMessage) { ... })... } on an element instead`,
			`names.templ:15:26: event "templstack:error" carries its detail as an object, which never reaches a handler: spread { on.Failure(func(f on.RequestFailure) { ... })... } on an element instead`,
			`names.templ:16:26: the runtime dispatches no event "templstack:flsh"; its events are ` + frameworkNames,
			`names.templ:18:14: event "templstack:navigate" is dispatched on the document only and never reaches an element: write { on.Document(on.Event(...))... }`,
			`names.templ:19:24: event "templstack:shard" is dispatched on the document only and never reaches the window: write { on.Document(on.Event(...))... }`,
			`names.templ:20:14: the runtime dispatches no event "TEMPLSTACK:leave"; its events are ` + frameworkNames,
		},
		"ownref": { // beside.templ: Known and Leave are silent, Unknown warns
			"beside.templ:60:9: " + besideRef("div", "own"),
			"beside.templ:61:9: " + besideRef("div", "other"),
			"beside.templ:62:9: " + besideRef("div", "third"),
			"beside.templ:62:29: " + besideRef("div", "fourth"),
			"dialog.templ:14:12: " + besideRef("dialog", "own"),
		},
		"resources": {
			"published.templ:15:7: " + published("team", "Member.Email"),
			"reads.templ:38:5: " + published("account", "Account.Email"),
			"waits.templ:20:39: twice.Get() " + waits("twice"),
			"waits.templ:23:70: cost.Get() " + waits("cost"),
			"waits.templ:24:46: cost.Get() " + waits("cost"),
			"waits.templ:27:48: late.Get() " + waits("late"),
			"waits.templ:28:39: late.Get() " + waits("late"),
			"waits.templ:34:8: posts.Get(ctx, 1) is read once here: a component given the value does not show a later refresh or argument change; read the resource in the component, or keep the first value with {{ v := posts.Get(ctx, 1) }}; nothing to do where every page that shows it is marked csr=false (the browser renders nothing again there)",
		},
		"statements": { // Counts, Across, Loops, Field, Inits and Counted build
			"statements.templ:118:7: this loop's rows have no data-templstack-key or id: when the list changes, rows are matched by position, so typed text and focus may move to another item",
			"statements.templ:133:5: reads state but is rendered once on the server" + stops(statement("a, b := 1, 2 assigns several values in one statement: write one assignment per statement"), "statements.templ:134:6") + hint,
			"statements.templ:137:5: reads state but is rendered once on the server" + stops(statement("writes the field p.Name: a template writes only whole locals; declare a local with the new value"), "statements.templ:138:6") + hint,
			"statements.templ:141:5: reads state but is rendered once on the server" + stops(statement("writes outer, which this template does not own: declare a local"), "statements.templ:142:6") + hint,
			"statements.templ:145:5: reads state but is rendered once on the server" + stops(statement("writes parameter s: declare a local, as x := s, and write it"), "statements.templ:146:6") + hint,
			"statements.templ:149:5: reads state but is rendered once on the server" + stops(statement("calls shown.Set for its effect: a template cannot run a call for its effect, since a render has none; compute a value with it, or call it in a handler or an effect"), "statements.templ:150:6") + hint,
			"statements.templ:153:5: reads state but is rendered once on the server" + stops(initializer("a, b := 1, 2 assigns several values in one statement: write one assignment per statement"), "statements.templ:153:5") + hint,
		},
		"classes": { // Lists builds
			"classes.templ:23:5: reads state but is rendered once on the server" + stops("writes class item t of type classes.tone: templ writes it as --templ-css-class-unknown-type; convert it, string(t)", "classes.templ:24:14") + hint,
			"classes.templ:26:5: reads state but is rendered once on the server" + stops(`writes class item templ.Class("x") of type templ.CSSClass: use a class of the stylesheet`, "classes.templ:27:14") + hint,
			"classes.templ:29:5: reads state but is rendered once on the server" + stops("writes class item kv of type templ.KeyValue[string, bool]: write a string, a []string, templ.KV(string, bool) or templ.Classes of those, each in the list", "classes.templ:30:14") + hint,
		},
		"children": { // Children, Rows and Values build
			"page.templ:58:5: reads state but is rendered once on the server" + stops("passes c, a templ.Component from outside the block or the view: make the component value inside it", "page.templ:59:4") + hint,
			"page.templ:66:5: reads state but is rendered once on the server" + stops("calls goIcon, a component written in Go", "page.templ:67:8") + hint,
			"page.templ:74:5: reads state but is rendered once on the server" + stops("calls ic with children", "page.templ:76:4") + hint,
			// Shown builds: card renders the children that read Email;
			// plain never renders Unshown's.
			"page.templ:101:5: reads state but is rendered once on the server" + stops("reads people, whose field person.Email the block does not show; they would be written into the page: range a view type that holds only what the block shows, keep the value in state knowingly with State, or write //templstack:static", "page.templ:102:21") + hint,
		},
		"plainstate": { // the block's class builds, its style stops it
			"state.templ:9:5: reads state but is rendered once on the server" + stops("writes style={ ... }, which is removed: write { Style(\"STATIC\", \"property\", value)... } (reactive or not), a constant style=\"…\", or a class", "state.templ:11:6") + hint,
		},
	} {
		dir, _ := filepath.Abs(filepath.Join("testdata/golden", name))
		_, warnings, err := generator.Package(dir)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, w := range warnings {
			w.File, _ = filepath.Rel(dir, w.File)
			got = append(got, w.Error())
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: warnings:\n%s\nwant:\n%s", name, strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
}

// TestSymlinkedTemplateNotRead puts a symbolic link to a template of
// another package beside a real template: Package and the route reading
// leave the link alone, as the command does when it walks a tree.
func TestSymlinkedTemplateNotRead(t *testing.T) {
	const dir = "testdata/tmpsymlink"
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o777); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	if err := os.WriteFile(filepath.Join(dir, "lonely.templ"), []byte("package lonely\n\ntempl Lonely() {\n\t<p>alone</p>\n}\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../golden/dot/panel.templ", filepath.Join(dir, "panel.templ")); err != nil {
		t.Skip("symbolic links are not available:", err)
	}
	files, _, err := generator.Package(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 || files["lonely_templ.go"] == nil || files[templgen.FormsFile] == nil {
		t.Errorf("generated %d files, want lonely_templ.go and %s alone", len(files), templgen.FormsFile)
	}
	imports, err := templgen.PackageImports(dir)
	if err != nil || slices.Contains(imports, "github.com/yspoof/templstack/rx") {
		t.Errorf("imports %v, %v: the link was read", imports, err)
	}
}

// TestBadTemplateName gives Package and RootPackage a template whose name
// holds a character a route tree refuses: a line break would end the
// comment of the generated init function that holds the name. Both refuse
// it at the template, before generating anything.
func TestBadTemplateName(t *testing.T) {
	const dir = "testdata/tmpbadname"
	const src = "package badname\n\nimport . \"github.com/yspoof/templstack/rx\"\n\ntempl Page() {\n\t{{ n := State(ctx, 1) }}\n\t<p>@Text(n.Get())</p>\n}\n"
	for _, name := range []string{"a\nvar x = 1.templ", "a b.templ", "50%.templ"} {
		if err := os.RemoveAll(dir); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(dir, 0o777); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.RemoveAll(dir) })
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(src), 0o666); err != nil {
			t.Skip("the file system refuses the name:", err)
		}
		abs, _ := filepath.Abs(path)
		want := abs + ":1:1: the name of a template may use letters, digits, '-', '_', '.' and '~': rename it"
		if _, _, err := generator.Package(dir); err == nil || err.Error() != want {
			t.Errorf("Package with %q: %v, want %s", name, err, want)
		}
		if _, _, err := templgen.NewRun().RootPackage(dir); err == nil || err.Error() != want {
			t.Errorf("RootPackage with %q: %v, want %s", name, err, want)
		}
	}
}

// TestTemplatesStayPlainTempl reads every template of the examples, of the
// integration application and of the golden test data with templ's parser and prints it with templ's own
// writer, twice: the second print changes nothing, and the text parses
// again. Templ's formatter itself is internal to templ, so it is not
// reachable as a library at the pinned version; parse and print is what it
// does. No file is rewritten.
func TestTemplatesStayPlainTempl(t *testing.T) {
	count := 0
	for _, root := range []string{"testdata/golden", "../integration", "../../examples"} {
		err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			switch {
			case err != nil:
				return err
			case d.IsDir() && strings.HasPrefix(d.Name(), "tmp"):
				return filepath.SkipDir
			case d.IsDir() || !strings.HasSuffix(path, templgen.TemplateExt):
				return nil
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			first, err := reprint(string(src))
			if err != nil {
				t.Errorf("%s: %v", path, err)
				return nil
			}
			second, err := reprint(first)
			if err != nil || second != first {
				t.Errorf("%s: the formatted text does not format to itself (%v)", path, err)
			}
			count++
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if count < 20 {
		t.Errorf("only %d templates read", count)
	}
}

// reprint parses a template and writes it as templ's formatter does.
func reprint(src string) (string, error) {
	tf, err := parser.ParseString(src)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	if err := tf.Write(&b); err != nil {
		return "", err
	}
	return b.String(), nil
}
