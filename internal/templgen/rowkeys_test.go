package templgen

import (
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// registerCall matches the string arguments of RegisterScript and
// RegisterView in a generated file.
var registerCall = regexp.MustCompile(`Register(Script|View)\(("(?:[^"\\]|\\.)*"), ("(?:[^"\\]|\\.)*")`)

// TestRowKeys generates testdata/rowkeys: blocks and views of page range
// over a slice and call, per row, a keyed component of page, one of page
// that forwards to it, and of kit, another package: keyed by
// data-templstack-key, by id, forwarding, with children, with state,
// forwarding to one with state, keyed by a local of its own. rowkeys.golden
// holds the warnings, the verdicts and the JavaScript of page: whether each
// row is written through b.row (blocks) and b.enter (state) with its key.
func TestRowKeys(t *testing.T) {
	const dir = "testdata/rowkeys"
	g := NewRun()
	kitFiles, _ := generateIn(t, g, dir+"/kit")
	for name, content := range kitFiles {
		golden(t, filepath.Join(dir, "kit", name), string(content)) // on disk, for page
	}
	files, warnings := generateIn(t, g, dir+"/page")
	var b strings.Builder
	b.WriteString("== warnings\n" + strings.Join(warnings, "\n") + "\n== verdicts\n")
	verdicts := g.Verdicts()
	for _, key := range slices.Sorted(maps.Keys(verdicts)) {
		b.WriteString(strings.TrimPrefix(key, "github.com/yspoof/templstack/internal/templgen/") + ": stop=" + verdicts[key].Stop + "\n")
	}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		for _, m := range registerCall.FindAllStringSubmatch(string(files[name]), -1) {
			first, _ := strconv.Unquote(m[2])
			js, _ := strconv.Unquote(m[3])
			b.WriteString("== " + name + " " + m[1] + " " + strings.TrimPrefix(first, "github.com/yspoof/templstack/internal/templgen/") + "\n" + js + "\n")
		}
	}
	golden(t, dir+"/rowkeys.golden", b.String())
}
