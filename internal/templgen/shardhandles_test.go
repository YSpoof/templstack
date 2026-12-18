package templgen

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
)

// TestShardHandles generates the route tree testdata/shardhandles: Home's
// view holds the handles of results, panel and rows (Refresh in a handler,
// Pending and Failed read, results passed to busy; rows, assigned in init,
// by the name of its assignment), spinner's form takes results as a hidden
// parameter, kit.Status's takes kit's unexported feed, which the view names
// through the registry kit's forms file fills, holding the shard's name;
// Blocked's block reads results; Wrapped's shard, made by a function,
// stops its view.
func TestShardHandles(t *testing.T) {
	viewsGolden(t, "testdata/shardhandles", "app_templ.go", "blocked_templ.go", "wrapped_templ.go")
}

// viewsGolden generates the route tree dir after its package kit, if any: kit's
// generated files are kept on disk, the warnings, verdicts, views and the
// lines of files of dir that open blocks and record and register views in
// dir/BASE.golden, and dir's generated Go type-checks.
func viewsGolden(t *testing.T, dir string, files ...string) {
	t.Helper()
	var before []string
	if _, err := os.Stat(dir + "/kit"); err == nil {
		before = []string{"kit"}
	}
	viewsGoldenWith(t, dir, before, nil, files...)
}

// viewsGoldenWith is viewsGolden with the packages of dir generated before
// it, their generated files kept on disk, and after it, both by their
// directories under dir.
func viewsGoldenWith(t *testing.T, dir string, before, after []string, files ...string) {
	t.Helper()
	g := NewRun()
	for _, sub := range before {
		pkg, _ := generateIn(t, g, dir+"/"+sub)
		for _, name := range slices.Sorted(maps.Keys(pkg)) {
			golden(t, dir+"/"+sub+"/"+name, string(pkg[name]))
		}
	}
	root, warnings := generateIn(t, g, dir)
	for _, sub := range after {
		_, more := generateIn(t, g, dir+"/"+sub)
		warnings = append(warnings, more...)
	}
	var b strings.Builder
	b.WriteString("== warnings\n" + strings.Join(warnings, "\n") + "\n")
	b.WriteString("== verdicts\n")
	verdicts := g.Verdicts()
	for _, key := range slices.Sorted(maps.Keys(verdicts)) {
		v := verdicts[key]
		b.WriteString(strings.TrimPrefix(key, "github.com/yspoof/templstack/internal/templgen/") + ": stop=" + v.Stop + " navigation=" + v.Navigation + "\n")
	}
	b.WriteString("== views\n")
	for _, key := range slices.Sorted(maps.Keys(g.views)) {
		b.WriteString("// " + key + "\n" + g.views[key].source + ";\n(" + g.views[key].reads + ");\n")
	}
	for _, name := range files {
		b.WriteString("== " + name + "\n")
		for _, line := range strings.Split(string(root[name]), "\n") {
			if strings.Contains(line, "BlockOpen(") || strings.Contains(line, "PageView(") || strings.Contains(line, "RegisterView(") {
				b.WriteString(strings.TrimSpace(line) + "\n")
			}
		}
	}
	golden(t, dir+"/"+filepath.Base(dir)+".golden", b.String())
	abs, _ := filepath.Abs(dir)
	if _, err := gosrc.NewLoader().Load(abs, gosrc.Overlay{Files: root, Skip: IsOutput}); err != nil {
		t.Errorf("generated files do not type-check:\n%v", err)
	}
}
