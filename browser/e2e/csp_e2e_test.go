//go:build e2e

package e2e_test

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// selfPolicy is a content security policy without a nonce: scripts, styles
// and calls from the page's own origin and nothing else. The framework's
// runtime is one external module script, its imports come from the same
// origin, and it writes no inline script or style, so this holds.
const selfPolicy = "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; " +
	"img-src 'self' data:; base-uri 'none'; form-action 'self'; frame-ancestors 'none'"

// violationRecorder adds each violation of the policy to the errors that the
// drivers report, so a driver that expects none fails on the first.
const violationRecorder = `document.addEventListener("securitypolicyviolation", (e) => globalThis.e2eErrors.push("violation: " + e.effectiveDirective + " " + e.blockedURI));
`

// underPolicy sends policy with every answer of next, and gives the page the
// recorder with violationRecorder behind it.
func underPolicy(policy string, next http.Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", policy)
		if r.URL.Path == "/e2e/recorder.js" {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(recorder + violationRecorder))
			return
		}
		next.ServeHTTP(w, r)
	})
	return mux
}

// expect reports each key of want that seen does not hold as wanted, and any
// error the page reported, which includes a violation of the policy.
func expect(t *testing.T, seen, want map[string]any) {
	t.Helper()
	for key, value := range want {
		if !reflect.DeepEqual(seen[key], value) {
			t.Errorf("%s: saw %#v, want %#v", key, seen[key], value)
		}
	}
	for _, key := range []string{"errors", "consoleErrors"} {
		if reported, ok := seen[key]; ok && !reflect.DeepEqual(reported, []any{}) {
			t.Errorf("%s: saw %#v, want none", key, reported)
		}
	}
}

// TestRunsUnderPolicyWithoutNonce loads the pages of the other tests under
// selfPolicy: a bound text and a procedure, a shard refreshed and a deferred
// shard, a block the browser renders again (a Style in it applied through
// the style object, a style attribute of its own blocked), a form sent in place with a validation error and with success, a
// navigation in place and back (api driver) in a view transition, and a
// shard in a view transition. A violation or a console error fails each.
func TestRunsUnderPolicyWithoutNonce(t *testing.T) { runsUnder(t, selfPolicy) }

// runsUnder runs the subtests of TestRunsUnderPolicyWithoutNonce under policy.
func runsUnder(t *testing.T, policy string) {
	t.Run("procedures", func(t *testing.T) {
		gen.RegisterScript(procsKey, procsExpressions)
		resetProcsCounters()
		srv := httptest.NewServer(underPolicy(policy, procsServer()))
		defer srv.Close()
		expect(t, reactiveDump(t, srv.URL+"/"), map[string]any{
			"ready": true, "paid": "1", "found": "AB", "queued": "|1|2|3", "inPlace": true, "welcome": "welcome",
		})
	})
	t.Run("shards", func(t *testing.T) {
		gen.RegisterScript(shardsKey, shardsExpressions)
		srv := httptest.NewServer(underPolicy(policy, shardsServer()))
		defer srv.Close()
		expect(t, reactiveDump(t, srv.URL+"/refresh"), map[string]any{"ready": true, "afterAdd": "milk", "markedAfter": "yes"})
		expect(t, reactiveDump(t, srv.URL+"/defer"), map[string]any{"ready": true, "slowLoaded": "loaded", "brokenFallback": "try later"})
	})
	// Chrome reports an inline handler as it is parsed unless script-src-attr
	// allows it; the Trusted Types sink is writing it, which that directive
	// does not cover.
	t.Run("handlers", func(t *testing.T) {
		gen.RegisterScript(shardsKey, shardsExpressions)
		srv := httptest.NewServer(underPolicy(policy+"; script-src-attr 'unsafe-inline'", shardsServer()))
		defer srv.Close()
		expect(t, reactiveDump(t, srv.URL+"/handlers"), map[string]any{
			"ready": true, "handlers": "remove(2, 0) remove(2, 1) remove(2, 2)", "sameRows": true, "typedKept": true,
		})
	})
	t.Run("block", func(t *testing.T) {
		gen.RegisterScript(blockPolicyKey, blockPolicyExpressions)
		srv := httptest.NewServer(underPolicy(policy, blockPolicyServer()))
		defer srv.Close()
		// Two parses of the panel, each with two style attributes.
		expect(t, reactiveDump(t, srv.URL+"/"), map[string]any{
			"ready": true, "opened": true, "counted": true, "closed": true, "reopened": "8more",
			"styled":   map[string]any{"bar": "7px", "plain": "rgb(0, 0, 0)"},
			"restyled": map[string]any{"bar": "8px", "plain": "rgb(0, 0, 0)"}, "parseViolations": 4.0,
		})
	})
	t.Run("shardTransition", func(t *testing.T) {
		gen.RegisterScript(shardsKey, shardsExpressions)
		expect(t, realTimeResult(t, underPolicy(policy, shardsServer()), "/transition?real"), map[string]any{
			"ready": true, "animated": true, "typeShard": true, "updated": true,
		})
	})
	t.Run("form", func(t *testing.T) {
		seen := realTimeResult(t, underPolicy(policy, uploadServer()), "/")
		expect(t, seen, map[string]any{
			"invalid": map[string]any{
				"error": "not this one", "kept": true, "focused": true, "failed": "",
				"received": []any{map[string]any{"name": "photo.jpg", "size": 300000.0, "same": true}},
			},
		})
		if progress, _ := seen["progress"].(map[string]any); progress["last"] != "1" || progress["failed"] != "" {
			t.Errorf("the upload did not end well: %v", seen["progress"])
		}
	})
	t.Run("navigation", func(t *testing.T) {
		seen := realTimeResult(t, underPolicy(policy, transitionServer(transitionNavDriver, false)), "/one")
		step := func(shown string, types ...any) map[string]any {
			return map[string]any{"animated": true, "types": types, "announcedBeforeTheEnd": true, "shown": shown}
		}
		expect(t, seen, map[string]any{"ready": true, "api": true, "forward": step("two", "forward"), "back": step("one", "back"), "inPlace": true})
	})
}

