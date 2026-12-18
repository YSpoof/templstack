package ui

import (
	"cmp"
	"encoding/json/jsontext"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"sync"

	"github.com/yspoof/templstack/ui/internal/link"
)

// Files of sets in the browser: generated code writes SET.URL(NAME), NAME
// a constant, as $.file(ID) (internal/transpile files.go), and its package
// registers each pair it names from init (gen.RegisterFile). The address
// depends on the content of the whole set, read at run time, so the server
// writes it: each module of generated code it serves, exprs.js, a code
// module or a view, carries the addresses of the files its own code names,
// and of no other file, before the code runs:
//
//	export default ($.files({"0123456789abcdef": "/static/HASH/logo.png"}), VALUE);
//
// A guarded package's code, in its code module, names its files there.

// fileRegistry holds the registered files by identity.
var fileRegistry struct {
	sync.RWMutex
	byID map[string]fileRef
}

// fileRef is a file of a set: the set and the file's name.
type fileRef struct {
	set  *FileSet
	name string
}

func init() { link.RegisterFile = registerFile }

// registerFile records that generated browser code names the file name of
// set, a *FileSet, as $.file(id), written at the template position at. It
// panics, naming at, when the set has no such file or cannot be read (URL
// panics), when the set's variable is still nil, and when id names another
// file already.
func registerFile(id string, set any, name, at string) {
	ref := fileRef{set.(*FileSet), name}
	if ref.set == nil {
		panic(fmt.Sprintf("ui/gen: RegisterFile: %s: the set of %q is nil at package initialization: create it where its variable is declared (var Static = ui.Files(...)) to name its files in the browser, or return the URL from a resource", at, name))
	}
	func() {
		defer func() {
			if p := recover(); p != nil {
				panic(fmt.Sprintf("%s: %v", at, p))
			}
		}()
		ref.set.URL(name)
	}()
	fileRegistry.Lock()
	defer fileRegistry.Unlock()
	if old, ok := fileRegistry.byID[id]; ok && old != ref {
		panic(fmt.Sprintf("ui/gen: RegisterFile: %s: the identity %s of %q names another file already: two packages of one name declare sets under one variable name; rename one", at, id, name))
	}
	if fileRegistry.byID == nil {
		fileRegistry.byID = map[string]fileRef{}
	}
	fileRegistry.byID[id] = ref
}

// fileCall matches $.file(ID) in generated JavaScript, which writes a
// string of the application's escaped, so the match is always a call.
var fileCall = regexp.MustCompile(`\$\.file\("([0-9a-f]{16})"\)`)

// fileIDs returns the identities of the files that code, generated
// JavaScript, names ($.file(ID)), each once, sorted.
func fileIDs(code string) []string {
	ids := map[string]bool{}
	for _, m := range fileCall.FindAllStringSubmatch(code, -1) {
		ids[m[1]] = true
	}
	return slices.Sorted(maps.Keys(ids))
}

// checkFiles panics, naming the view or the table and the file, for
// registered generated code that names a file no package registered, once
// every package's init ran: the code of another program. Assets calls it,
// when a tree's Handler builds its parts, so that no request meets the
// panic of a module's text (withFiles).
func checkFiles() {
	code := map[string]string{}
	views.Lock()
	for key, v := range views.byKey {
		code["the view of page "+key] = v.source
	}
	views.Unlock()
	registry.Lock()
	for key, source := range registry.sources {
		code[cmp.Or(registry.files[key], "table "+key)+" (table "+key+")"] = source
	}
	registry.Unlock()
	fileRegistry.RLock()
	defer fileRegistry.RUnlock()
	for _, name := range slices.Sorted(maps.Keys(code)) {
		for _, id := range fileIDs(code[name]) {
			if _, ok := fileRegistry.byID[id]; !ok {
				panic("ui: " + name + " names the file " + id + ", which no package registered: generate every package in one run (templstack generate ./...)")
			}
		}
	}
}

// withFiles returns value, a JavaScript expression of generated code, as
// ($.files(TABLE), value) when its code names files of sets, TABLE their
// addresses by identity, sorted; else value itself. An identity no package
// registered panics: the code was generated against another program
// (checkFiles panicked at start-up with it, unless it was registered
// after).
func withFiles(value string) string {
	ids := fileIDs(value)
	if len(ids) == 0 {
		return value
	}
	fileRegistry.RLock()
	defer fileRegistry.RUnlock()
	table := []byte("($.files({")
	for i, id := range ids {
		ref, ok := fileRegistry.byID[id]
		if !ok {
			panic("ui: the generated code names the file " + id + ", which no package registered: generate every package in one run (templstack generate ./...)")
		}
		if i > 0 {
			table = append(table, ", "...)
		}
		table = append(table, `"`+id+`": `...)
		// Cannot fail: an address is ASCII.
		table, _ = jsontext.AppendQuote(table, ref.set.URL(ref.name))
	}
	return string(table) + "}), " + value + ")"
}
