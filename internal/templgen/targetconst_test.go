package templgen

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// targetHead starts a template whose constant sameLength is as long as
// runtime.GOOS, so that the generated Go of a use of either differs in the
// name alone.
const targetHead = `package p

import (
	. "github.com/yspoof/templstack/rx"
	"runtime"
)

const sameLength12 = "linux"

var _ = runtime.GOOS
`

const targetMessage = "the constant runtime.GOOS depends on the target the binary is built for: "

// A marker's value that reads no state is the server's: no JavaScript is
// kept for it, so it may read a constant of the build target, and generates
// what any other constant does.
func TestTargetConstantRenderedOnce(t *testing.T) {
	src := targetHead + `
templ Page() {
	{{ open := State(ctx, false) }}
	<div { Class("box", "win", runtime.GOOS == "windows", "open", open.Get())... }>
		<p { Style("color: red", "width", "1"+runtime.GOOS)... } { Attr("title", runtime.GOOS)... }>@Text("on " + runtime.GOOS)</p>
	</div>
}
`
	// The names of the directory and the table's key follow the directory.
	generated := func(src string) string {
		dir, files, warnings := generateSource(t, "page.templ", src)
		if len(warnings) > 0 {
			t.Fatal(warnings)
		}
		got := strings.ReplaceAll(string(files["page_templ.go"]), filepath.ToSlash(dir), "DIR")
		got = regexp.MustCompile(`"[0-9a-f]{8}`).ReplaceAllString(got, `"KEY`)
		return strings.ReplaceAll(got, "runtime.GOOS", "sameLength12")
	}
	got, want := generated(src), generated(targetHead+strings.ReplaceAll(strings.TrimPrefix(src, targetHead), "runtime.GOOS", "sameLength12"))
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if once := `Toggle("win", "", sameLength12 == "windows")`; !strings.Contains(got, once) {
		t.Errorf("no %s in\n%s", once, got)
	}
}

// A Derived that reads no state is a constant the server sends.
func TestTargetConstantDerived(t *testing.T) {
	_, _, warnings := generateSource(t, "page.templ", targetHead+`
templ Page() {
	{{ on := Derived(ctx, "on "+runtime.GOOS) }}
	<p>{ on.Get() }</p>
}
`)
	if len(warnings) != 1 || !strings.Contains(warnings[0].Msg, "this derived value reads no state") {
		t.Errorf("warnings %v", warnings)
	}
}

// In a block the browser computes the same value: the block stops.
func TestTargetConstantInBlock(t *testing.T) {
	for _, marker := range []string{
		`<div { Class("box", "win", runtime.GOOS == "windows")... }></div>`,
		`<div { Attr("title", runtime.GOOS)... }></div>`,
		`<div>@Text(runtime.GOOS)</div>`,
	} {
		_, files, warnings := generateSource(t, "page.templ", targetHead+`
templ Page() {
	{{ open := State(ctx, false) }}
	if open.Get() {
		`+marker+`
	}
}
`)
		if len(warnings) != 1 || !strings.Contains(warnings[0].Msg, targetMessage) {
			t.Errorf("%s: warnings %v", marker, warnings)
		}
		if strings.Contains(string(files["page_templ.go"]), "BlockOpen") {
			t.Errorf("%s: the block is built", marker)
		}
	}
}

// A value that follows state is computed in the browser, block or not.
func TestTargetConstantReactive(t *testing.T) {
	for _, element := range []string{
		`<div { Class("box", "win", open.Get() && label.Get() == "" && runtime.GOOS == "windows")... }></div>`,
		`<div>@Text(runtime.GOOS + label.Get())</div><p hidden?={ open.Get() }></p>`,
	} {
		dir, err := os.MkdirTemp("testdata", "tmpblocksource")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.RemoveAll(dir) })
		src := targetHead + "\ntempl Page() {\n\t{{ open := State(ctx, false) }}\n\t{{ label := State(ctx, \"\") }}\n\t" + element + "\n}\n"
		if err := os.WriteFile(filepath.Join(dir, "page.templ"), []byte(src), 0o666); err != nil {
			t.Fatal(err)
		}
		abs, _ := filepath.Abs(dir)
		if _, _, err := sharedNew().Package(abs); err == nil || !strings.Contains(err.Error(), targetMessage) {
			t.Errorf("%s: error %v, want %q", element, err, targetMessage)
		}
	}
}
