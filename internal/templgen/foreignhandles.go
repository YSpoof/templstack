package templgen

import (
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Exported handles of other packages in component forms (formhandles.go):
// a component of package page that reads kit.Rename, a procedure, a
// stream, a form, a resource or a shard kit exports, takes it as a hidden
// parameter of its form, as a handle of its own package. Every caller, a
// block or a view of any package, passes it by its variable through an
// import of kit of the generated code's own: an exported variable is
// visible everywhere, set by kit's init before the caller's, and the
// caller's package imports kit already through page. The registry
// (RegisterHandles), which an unexported handle travels by, would be
// filled by page's forms file, whose init may run after that of the
// caller's file in page itself, and a command writes no forms file.

// handleImport returns the name under which the file's generated code
// imports the package path of an exported handle it passes, or of a form's
// input type it registers password inputs for (inputName).
func (r *rewriter) handleImport(path string) string {
	if name, ok := r.handleImports[path]; ok {
		return name
	}
	if r.handleImports == nil {
		r.handleImports = map[string]string{}
	}
	name := "templstackh" + strconv.Itoa(len(r.handleImports))
	r.handleImports[path] = name
	return name
}

// handleImportLines returns the imports of the packages of exported
// handles and input types that the generated code, its edits and the
// registrations of its views and password inputs, names: a view or a block
// that stopped after naming one writes nothing.
func (r *rewriter) handleImportLines() string {
	var b strings.Builder
	for _, e := range r.edits {
		b.WriteString(e.text)
	}
	b.WriteString(r.viewRegistrations())
	b.WriteString(r.passwordsInit)
	written := b.String()
	var lines string
	for _, path := range slices.Sorted(maps.Keys(r.handleImports)) {
		if name := r.handleImports[path]; strings.Contains(written, name+".") {
			lines += "\n\nimport " + name + " " + strconv.Quote(path)
		}
	}
	return lines
}
