package main

import (
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestWorker: the served worker is serviceWorker.js after the line naming
// the build, for the whole site.
func TestWorker(t *testing.T) {
	response := uitest.New(t, app()).Get("/_templstack/serviceWorker.js")
	first, rest, _ := strings.Cut(response.Body, "\n")
	if !strings.HasPrefix(first, "// templstack build ") || rest != worker {
		t.Errorf("worker:\n%s", response.Body)
	}
	if response.Header.Get("Service-Worker-Allowed") != "/" || response.Header.Get("Cache-Control") != "no-cache" {
		t.Errorf("header %v", response.Header)
	}
}

// TestPreloadOff: the built-in worker leaves navigation preload on in the
// registration; this worker never reads the preload answer, so it turns
// preload off, or every navigation would be requested twice.
func TestPreloadOff(t *testing.T) {
	if !strings.Contains(worker, "self.registration.navigationPreload?.disable()") {
		t.Error("serviceWorker.js does not turn navigation preload off")
	}
}

// TestBuildModule: the three names the worker imports; the build files are
// exprs.js and pages.js under their content names.
func TestBuildModule(t *testing.T) {
	build := uitest.New(t, app()).Get("/_templstack/serviceWorkerBuild.js").Body
	for _, want := range []string{"export const version = ", `export const publicFiles = ["/icon"];`} {
		if !strings.Contains(build, want) {
			t.Errorf("the build module lacks %s:\n%s", want, build)
		}
	}
	if !regexp.MustCompile(`export const buildFiles = \["/_templstack/runtime-[0-9a-f]{24}/exprs-[0-9a-f]{24}\.js","/_templstack/runtime-[0-9a-f]{24}/pages-[0-9a-f]{24}\.js"\];`).MatchString(build) {
		t.Errorf("the build module lacks exprs.js and pages.js in buildFiles:\n%s", build)
	}
}

// TestPage: the page announces the worker, so the runtime registers it.
func TestPage(t *testing.T) {
	if page := uitest.New(t, app()).Get("/").Body; !strings.Contains(page, ` data-templstack-worker=""`) {
		t.Errorf("page:\n%s", page)
	}
}
