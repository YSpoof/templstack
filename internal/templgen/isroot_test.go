package templgen

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/yspoof/templstack/internal/routes"
)

// A directory whose app.templ is a link, to nothing too, is a root wherever
// the generator asks: for the trees around a package and for the route
// handler on disk, as for the command, which refuses the link.
func TestLinkedRootFileIsARoot(t *testing.T) {
	dir := t.TempDir()
	handler := filepath.Join(dir, "routes_templstack.go")
	if err := os.WriteFile(handler, []byte(routes.Header+"\npackage site\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	if IsRoot(dir) || routeRoot(dir) != "" || included(handler) {
		t.Errorf("without app.templ: root %v, routeRoot %q, handler read %v", IsRoot(dir), routeRoot(dir), included(handler))
	}
	if err := os.Symlink("nowhere", filepath.Join(dir, RootFile)); err != nil {
		t.Fatal(err)
	}
	if !IsRoot(dir) || routeRoot(dir) != dir || !included(handler) {
		t.Errorf("with a dangling link: root %v, routeRoot %q, handler read %v", IsRoot(dir), routeRoot(dir), included(handler))
	}
}
