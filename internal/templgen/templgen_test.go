package templgen_test

import (
	"bytes"
	"flag"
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
			goldens, _ := filepath.Glob(filepath.Join(dir, "*.golden"))
			if len(goldens) != len(files) && !*update {
				t.Errorf("%d golden files for %d generated files", len(goldens), len(files))
			}
			for name, got := range files {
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
			if again, _, err := generator.Package(dir); err != nil || !equal(again, files) {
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

func equal(a, b map[string][]byte) bool {
	if len(a) != len(b) {
		return false
	}
	for name, content := range a {
		if !bytes.Equal(content, b[name]) {
			return false
		}
	}
	return true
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

func TestWarnings(t *testing.T) {
	for name, want := range map[string][]string{
		"implicit": {
			"implicit.templ:22:5: reads state but is rendered once on the server" + hint,
			"implicit.templ:25:6: reads state but is rendered once on the server" + hint,
			"implicit.templ:28:13: reads state but is rendered once on the server; class does not follow state, write it with { Class(static, name, condition)... }",
			"implicit.templ:29:17: reads state but is rendered once on the server; write data-flag?={ ... } for an attribute that follows it",
		},
		"stringer": {
			"status.templ:13:13: reads state but is rendered once on the server; its type stringer.Status has a String or Error method, whose text templ prints but the browser cannot compute",
			"status.templ:13:25: reads state but is rendered once on the server; its type stringer.Status has a String or Error method, whose text templ prints but the browser cannot compute",
		},
		"plaintext": nil,
		"shards": {
			"helpers.templ:17:5: " + shardLocalText,
			"helpers.templ:33:5: reads state but is rendered once on the server" + hint + rule, // Mixed: called from Plain too
			"helpers.templ:42:5: reads state but is rendered once on the server" + hint + rule, // Generic: an instance
			"helpers.templ:48:5: reads state but is rendered once on the server" + hint + rule, // Wrapped: through a wrapper
			"helpers.templ:54:5: reads state but is rendered once on the server" + hint + rule, // Foreign: another package
			"results.templ:24:5: " + shardLocalText,
			"results.templ:27:5: " + shardLocalText,
			"results.templ:30:5: " + shardLocalText,
			"results.templ:33:5: " + shardLocalText,
			"results.templ:42:5: reads state but is rendered once on the server" + hint + rule,
		},
		"indirectstate": {
			"state.templ:10:5: reads state but is rendered once on the server" + hint,
			"state.templ:13:5: reads state but is rendered once on the server" + hint,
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
		"statewarnings": {
			"state.templ:10:5: reads state but is rendered once on the server" + hint,
			"state.templ:13:5: reads state but is rendered once on the server" + hint,
			"state.templ:16:5: reads state but is rendered once on the server" + hint,
			"state.templ:19:21: reads state but is rendered once on the server; write data-big?={ ... } for an attribute that follows it",
			"state.templ:19:47: reads state but is rendered once on the server; class does not follow state, write it with { Class(static, name, condition)... }",
		},
		"crossform": nil,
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
		"plainstate": {
			"state.templ:9:5: reads state but is rendered once on the server" + hint,
			"state.templ:10:14: reads state but is rendered once on the server; class does not follow state, write it with { Class(static, name, condition)... }",
			"state.templ:11:14: reads state but is rendered once on the server; style does not follow state, write it with { Style(static, property, value)... }",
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
	if len(files) != 1 || files["lonely_templ.go"] == nil {
		t.Errorf("generated %d files, want lonely_templ.go alone", len(files))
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
