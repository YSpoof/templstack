package routes

// CodeGuard returns, for the package importPath, the import path of the
// directory of the tree whose middleware chain serves it, its own or, for
// an attached package, that of the directory that attaches it; and that of
// the innermost directory at or above that one whose middleware guards
// browser code, as package ui groups code (not marked publiccode), "" for
// none. ok is false for a package that does not belong to the tree.
func (o *Output) CodeGuard(importPath string) (served, guard string, ok bool) {
	var d *dir
	for _, x := range o.tree.dirs {
		if x.ImportPath == importPath {
			d = x
		}
	}
	for _, a := range o.tree.attaches {
		if d == nil && Under(importPath, a.path) {
			d = a.dir
		}
	}
	if d == nil {
		return "", "", false
	}
	served = d.ImportPath
	for ; d != nil; d = d.parent {
		if d.middleware != nil && d.middleware.word != publicCode {
			return served, d.ImportPath, true
		}
	}
	return served, "", true
}
