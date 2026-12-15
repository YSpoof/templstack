package routes

import (
	"fmt"
	"strings"
)

// nameOf returns the name the generated file gives what a path names: prefix,
// then an underscore, then the escaped path, so that adding a package changes
// no other name. The escape is reversible and a valid Go identifier part for
// every path the generator accepts: an ASCII letter or digit stays, "/"
// becomes "__", "_" becomes "_u", and any other byte becomes "_x" and two
// upper-case hex digits. Every underscore starts a code, so no two paths share a name:
// posts/help_me is templstackr_posts__help_ume. The empty path is the root
// directory, whose name is the prefix alone.
func nameOf(prefix, path string) string {
	if path == "" {
		return prefix
	}
	var b strings.Builder
	b.WriteString(prefix)
	b.WriteByte('_')
	for _, c := range []byte(path) {
		switch {
		case c == '/':
			b.WriteString("__")
		case c == '_':
			b.WriteString("_u")
		case 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9':
			b.WriteByte(c)
		default:
			fmt.Fprintf(&b, "_x%02X", c)
		}
	}
	return b.String()
}

// typeAlias returns the alias of the package at path, which declares the
// type of a parameter, in a file of the tree whose root package is root:
// templstackt and the path below root for a package below it, templstackx
// and the whole path for one outside. The two prefixes keep the names
// distinct.
func typeAlias(root, path string) string {
	if rel, ok := strings.CutPrefix(path, root+"/"); ok {
		return nameOf("templstackt", rel)
	}
	return nameOf("templstackx", path)
}
