package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// The tests of internal/templgen make and remove trees named tmp* under
// their testdata while these run: no run here generates over one.
func TestTemporaryTreesAreNoFixtures(t *testing.T) {
	dir, err := os.MkdirTemp("../../internal/templgen/testdata", "tmp")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	root := "internal/templgen/testdata/" + filepath.Base(dir)
	if slices.Contains(fixtureAndGeneratorRoots(t), root) {
		t.Errorf("%s is listed as a fixture", root)
	}
}
