package main

import (
	"encoding/json/v2"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// releases is a fixed answer of the releases API.
const releases = `[
 {"tag_name": "v4.4.0", "assets": []},
 {"tag_name": "v4.3.2", "prerelease": true, "assets": []},
 {"tag_name": "v4.3.1", "assets": [
  {"name": "tailwindcss-linux-x64", "browser_download_url": "https://x/a", "digest": "sha256:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"},
  {"name": "tailwindcss-macos-arm64", "digest": "sha256:bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"},
  {"name": "other", "digest": null}
 ]},
 {"tag_name": "v4.3.0", "assets": []},
 {"tag_name": "v4.3.10x", "assets": []}
]`

func TestPickAndRender(t *testing.T) {
	var list []release
	if err := json.Unmarshal([]byte(releases), &list); err != nil {
		t.Fatal(err)
	}
	r, err := pick(list, "v4.3")
	if err != nil || r.Tag != "v4.3.1" {
		t.Fatalf("pick v4.3 = %q, %v; want v4.3.1 (no prerelease, no other minor)", r.Tag, err)
	}
	if r, err := pick(list, "v4.3.0"); err != nil || r.Tag != "v4.3.0" {
		t.Errorf("pick v4.3.0 = %q, %v", r.Tag, err)
	}
	if _, err := pick(list, "v9.1"); err == nil {
		t.Error("pick v9.1 found a release")
	}
	if _, err := sumsOf(r, []string{"tailwindcss-linux-x64", "tailwindcss-windows-x64.exe"}); err == nil || !strings.Contains(err.Error(), "no asset tailwindcss-windows-x64.exe") {
		t.Errorf("missing asset: %v", err)
	}
	if _, err := sumsOf(r, []string{"other"}); err == nil || !strings.Contains(err.Error(), "no sha256 digest") {
		t.Errorf("asset without digest: %v", err)
	}
	tw, err := sumsOf(r, []string{"tailwindcss-macos-arm64", "tailwindcss-linux-x64"})
	if err != nil {
		t.Fatal(err)
	}
	du := pins{Version: "v5.8.3", Sums: map[string]string{"daisyui.mjs": strings.Repeat("c", 64)}}
	src, err := render(tw, du)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), "pins.go", src, 0); err != nil {
		t.Fatalf("rendered pins.go does not parse: %v\n%s", err, src)
	}
	for _, want := range []string{
		`const tailwindVersion = "v4.3.1"`,
		`"tailwindcss-linux-x64":   "` + strings.Repeat("a", 64) + `",`,
		`"tailwindcss-macos-arm64": "` + strings.Repeat("b", 64) + `",`,
		`const daisyuiVersion = "v5.8.3"`,
		`"daisyui.mjs": "` + strings.Repeat("c", 64) + `",`,
	} {
		if !strings.Contains(string(src), want) {
			t.Errorf("pins.go lacks %s:\n%s", want, src)
		}
	}
}

// TestRepin: the pins file reads back; the same version with another sum is
// refused, a new version is not; the output names the publish date and the
// patch taken for a two-part version.
func TestRepin(t *testing.T) {
	tw := pins{Version: "v4.3.1", Sums: map[string]string{"tailwindcss-linux-x64": strings.Repeat("a", 64)}}
	du := pins{Version: "v5.8.3", Sums: map[string]string{"daisyui.mjs": strings.Repeat("c", 64)}}
	src, err := render(tw, du)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "pins.go")
	if err := os.WriteFile(path, src, 0o666); err != nil {
		t.Fatal(err)
	}
	oldTw, oldDu, err := readPins(path)
	if err != nil || !reflect.DeepEqual(oldTw, tw) || !reflect.DeepEqual(oldDu, du) {
		t.Fatalf("readPins: %v %v %v", oldTw, oldDu, err)
	}
	if err := unchanged("tailwindcss", oldTw, tw); err != nil {
		t.Errorf("same sums: %v", err)
	}
	changed := pins{Version: "v4.3.1", Sums: map[string]string{"tailwindcss-linux-x64": strings.Repeat("b", 64)}}
	if err := unchanged("tailwindcss", oldTw, changed); err == nil || !strings.Contains(err.Error(), "changed from "+strings.Repeat("a", 64)) {
		t.Errorf("changed sum, same version: %v", err)
	}
	changed.Version = "v4.3.2"
	if err := unchanged("tailwindcss", oldTw, changed); err != nil {
		t.Errorf("new version: %v", err)
	}
	r := release{Tag: "v4.3.5", Published: "2026-11-30T10:00:00Z"}
	if got, want := describe("tailwindlabs/tailwindcss", "v4.3", r), "tailwindlabs/tailwindcss v4.3.5, published 2026-11-30T10:00:00Z (the newest patch of v4.3)"; got != want {
		t.Errorf("describe = %q, want %q", got, want)
	}
	if got := describe("tailwindlabs/tailwindcss", "v4.3.5", r); strings.Contains(got, "newest") {
		t.Errorf("describe of the named version = %q", got)
	}
}

// The pins file of the package reads back whole.
func TestReadPackagePins(t *testing.T) {
	tw, du, err := readPins("../pins.go")
	if err != nil || len(tw.Sums) != len(tailwindAssets) || len(du.Sums) != len(daisyuiAssets) || tw.Version == "" || du.Version == "" {
		t.Errorf("readPins: %v %v %v", tw, du, err)
	}
}
