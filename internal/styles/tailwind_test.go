package styles

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/styles/fake"
)

// compilerFile writes an executable file with content into a new directory
// and returns its path.
func compilerFile(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTailwindInstalled(t *testing.T) {
	pinned := compilerFile(t, "tailwindcss", "pinned build")
	other := compilerFile(t, "tailwindcss", "other build")
	setRelease(t, &TailwindRelease, Release{Version: "v4.0.0", BaseURL: closedURL, Sums: map[string]string{"tailwindcss-linux-x64": sumOf([]byte("pinned build"))}})
	var stderr bytes.Buffer

	t.Setenv("TEMPLSTACK_TAILWIND_SHA256", "")
	t.Setenv("TEMPLSTACK_TAILWIND", pinned)
	if got, err := Tailwind(context.Background(), &stderr); err != nil || got != pinned {
		t.Errorf("pinned copy: %q, %v", got, err)
	}

	// The file replaced after it was accepted, as during templstack dev, is
	// hashed again and refused.
	if err := os.WriteFile(pinned, []byte("replaced build"), 0o755); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(pinned, later, later); err != nil {
		t.Fatal(err)
	}
	if _, err := Tailwind(context.Background(), &stderr); err == nil || !strings.Contains(err.Error(), sumOf([]byte("replaced build"))) {
		t.Errorf("replaced: %v, want a refusal naming the new sum", err)
	}

	t.Setenv("TEMPLSTACK_TAILWIND", other)
	sum := sumOf([]byte("other build"))
	want := "tailwindcss at " + other + " is not tailwindcss v4.0.0 (sha256 " + sum + "); set TEMPLSTACK_TAILWIND_SHA256=" + sum + " to use it anyway"
	if _, err := Tailwind(context.Background(), &stderr); err == nil || err.Error() != want {
		t.Errorf("other build: %v\nwant %s", err, want)
	}

	t.Setenv("TEMPLSTACK_TAILWIND_SHA256", strings.ToUpper(sum))
	if got, err := Tailwind(context.Background(), &stderr); err != nil || got != other {
		t.Errorf("vouched: %q, %v", got, err)
	}

	// A name is looked up in PATH.
	t.Setenv("PATH", filepath.Dir(other))
	t.Setenv("TEMPLSTACK_TAILWIND", "tailwindcss")
	if got, err := Tailwind(context.Background(), &stderr); err != nil || got != other {
		t.Errorf("by name: %q, %v", got, err)
	}

	t.Setenv("TEMPLSTACK_TAILWIND", filepath.Join(t.TempDir(), "missing"))
	if _, err := Tailwind(context.Background(), &stderr); err == nil || !strings.HasPrefix(err.Error(), "TEMPLSTACK_TAILWIND: ") {
		t.Errorf("missing: %v", err)
	}
	if stderr.Len() != 0 {
		t.Errorf("standard error %q, want nothing without a download", stderr.String())
	}
}

func TestTailwindDownload(t *testing.T) {
	asset, err := platformAsset()
	if err != nil {
		t.Skip(err)
	}
	body := []byte("the compiler")
	srv := newServer(t, map[string][]byte{"/v4.0.0/" + asset: body}, nil)
	setRelease(t, &TailwindRelease, Release{Version: "v4.0.0", BaseURL: srv.URL + "/", Sums: map[string]string{asset: sumOf(body)}})
	cache, err := filepath.EvalSymlinks(t.TempDir()) // the path returned is resolved
	if err != nil {
		t.Fatal(err)
	}
	old := CacheDir
	CacheDir = func() (string, error) { return cache, nil }
	t.Cleanup(func() { CacheDir = old })
	t.Setenv("TEMPLSTACK_TAILWIND", "")

	dir := filepath.Join(cache, "templstack", "tailwindcss-v4.0.0")
	for i, announce := range []string{"templstack: downloading tailwindcss v4.0.0 (" + asset + ") into " + dir + "\n", ""} {
		var stderr bytes.Buffer
		got, err := Tailwind(context.Background(), &stderr)
		if err != nil || got != filepath.Join(dir, asset) {
			t.Fatalf("run %d: %q, %v", i, got, err)
		}
		if stderr.String() != announce {
			t.Errorf("run %d: standard error %q, want %q", i, stderr.String(), announce)
		}
	}
	if n := srv.requests.Load(); n != 1 {
		t.Errorf("%d requests, want 1", n)
	}
	if content, _ := os.ReadFile(filepath.Join(dir, asset)); !bytes.Equal(content, body) {
		t.Errorf("cached %q", content)
	}

	// A pin that does not match leaves nothing in the cache.
	setRelease(t, &TailwindRelease, Release{Version: "v4.0.1", BaseURL: srv.URL + "/", Sums: map[string]string{asset: strings.Repeat("0", 64)}})
	srv2 := newServer(t, map[string][]byte{"/v4.0.1/" + asset: body}, nil)
	TailwindRelease.BaseURL = srv2.URL + "/"
	if _, err := Tailwind(context.Background(), &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), sumOf(body)) {
		t.Errorf("wrong pin: %v", err)
	}
	if got := entries(t, filepath.Join(cache, "templstack", "tailwindcss-v4.0.1")); len(got) != 0 {
		t.Errorf("files left: %q", got)
	}
}

