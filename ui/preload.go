package ui

import (
	"regexp"
	"slices"
	"strings"
	"sync"
)

// The modules a page loads at start, which Scripts preloads: read from the
// import statements of the embedded modules, so a new module of the runtime
// is preloaded without another change.

var (
	// staticImport is an import or re-export statement, which may span
	// lines: `import { a } from "./x.js";`, `export { a } from "./x.js";`.
	staticImport = regexp.MustCompile(`(?m)^[ \t]*(?:import|export)\b[^"';]*?\bfrom[ \t]*["'](\./[^"']+)["']`)
	// dynamicImport is an import of one literal: `import("./x.js")`.
	dynamicImport = regexp.MustCompile(`\bimport\([ \t]*["'](\./[^"']+)["'][ \t]*\)`)
	// lineComment is a // comment at the start of a line or after white
	// space, so the // of a URL in a string is not one; blockComment is
	// /* ... */ after the start of a line or white space.
	lineComment  = regexp.MustCompile(`(?m)(?:^|[ \t])//.*$`)
	blockComment = regexp.MustCompile(`(?ms)(?:^|[ \t\n])/\*.*?\*/`)
)

// onDemand are the modules runtime.js imports dynamically that the
// start-up graph leaves out: development mode's and the service worker's,
// which a page does not need at start, and exprs.js and pages.js, which a
// page loads under the names Scripts preloads them by (generatedLinks).
var onDemand = []string{"dev.js", "workerRegister.js", "exprs.js", "pages.js"}

// withoutComments returns source with its comments blanked.
func withoutComments(source string) string {
	return lineComment.ReplaceAllString(blockComment.ReplaceAllString(source, " "), "")
}

// imports returns the relative names source imports statically and
// dynamically, in order, outside comments. Each is a copy, so a kept name
// does not keep the source.
func imports(source string) (static, dynamic []string) {
	code := withoutComments(source)
	for _, m := range staticImport.FindAllStringSubmatch(code, -1) {
		static = append(static, strings.Clone(strings.TrimPrefix(m[1], "./")))
	}
	for _, m := range dynamicImport.FindAllStringSubmatch(code, -1) {
		dynamic = append(dynamic, strings.Clone(strings.TrimPrefix(m[1], "./")))
	}
	return static, dynamic
}

// startupModules returns the modules of the start-up graph of files but
// runtime.js, breadth-first: those runtime.js imports statically, directly
// or not, then those it imports dynamically but onDemand (navigate.js)
// with their static imports. A name that is not in files is a leaf.
func startupModules(files map[string]*asset) []string {
	seen := []string{"runtime.js"}
	walk := func(queue []string) {
		for len(queue) > 0 {
			name := queue[0]
			queue = queue[1:]
			if slices.Contains(seen, name) {
				continue
			}
			seen = append(seen, name)
			if file := files[name]; file != nil {
				static, _ := imports(file.text())
				queue = append(queue, static...)
			}
		}
	}
	var static, dynamic []string
	if file := files["runtime.js"]; file != nil {
		static, dynamic = imports(file.text())
	}
	walk(static)
	walk(slices.DeleteFunc(dynamic, func(name string) bool { return slices.Contains(onDemand, name) }))
	return seen[1:]
}

// preloads is the start-up graph of the embedded modules, read once.
var preloads = sync.OnceValue(func() []string { return startupModules(embeddedModules()) })

// modulePreload returns the modulepreload link of the module name of the
// runtime directory, with nonce, the attribute or "". No crossorigin: the
// modules are same-origin, fetched as a module script's imports are, so the
// browser uses the preloaded answers.
func modulePreload(name, nonce string) string {
	return `<link rel="modulepreload" href="` + AssetsPath + runtimeDir() + "/" + name + `"` + nonce + `>`
}

// preloadLinks returns the modulePreload of each start-up module.
func preloadLinks(nonce string) string {
	var b strings.Builder
	for _, name := range preloads() {
		b.WriteString(modulePreload(name, nonce))
	}
	return b.String()
}
