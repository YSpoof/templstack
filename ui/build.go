package ui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"os"
	"runtime"
	"slices"
	"sync"

	"github.com/yspoof/templstack/internal/render"
)

// pageHeader is the response header with which every page the framework
// renders names the build that rendered it. The browser runtime shows a
// page it fetched in place only when the header names its own build, so a
// response that another handler wrote, such as an uploaded HTML file that
// copies a page's head, loads as a document instead, and so does a page of
// a newer build after a deploy.
const pageHeader = "X-Templstack-Page"

// buildIdentity returns BUILD, the identity of what the browser runs and of
// the program that answers it: 24 hexadecimal digits of a SHA-256 over the
// runtime's modules, exprs.js and pages.js, each named and taken by its
// ETag, itself the SHA-256 of its content, and program, the digest of the
// executable ("" leaves it out), and the exprs.js, pages.js and code
// modules of each route tree, by root path, the modules only when it has
// some. Nothing that changes when the same binary restarts goes in.
func buildIdentity(modules map[string]*asset, exprs, pages *asset, program string, trees ...treeFile) string {
	h := sha256.New()
	for _, name := range slices.Sorted(maps.Keys(modules)) {
		fmt.Fprintf(h, "%s\x00%s\x00", name, modules[name].etag)
	}
	fmt.Fprintf(h, "exprs.js\x00%s\x00pages.js\x00%s\x00", exprs.etag, pages.etag)
	for _, t := range trees {
		fmt.Fprintf(h, "tree\x00%s\x00exprs.js\x00%s\x00pages.js\x00%s\x00", t.path, t.exprs.etag, t.pages.etag)
		if t.code != "" {
			fmt.Fprintf(h, "code\x00%s\x00", t.code)
		}
	}
	if program != "" {
		fmt.Fprintf(h, "program\x00%s\x00", program)
	}
	return hex.EncodeToString(h.Sum(nil)[:12])
}

// programDigest is the SHA-256 of the running program: a deploy that
// changes only Go code, such as the order in which a component creates its
// signals, is a new build too. It is hashed in the background from the
// start of the process, so no request waits for the read, and from the
// running image (/proc/self/exe on Linux), so a file replaced on disk
// before the first page cannot stand in for it. "" when nothing can be
// read: the build then covers the browser's files only, which is said once.
var programDigest = startProgramDigest(programPaths)

// programPaths returns where the running program can be read: its running
// image where the platform has one, then the path it was started from.
func programPaths() []string {
	var paths []string
	if runtime.GOOS == "linux" {
		paths = append(paths, "/proc/self/exe")
	}
	if path, err := os.Executable(); err == nil {
		paths = append(paths, path)
	}
	return paths
}

// startProgramDigest starts hashing the first readable file of paths() and
// returns the function that waits for the digest. A failure is logged once,
// at warning level, when the digest is first asked for: it is no failure of
// a request, and it goes to the log the application set up by then.
func startProgramDigest(paths func() []string) func() string {
	done := make(chan struct{})
	var digest string
	var err error
	go func() {
		defer close(done)
		digest, err = hashFirst(paths())
	}()
	var warned sync.Once
	return func() string {
		<-done
		if err != nil {
			warned.Do(func() {
				slog.Warn("ui: the executable cannot be hashed; the build covers the browser's files only, so servers of one address must run the same files", "error", err)
			})
		}
		return digest
	}
}

// hashFirst returns the SHA-256 of the first of paths that can be read.
func hashFirst(paths []string) (string, error) {
	errs := []error{errors.New("no path of the program")}
	for _, path := range paths {
		f, err := os.Open(path)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		h := sha256.New()
		_, err = io.Copy(h, f)
		f.Close()
		if err != nil {
			errs = append(errs, err)
			continue
		}
		return hex.EncodeToString(h.Sum(nil)), nil
	}
	return "", errors.Join(errs...)
}

// pageBuild holds the BUILD of the current exprs.js and pages.js, the
// program's and each route tree's.
var pageBuild struct {
	sync.Mutex
	exprs, pages *asset
	trees        []treeFile
	value        string
}

// currentBuild returns BUILD, computed on first use and again only when a
// late RegisterScript or RegisterPages changed exprs.js or pages.js. A late
// registration is no error: tests register tables after pages were served.
// BUILD then follows it, so it always names what the browser would load.
// It is one value for every handler of the program, whichever tree's files
// it serves.
func currentBuild() string {
	exprs, pages, files := exprsAsset(), pagesAsset(), trees.treeFiles()
	pageBuild.Lock()
	defer pageBuild.Unlock()
	if pageBuild.exprs != exprs || pageBuild.pages != pages || !slices.Equal(pageBuild.trees, files) {
		pageBuild.exprs, pageBuild.pages, pageBuild.trees = exprs, pages, files
		digest := programDigest()
		trees.warnUnhashed(digest, len(files), slices.ContainsFunc(files, func(f treeFile) bool { return f.code != "" }))
		pageBuild.value = buildIdentity(embeddedModules(), exprs, pages, digest, files...)
	}
	return pageBuild.value
}

// warnUnhashed logs once, for a program of two or more route trees, or
// whose trees serve code modules (guarded), whose executable cannot be
// hashed (digest ""), that the build value can confirm a guess of another
// tree's files or of a guarded section's code.
func (s *treeSet) warnUnhashed(digest string, trees int, guarded bool) {
	if digest != "" || trees < 2 && !guarded {
		return
	}
	s.digestWarned.Do(func() {
		slog.Warn("ui: the executable cannot be hashed and the program has several route trees or code behind middleware: the build value covers only files, " +
			"so a visitor can confirm a guess of another tree's page list or expressions, or of a guarded section's code; run where the executable can be read")
	})
}

type buildKey struct{}

// withBuild returns ctx carrying the build a page render announces, the
// value Page also sends in the header.
func withBuild(ctx context.Context, build string) context.Context {
	return context.WithValue(ctx, buildKey{}, build)
}

// buildAttribute returns ` data-templstack-build="BUILD"` for the script element
// of a render: the build of the page render ctx belongs to, or the current
// one in a render outside Page (ui.NewContext); "" outside a render, where
// no response carries the header it has to match.
func buildAttribute(ctx context.Context) string {
	if render.From(ctx) == nil {
		return ""
	}
	build, ok := ctx.Value(buildKey{}).(string)
	if !ok {
		build = currentBuild()
	}
	return ` data-templstack-build="` + build + `"`
}
