package routes

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// errorPagesOf returns the expression of the error pages of a page in d,
// for Route: a function that lists those at and above d, nearest
// first, or nil when there are none.
func (e *emitter) errorPagesOf(d *dir) string {
	chain := e.chain(d)
	if chain == "" {
		return "nil"
	}
	return fmt.Sprintf("func(%s *http.Request, templstackStatus int) []func() %s {\n\t\treturn templstackErrors(templstackSegments(%s), templstackStatus, %s)\n\t}",
		reqName, e.comp, reqName, chain)
}

// rootErrorPagesLine returns the line of TreeSpec.ErrorPages, the error
// pages of the root directory, which ui.ErrorPage renders for a request
// behind no chain; "" when the root has none.
func (e *emitter) rootErrorPagesLine() string {
	if pages := e.errorPagesOf(e.t.dirs[0]); pages != "nil" {
		return "\tErrorPages: " + pages + ",\n"
	}
	return ""
}

// chain lists the functions of the error pages that serve d, nearest
// first.
func (e *emitter) chain(d *dir) string {
	var names []string
	for _, c := range errorChain(d) {
		names = append(names, e.errFuncs[c])
	}
	return strings.Join(names, ", ")
}

// errorPages writes templstackNotFound, which lists the error pages for a path
// that names no page, and, when the tree has error pages, what renders
// them.
func (e *emitter) errorPages() {
	b := &e.b
	fmt.Fprintf(b, `// templstackNotFound lists the error pages for a path that names no page, for
// RouteNotFound: those that serve the deepest directory whose URL starts the
// path, nearest first. With none, the answer is the plain 404.
func templstackNotFound(%s *http.Request, templstackStatus int) []func() %s {
`, reqName, e.comp)
	if len(e.errFuncs) == 0 {
		b.WriteString("\treturn nil\n}\n")
		return
	}
	b.WriteString("\ttemplstackS := templstackSegments(" + reqName + ")\n")
	// Every directory takes part, those that no error page serves too: such a
	// directory's case keeps its paths from a parameter beside it.
	if cases := e.pathCases(e.chain); len(cases) > 0 {
		b.WriteString("\tswitch {\n")
		for _, c := range cases {
			fmt.Fprintf(b, "\tcase %s:\n\t\treturn templstackErrors(templstackS, templstackStatus%s)\n", c.condition(), prefixed(c.chain))
		}
		b.WriteString("\t}\n")
	}
	fmt.Fprintf(b, "\treturn templstackErrors(templstackS, templstackStatus%s)\n}\n", prefixed(e.chain(e.t.dirs[0])))

	fmt.Fprintf(b, `
// templstackErrors returns the error pages of pages, nearest first, each built
// for the path's segments s and status when it is tried: Route renders
// them in turn until one succeeds, and passes over one that is nil because
// its layouts cannot take a parameter of the path.
func templstackErrors(templstackS []string, templstackStatus int, templstackPages ...func([]string, int) %[1]s) []func() %[1]s {
	out := make([]func() %[1]s, len(templstackPages))
	for i, page := range templstackPages {
		out[i] = func() %[1]s { return page(templstackS, templstackStatus) }
	}
	return out
}
`, e.comp)
	b.WriteString(e.segmentsFunc())

	for _, d := range e.t.dirs {
		if d.errorPage != nil {
			e.errorFunc(d)
		}
	}
}

// segmentsFunc returns the source of templstackSegments. In slash mode the
// final slash of a path is its form, not an empty last segment.
func (e *emitter) segmentsFunc() string {
	trim, doc := "TrimPrefix", ""
	if e.t.slashMode() {
		trim, doc = "Trim", ", the final\n// slash left out: it is the form of the address"
	}
	return fmt.Sprintf(`
// templstackSegments returns the segments of r's path, each percent-decoded%s.
func templstackSegments(r *http.Request) []string {
	p := strings.%s(r.URL.EscapedPath(), "/")
	if p == "" {
		return nil
	}
	s := strings.Split(p, "/")
	for i, segment := range s {
		if v, err := url.PathUnescape(segment); err == nil {
			s[i] = v
		}
	}
	return s
}
`, doc, trim)
}

// notFoundCase is a directory the path of an unknown page may fall in.
type notFoundCase struct {
	d        *dir
	segments []string
	chain    string // what serves the directory's paths
}

// condition writes the test that a path, split into templstackS, falls in
// the case's directory.
func (c notFoundCase) condition() string {
	conds := []string{"len(templstackS) >= " + strconv.Itoa(len(c.segments))}
	for i, s := range c.segments {
		if isParam(s) {
			conds = append(conds, fmt.Sprintf(`templstackS[%d] != ""`, i))
		} else {
			conds = append(conds, fmt.Sprintf("templstackS[%d] == %q", i, s))
		}
	}
	return strings.Join(conds, " && ")
}

