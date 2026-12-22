package ui

import (
	"os/exec"
	"strings"
	"testing"
)

// A program links no package testing through the framework: none of the
// packages an application imports depends on it (package uitest does, for
// tests alone). inTest (live.go) tells a test binary by go test's flags
// instead.
func TestProductionLinksNoTesting(t *testing.T) {
	const module = "github.com/yspoof/templstack/"
	out, err := exec.Command("go", "list", "-deps", module+"ui", module+"ui/gen", module+"rx", module+"rx/ref", module+"rx/debug", module+"on", module+"format").Output()
	if err != nil {
		t.Fatal(err)
	}
	deps := strings.Fields(string(out))
	if len(deps) < 50 {
		t.Fatalf("go list gave %d packages", len(deps))
	}
	for _, p := range deps {
		if p == "testing" || strings.HasPrefix(p, "testing/") {
			t.Errorf("a production package depends on %s", p)
		}
	}
	if !inTest() {
		t.Error("inTest is false in a test binary")
	}
}
