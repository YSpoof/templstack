package styles

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Entry is the entry file of an application's stylesheet, relative to the
// root of its route tree.
const Entry = "styles/app.css"

// Tailwind returns the path of the compiler. With TEMPLSTACK_TAILWIND set it
// is the compiler that names (a path, or a name looked up in PATH),
// accepted only when its SHA-256 equals a pinned one or
// TEMPLSTACK_TAILWIND_SHA256. Otherwise it is the pinned release for the
// platform in the user cache, downloaded and verified first when it is not
// there; a line on stderr announces the download. The path has the links
// of the cache directory resolved (ensureFile).
func Tailwind(ctx context.Context, stderr io.Writer) (string, error) {
	if name := os.Getenv("TEMPLSTACK_TAILWIND"); name != "" {
		return installed(name)
	}
	r := TailwindRelease
	asset, err := platformAsset()
	if err != nil {
		return "", err
	}
	cache, err := CacheDir()
	if err != nil {
		return "", fmt.Errorf("tailwindcss: %w; set TEMPLSTACK_TAILWIND to an installed tailwindcss", err)
	}
	dir := filepath.Join(cache, "templstack", "tailwindcss-"+r.Version)
	path, err := ensureFile(ctx, filepath.Join(dir, asset), r.url(asset), r.Sums[asset], maxCompiler, func() {
		fmt.Fprintf(stderr, "templstack: downloading tailwindcss %s (%s) into %s\n", r.Version, asset, dir)
	})
	if err != nil {
		return "", fmt.Errorf("tailwindcss %s: %w", r.Version, err)
	}
	return path, nil
}

// installed returns the path of the compiler name, after checking its sum.
func installed(name string) (string, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return "", fmt.Errorf("TEMPLSTACK_TAILWIND: %w", err)
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	sum, err := hashFile(path)
	if err != nil {
		return "", fmt.Errorf("TEMPLSTACK_TAILWIND: %w", err)
	}
	vouched := strings.ToLower(strings.TrimSpace(os.Getenv("TEMPLSTACK_TAILWIND_SHA256")))
	r := TailwindRelease
	if sum == vouched || slices.Contains(slices.Collect(maps.Values(r.Sums)), sum) {
		return path, nil
	}
	return "", fmt.Errorf("tailwindcss at %s is not tailwindcss %s (sha256 %s); set TEMPLSTACK_TAILWIND_SHA256=%s to use it anyway", path, r.Version, sum, sum)
}

// hashFile returns the SHA-256 of the file at path in hex.
func hashFile(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Limits of a compiler run: its stylesheet, the standard error kept for the
// message, and its time.
var (
	maxCSS       = 64 << 20
	maxStderr    = 64 << 10
	buildTimeout = 5 * time.Minute
)

// Build runs the compiler in root, the root of a route tree, on the entry
// file, minified, and returns the stylesheet it writes to standard output.
// A failure is reported as "styles/app.css: tailwindcss: " and the
// compiler's standard error. When ctx ends the compiler is killed and the
// error is ctx's. A run longer than buildTimeout, or a stylesheet larger
// than maxCSS, fails; standard error is kept up to maxStderr.
func Build(ctx context.Context, compiler, root string) ([]byte, error) {
	run, cancel := context.WithTimeout(ctx, buildTimeout)
	defer cancel()
	cmd := exec.CommandContext(run, compiler, "-i", Entry, "--minify")
	cmd.Dir = root
	stdout := &capped{limit: maxCSS, fail: true}
	stderr := &capped{limit: maxStderr}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	// A process the compiler started could hold the pipes open after it
	// was killed.
	cmd.WaitDelay = time.Second
	err := cmd.Run()
	msg := strings.TrimSpace(stderr.buf.String())
	switch {
	case ctx.Err() != nil:
		return nil, ctx.Err()
	case run.Err() != nil:
		msg = fmt.Sprintf("no result within %v", buildTimeout)
	case stdout.over:
		msg = fmt.Sprintf("a stylesheet larger than %d bytes", maxCSS)
	case err != nil && msg == "":
		msg = err.Error()
	case err == nil:
		return stdout.buf.Bytes(), nil
	}
	return nil, errors.New(Entry + ": tailwindcss: " + msg)
}

// capped is a buffer that keeps at most limit bytes. Past the limit it
// drops what it is given, or, with fail, refuses it, which ends the
// command's copying and so the command. The buffer is a field, not
// embedded: its ReadFrom would let io.Copy pass the limit by.
type capped struct {
	buf   bytes.Buffer
	limit int
	fail  bool
	over  bool
}

func (c *capped) Write(p []byte) (int, error) {
	if c.buf.Len()+len(p) > c.limit {
		c.over = true
		if c.fail {
			return 0, errors.New("output too large")
		}
		c.buf.Write(p[:max(c.limit-c.buf.Len(), 0)])
		return len(p), nil
	}
	return c.buf.Write(p)
}
