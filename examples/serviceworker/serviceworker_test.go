package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestPage: the page announces the worker and links the manifest.
func TestPage(t *testing.T) {
	response := uitest.New(t, app()).Get("/")
	if response.Status != http.StatusOK || !strings.Contains(response.Body, ` data-templstack-worker=""`) || !strings.Contains(response.Body, `<link rel="manifest" href="/manifest">`) {
		t.Errorf("status %d, page:\n%s", response.Status, response.Body)
	}
}

// TestWorker: the worker is served for the whole site, revalidated on every
// use, and names the build in its first line.
func TestWorker(t *testing.T) {
	response := uitest.New(t, app()).Get("/_templstack/serviceWorker.js")
	for name, want := range map[string]string{
		"Content-Type":           "text/javascript; charset=utf-8",
		"Cache-Control":          "no-cache",
		"Service-Worker-Allowed": "/",
	} {
		if got := response.Header.Get(name); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
	if !strings.HasPrefix(response.Body, "// templstack build ") || !strings.Contains(response.Body, `import { serve } from "./workerCache.js";`) {
		t.Errorf("worker:\n%s", response.Body)
	}
}

// TestBuildModule: the listed files and the framework's modules, with the
// page's build as the version.
func TestBuildModule(t *testing.T) {
	c := uitest.New(t, app())
	page := c.Get("/").Body
	build := c.Get("/_templstack/serviceWorkerBuild.js").Body
	version := page[strings.Index(page, `data-templstack-build="`)+len(`data-templstack-build="`):]
	version = version[:strings.Index(version, `"`)]
	// The runtime's files are listed at the URL the page loads them from.
	src := page[strings.Index(page, `<script type="module" src="`)+len(`<script type="module" src="`):]
	src = src[:strings.Index(src, `"`)]
	if !strings.HasPrefix(src, "/_templstack/runtime-") || strings.Contains(build, `"/_templstack/runtime.js"`) {
		t.Errorf("script src %s, or the plain path listed:\n%s", src, build)
	}
	for _, want := range []string{
		`export const version = "` + version + `";`,
		`export const publicFiles = ["/icon","/manifest"];`,
		`"` + src + `"`,
	} {
		if !strings.Contains(build, want) {
			t.Errorf("the build module lacks %s:\n%s", want, build)
		}
	}
}

// TestPublicFiles: what the worker precaches is plain and public.
func TestPublicFiles(t *testing.T) {
	c := uitest.New(t, app())
	for target, kind := range map[string]string{"/icon": "image/svg+xml", "/manifest": "application/manifest+json"} {
		response := c.Get(target)
		if response.Status != http.StatusOK || response.Header.Get("Content-Type") != kind || response.Header.Get("Cache-Control") != "" {
			t.Errorf("%s: status %d, header %v", target, response.Status, response.Header)
		}
	}
}
