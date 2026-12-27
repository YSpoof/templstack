package templgen

import (
	"bytes"
	"path/filepath"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/routes"
	"github.com/yspoof/templstack/internal/styles"
)

// The files the command writes, told from hand-written Go of the same
// name.

// included reports whether a Go file on disk takes part in type checks,
// besides the build constraints, which the loader applies: not a route
// handler with the generator's header in a directory that is no longer a
// root, and not a generated file whose template is gone. A file named like
// a generated file without the header is hand-written Go and is included,
// unless it is empty, as a crash leaves one: the command writes over it.
// Generated files of a package being generated are replaced by the new
// ones through the overlay, under the same name.
func included(path string) bool {
	name := filepath.Base(path)
	switch {
	case slices.Contains(ownNames, name) && emptyFile(path):
		return false
	case name == routes.FileName:
		return exists(filepath.Join(filepath.Dir(path), RootFile)) || !hasHeader(path, routes.Header)
	case name == routes.LinksFileName:
		return !hasHeader(path, routes.Header) || isLinksPackage(filepath.Dir(path))
	case name == FormsFile:
		return !hasHeader(path, Header) // the run gives every package its new one
	case IsOutput(name):
		stale, _ := Stale(path)
		return !stale
	}
	return true
}

// ownNames are the Go files that the command writes beside those of the
// templates.
var ownNames = []string{routes.FileName, routes.LinksFileName, FormsFile, styles.GoFile}

// startsWithHeader reports whether content starts with header, the first
// line of a generated file, whose line break a checkout may have turned
// into CR LF.
func startsWithHeader(content []byte, header string) bool {
	return bytes.HasPrefix(content, []byte(strings.TrimSuffix(header, "\n")))
}

// hasHeader reports whether the file at path can be read and starts with
// header (startsWithHeader).
func hasHeader(path, header string) bool {
	content, err := gosrc.ReadRegular(path)
	return err == nil && startsWithHeader(content, header)
}

// emptyFile reports whether the file at path is a regular one without
// content.
func emptyFile(path string) bool {
	content, err := gosrc.ReadRegular(path)
	return err == nil && len(content) == 0
}