// fakeCompiler makes the test binary the compiler for one test and returns
// its path and the file its runs are logged to.
func fakeCompiler(t *testing.T) (compiler, log string) {
	t.Helper()
	log = filepath.Join(t.TempDir(), "log")
	t.Setenv(fake.Env, log)
	return os.Args[0], log
}

func TestBuild(t *testing.T) {
	compiler, log := fakeCompiler(t)
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "styles"), 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, Entry), []byte(`@import "tailwindcss";`), 0o666); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "page.templ"), []byte(`<p class="text-red-500 p-4">`), 0o666); err != nil {
		t.Fatal(err)
	}
	css, err := Build(context.Background(), compiler, root)
	if err != nil {
		t.Fatal(err)
	}
	if want := fake.Header + ".p-4{}.text-red-500{}"; string(css) != want {
		t.Errorf("output %q, want %q", css, want)
	}
	if got, want := readLog(t, log), root+"\t-i styles/app.css --minify\n"; got != want {
		t.Errorf("run %q, want %q", got, want)
	}

	t.Setenv(fake.FailEnv, "\n  Error: boom  \n")
	if _, err := Build(context.Background(), compiler, root); err == nil || err.Error() != "styles/app.css: tailwindcss: Error: boom" {
		t.Errorf("failure: %v", err)
	}
}

func TestBuildCancelled(t *testing.T) {
	compiler, _ := fakeCompiler(t)
	t.Setenv(fake.SleepEnv, "1")
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := Build(ctx, compiler, t.TempDir())
	if err != context.DeadlineExceeded {
		t.Errorf("error %v, want the context's", err)
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Errorf("took %v: the compiler was not killed", d)
	}
}

func readLog(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

// A compiler that writes too much, or runs too long, fails the build.
func TestBuildLimits(t *testing.T) {
	compiler, _ := fakeCompiler(t)
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "styles"), 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, Entry), []byte("@import \"tailwindcss\";\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	oldCSS, oldTimeout := maxCSS, buildTimeout
	t.Cleanup(func() { maxCSS, buildTimeout = oldCSS, oldTimeout })

	maxCSS = 1000
	t.Setenv(fake.BigEnv, "200000")
	if _, err := Build(context.Background(), compiler, root); err == nil || err.Error() != "styles/app.css: tailwindcss: a stylesheet larger than 1000 bytes" {
		t.Errorf("too large: %v", err)
	}
	t.Setenv(fake.BigEnv, "")

	buildTimeout = 300 * time.Millisecond
	t.Setenv(fake.SleepEnv, "1")
	start := time.Now()
	if _, err := Build(context.Background(), compiler, root); err == nil || err.Error() != "styles/app.css: tailwindcss: no result within 300ms" {
		t.Errorf("too long: %v", err)
	}
	if d := time.Since(start); d > 10*time.Second {
		t.Errorf("took %v", d)
	}
}