// TestServiceWorkerUnderPolicyWithoutNonce registers the service worker under
// selfPolicy, sent with the worker's script too, with worker-src 'self' added
// and without it (the registration then falls back to script-src 'self').
func TestServiceWorkerUnderPolicyWithoutNonce(t *testing.T) {
	for _, extra := range []string{"", "; worker-src 'self'"} {
		t.Run("extra="+extra, func(t *testing.T) { workerUnder(t, selfPolicy+extra) })
	}
}

// workerUnder registers the built-in service worker under policy, sent with
// the worker's script too, and expects it active with no violation.
func workerUnder(t *testing.T, policy string) {
	app := http.NewServeMux()
	app.Handle(ui.AssetsPath, ui.Assets())
	app.Handle("GET /{$}", ui.Page(func(*http.Request) templ.Component { return workerPage("/e2e/serviceworkerCsp.js") }))
	app.Handle("/e2e/serviceworkerCsp.js", e2eScript(serviceWorkerCspDriver))
	seen := realTimeResult(t, underPolicy(policy, ui.ServiceWorker(app, ui.Worker{})), "/")
	if want := map[string]any{"active": true, "installed": true, "cacheKeys": 1.0, "violations": []any{}, "errors": []any{}}; !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}

// trustedTypesPolicy is selfPolicy with Trusted Types required for every
// script sink, and the runtime's policy, templstack, the one allowed.
const trustedTypesPolicy = selfPolicy + "; require-trusted-types-for 'script'; trusted-types templstack"

// TestRunsUnderTrustedTypes runs the pages of TestRunsUnderPolicyWithoutNonce
// under trustedTypesPolicy: a shard request applied (refreshed and deferred
// shards, rows whose inline handlers change keep a typed field), a block
// rendered again in the browser (its markup parsed through renderedHtml), a form's
// validation error (422) and success in place, a navigation in place and
// back that swaps without a document load (the window keeps a marker),
// procedures and a redirect in place, and the service worker registered,
// with worker-src 'self' added. Any securitypolicyviolation event, a refused
// Trusted Types assignment among them, or console error fails it.
func TestRunsUnderTrustedTypes(t *testing.T) {
	runsUnder(t, trustedTypesPolicy)
	t.Run("serviceWorker", func(t *testing.T) { workerUnder(t, trustedTypesPolicy+"; worker-src 'self'") })
}

