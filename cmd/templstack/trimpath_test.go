package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// A templstack built with -trimpath has no runtime.GOROOT: it asks the go
// command for the Go tree's root, and generates as any other build does,
// with no GOROOT in its environment either.
func TestGenerateBuiltWithTrimpath(t *testing.T) {
	if testing.Short() {
		t.Skip("builds the command")
	}
	bin := filepath.Join(t.TempDir(), "templstack")
	build := exec.Command("go", "build", "-trimpath", "-o", bin, "github.com/yspoof/templstack/cmd/templstack")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build -trimpath: %v\n%s", err, out)
	}
	dir := copyTree(t)
	writeFiles(t, dir, map[string]string{"a/page.templ": "package a\n\nimport \"strings\"\n\ntempl Page() {\n\t<p>{ strings.ToUpper(\"a\") }</p>\n}\n"})
	cmd := exec.Command(bin, "generate", "a")
	cmd.Dir = dir
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GOROOT=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("templstack generate, built with -trimpath: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(dir, "a", "page_templ.go")); err != nil {
		t.Errorf("no generated file: %v", err)
	}
}