// pathCases returns the directories below the root, not groups, that a
// switch on the path of an unknown page tests, each with chain, what serves
// its paths, as key gives it, in the order that makes the first case whose
// test holds the directory that answers the path (caseOrder). A directory is
// left out when what serves it is what serves the directory above and no
// directory tested after it, served by something else, takes a path of its
// own, so the generated code holds no case that changes nothing. Whatever
// the key, the cases left pick what serves the same directory: the switch of
// the error pages and that of the middleware never disagree on a path.
func (e *emitter) pathCases(key func(*dir) string) []notFoundCase {
	var all []notFoundCase
	for _, d := range e.t.dirs[1:] {
		if !d.group {
			segments, _ := e.t.dirURL(d.Rel)
			all = append(all, notFoundCase{d, segments, key(d)})
		}
	}
	slices.SortStableFunc(all, caseOrder)
	needed := map[*dir]bool{}
	for _, c := range all {
		needed[c.d] = c.chain != key(fallback(c.d))
	}
	for changed := true; changed; {
		changed = false
		for i, c := range all {
			if needed[c.d] {
				continue
			}
			// Without its case, a path of c falls to the first case after
			// it whose test holds: a directory above it, which serves it
			// alike, or one beside it.
			for _, o := range all[i+1:] {
				if needed[o.d] && o.chain != c.chain && !isAncestor(o.d, c.d) && shareAPath(o.segments, c.segments) {
					needed[c.d], changed = true, true
					break
				}
			}
		}
	}
	return slices.DeleteFunc(all, func(c notFoundCase) bool { return !needed[c.d] })
}

// caseOrder orders the directories whose URLs may start one path as the mux
// prefers their patterns: at the first segment that is a literal in one and
// a parameter in the other, the literal first; else the deeper first. So an
// unknown path below a directory with a literal name is that directory's,
// whatever parameter directories beside it reach as deep or deeper.
func caseOrder(a, b notFoundCase) int {
	for i := 0; i < len(a.segments) && i < len(b.segments); i++ {
		switch aParam, bParam := isParam(a.segments[i]), isParam(b.segments[i]); {
		case bParam && !aParam:
			return -1
		case aParam && !bParam:
			return 1
		}
	}
	if len(a.segments) != len(b.segments) {
		return len(b.segments) - len(a.segments)
	}
	return strings.Compare(strings.Join(a.segments, "/"), strings.Join(b.segments, "/"))
}

// fallback returns the directory whose case serves the paths of d when d
// has none: the nearest directory above it that is not a group, whose URL
// the paths start with.
func fallback(d *dir) *dir {
	d = d.parent
	for d.group {
		d = d.parent
	}
	return d
}

// isAncestor reports whether a is d or a directory above it.
func isAncestor(a, d *dir) bool {
	for ; d != nil; d = d.parent {
		if d == a {
			return true
		}
	}
	return false
}

// shareAPath reports whether some path starts with the URLs of both
// directories, given as segments: where both have a segment, they are the
// same literal, or one is a parameter.
func shareAPath(a, b []string) bool {
	for i := 0; i < len(a) && i < len(b); i++ {
		if !isParam(a[i]) && !isParam(b[i]) && a[i] != b[i] {
			return false
		}
	}
	return true
}

// errorFunc writes the function that renders d's error page inside its
// layouts, reading the parameters the layouts take from the path's
// segments; it returns nil when one of them is not valid there.
func (e *emitter) errorFunc(d *dir) {
	b := &e.b
	layouts := e.t.layouts(d)
	fmt.Fprintf(b, "\n// %s renders the error page of %s inside its layouts.\nfunc %s(templstackS []string, templstackStatus int) %s {\n",
		e.errFuncs[d], e.t.dirName(d), e.errFuncs[d], e.comp)
	segments, params := e.t.dirURL(d.Rel)
	vars := map[string]string{}
	guarded := false
	for _, p := range params {
		if !takenBy(layouts, p.name) {
			continue
		}
		if !guarded {
			fmt.Fprintf(b, "\tif len(templstackS) < %d {\n\t\treturn nil\n\t}\n", len(segments))
			guarded = true
		}
		i := slices.Index(segments, "{"+p.name+"}")
		vars[p.name] = varName(i)
		fmt.Fprintf(b, "\t%s, %s := %s(templstackS[%d])\n\tif !%s {\n\t\treturn nil\n\t}\n", varName(i), okName, e.reader(p.param), i, okName)
	}
	fmt.Fprintf(b, "\treturn %s\n}\n", e.wrap(layouts, vars, e.ref(d.errorPage)+"(templstackStatus)"))
}

// takenBy reports whether one of fns takes the parameter name.
func takenBy(fns []*fn, name string) bool {
	return slices.ContainsFunc(fns, func(f *fn) bool { return takes(f, name) })
}

// prefixed writes list after a comma, or nothing for an empty list.
func prefixed(list string) string {
	if list == "" {
		return ""
	}
	return ", " + list
}