// refusedDriver clicks a procedure's button, which needs no Trusted Types,
// and writes what it saw and the errors the page reported.
const refusedDriver = `const seen = { ready: await e2eReady() };
document.querySelector("#pay").click();
for (let i = 0; i < 200 && document.querySelector("#paid").textContent.trim() === "0"; i++) {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, 10);
  await promise;
}
seen.paid = document.querySelector("#paid").textContent.trim();
seen.errors = globalThis.e2eErrors;
const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify(seen);
document.body.append(out);
`

// TestTrustedTypesWithoutTheRuntimesPolicy sends a trusted-types list that
// names another policy only: the runtime's creation of templstack is refused
// (one violation of trusted-types), it says so in one console error naming
// the directive to add, and the page still binds and its handlers run.
func TestTrustedTypesWithoutTheRuntimesPolicy(t *testing.T) {
	gen.RegisterScript(procsKey, procsExpressions)
	resetProcsCounters()
	mux := http.NewServeMux()
	mux.Handle("/", procsServer())
	mux.Handle("/e2e/procs.js", e2eScript(refusedDriver))
	srv := httptest.NewServer(underPolicy(selfPolicy+"; require-trusted-types-for 'script'; trusted-types other", mux))
	defer srv.Close()
	seen := reactiveDump(t, srv.URL+"/")
	if seen["ready"] != true || seen["paid"] != "1" {
		t.Errorf("the page did not bind or its handler did not run: %v", seen)
	}
	errors, _ := seen["errors"].([]any)
	var violations, refused int
	for _, e := range errors {
		text, _ := e.(string)
		switch {
		case strings.HasPrefix(text, "violation: trusted-types "):
			violations++
		case strings.HasPrefix(text, "error: templstack: the Trusted Types policy templstack was refused; add it to the Content-Security-Policy as trusted-types templstack"):
			refused++
		}
	}
	if violations != 1 || refused != 1 || len(errors) != 2 {
		t.Errorf("want one trusted-types violation and one console error, saw %#v", errors)
	}
}

// controlPage holds what selfPolicy must refuse, beside what it admits: an
// inline script and an inline style attribute are blocked, an external
// stylesheet and style set by script are not.
const controlPage = `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Control</title>` +
	`<script src="/e2e/recorder.js"></script><link rel="stylesheet" href="/e2e/control.css"></head><body>` +
	`<p id="linked">linked</p><p id="inline" style="color: rgb(255, 0, 0)">inline</p><p id="byScript">by script</p>` +
	`<script>globalThis.inlineRan = true</script>` +
	`<script type="module" src="/e2e/control.js"></script></body></html>`

const controlDriver = `document.querySelector("#byScript").style.color = "rgb(0, 0, 255)";
for (let i = 0; i < 300 && globalThis.e2eErrors.length < 2; i++) {
  const { promise, resolve } = Promise.withResolvers();
  setTimeout(resolve, 10);
  await promise;
}
const color = (selector) => getComputedStyle(document.querySelector(selector)).color;
const out = document.createElement("pre");
out.id = "e2e";
out.textContent = JSON.stringify({
  inlineScriptRan: globalThis.inlineRan === true,
  linked: color("#linked"), inline: color("#inline"), byScript: color("#byScript"),
  violations: globalThis.e2eErrors,
});
document.body.append(out);
`

// TestPolicyWithoutNonceRefusesInline is the control of the tests above: the
// policy is enforced. An inline script and an inline style attribute are
// reported as violations and do not take effect; the stylesheet from the
// same origin and a style set by script do.
func TestPolicyWithoutNonceRefusesInline(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(controlPage))
	})
	mux.HandleFunc("/e2e/control.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css")
		w.Write([]byte(`#linked { color: rgb(0, 128, 0) }`))
	})
	mux.Handle("/e2e/control.js", e2eScript(controlDriver))
	srv := httptest.NewServer(underPolicy(selfPolicy, mux))
	defer srv.Close()
	seen := reactiveDump(t, srv.URL+"/")
	// Chrome reports the two in an order of its own.
	if violations, ok := seen["violations"].([]any); ok {
		sort.Slice(violations, func(i, j int) bool { return violations[i].(string) < violations[j].(string) })
	}
	want := map[string]any{
		"inlineScriptRan": false,
		"linked":          "rgb(0, 128, 0)",
		"inline":          "rgb(0, 0, 0)",
		"byScript":        "rgb(0, 0, 255)",
		"violations":      []any{"violation: script-src-elem inline", "violation: style-src-attr inline"},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}
