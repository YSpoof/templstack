package routes

import (
	"cmp"
	"go/token"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// linkSet is what the links file declares: the links package and one link
// per page or endpoint that answers GET.
type linkSet struct {
	dir   *dir
	links []*link
	// routePkgs are the import paths of the root and of every package that
	// holds a marked function: the links file never imports them.
	routePkgs map[string]bool
}

// link is the function that returns the URL of one route.
type link struct {
	name  string
	route *route
	// params are the URL's parameters in URL order, the tail last.
	params []param
	// shadows are the more specific routes that serve some of the URLs the
	// link builds, sorted.
	shadows []shadow
}

// shadow is a route that serves some URLs of a link, as http.ServeMux
// prefers the more specific pattern: the link's parameter whose value
// reaches it and the route's URL in the page list's form, {} for a
// parameter and {...} for a rest parameter, each name escaped.
type shadow struct{ param, pattern string }

// linkImported are the packages the links file may import under their own
// names, which the links package may therefore not declare.
var linkImported = []string{"encoding", "strconv", "strings", "url"}

// checkLinks finds the links package, checks it and names the links. It
// returns nil when the tree asks for no links or after an error.
func (t *tree) checkLinks(routes []*route) *linkSet {
	var ld *dir
	for _, d := range t.dirs {
		switch {
		case d.links == token.NoPos:
		case ld != nil:
			t.errorAt(d.links, "a second links package: directory "+d.Rel+" carries //templstack:links, as directory "+ld.Rel+" does at "+ld.linksWhere+
				": a tree has one links package")
		default:
			ld = d
		}
	}
	if ld == nil {
		return nil
	}
	errs := len(t.errs)
	t.linksPackage(ld)
	s := &linkSet{dir: ld, routePkgs: t.routePackages()}
	byName := map[string]*link{}
	for _, r := range routes {
		if r.page.dir == ld || !answersGet(r) {
			continue
		}
		l := &link{name: t.linkName(r.page), route: r}
		for _, p := range r.params {
			l.params = append(l.params, p.param)
		}
		if r.tail != nil {
			l.params = append(l.params, r.tail.param)
		}
		l.shadows = shadows(r, routes)
		if slices.ContainsFunc(l.shadows, func(s shadow) bool { return s.param == "" }) {
			continue // a more specific route serves every URL: no GET reaches r
		}
		other := byName[l.name]
		switch {
		case !token.IsIdentifier(l.name) || !token.IsExported(l.name):
			t.errorAt(r.page.pos, "the typed link of "+r.page.describe()+" in "+t.dirName(r.page.dir)+" would be named "+l.name+
				", which is no exported Go name: give the directories names that start with a letter with an upper-case form")
		case other != nil:
			t.errorAt(r.page.pos, "the typed link of "+r.page.describe()+" is named "+l.name+", as the link of "+other.route.page.describe()+
				" at "+other.route.page.where+" is: rename one of them")
		default:
			byName[l.name] = l
			s.links = append(s.links, l)
		}
	}
	slices.SortFunc(s.links, func(a, b *link) int { return strings.Compare(a.name, b.name) })
	// A link with parameters has a companion, NameOK, that does not panic.
	companions := map[string]*link{}
	for _, l := range s.links {
		if len(l.params) == 0 {
			continue
		}
		companions[l.name+"OK"] = l
		if other := byName[l.name+"OK"]; other != nil {
			t.errorAt(other.route.page.pos, "the typed link of "+other.route.page.describe()+" is named "+other.name+", as the companion of the link of "+
				l.route.page.describe()+" at "+l.route.page.where+" is: rename one of them")
		}
	}
	t.linksNames(ld, byName, companions)
	t.linkCycles(s)
	if len(t.errs) > errs {
		return nil
	}
	return s
}

// linksPackage reports what the links package may not hold: a marked
// function, which would add a route, or a directory parameter.
func (t *tree) linksPackage(ld *dir) {
	holds := "directory " + ld.Rel + " holds the typed links (//templstack:links at " + ld.linksWhere + "), so it "
	for _, f := range t.pages {
		if f.dir == ld {
			t.errorAt(f.pos, holds+"cannot hold "+f.describe()+": move it to another directory")
		}
	}
	for _, f := range []*fn{ld.layout, ld.errorPage} {
		if f != nil {
			t.errorAt(f.pos, holds+"cannot hold "+f.describe()+": move it to another directory")
		}
	}
	if ld.param != nil {
		t.errorAt(ld.param.pos, holds+"cannot be a parameter")
	}
}

// linksNames reports package-level names of the links package that the
// generated file declares or imports: links and their companions.
func (t *tree) linksNames(ld *dir, links, companions map[string]*link) {
	for _, f := range ld.Files {
		for _, name := range packageNames(f.Syntax) {
			switch l, c := links[name.Name], companions[name.Name]; {
			case strings.HasPrefix(name.Name, "templstack"):
				t.errorAt(name.Pos(), "the links package declares "+name.Name+": names starting with templstack are reserved for generated code")
			case slices.Contains(linkImported, name.Name):
				t.errorAt(name.Pos(), "the links package declares "+name.Name+", which the generated "+LinksFileName+" imports: rename it")
			case l != nil:
				t.errorAt(name.Pos(), "the links package declares "+name.Name+", which the generated "+LinksFileName+" declares as the link of "+
					l.route.page.describe()+" at "+l.route.page.where+": rename it")
			case c != nil:
				t.errorAt(name.Pos(), "the links package declares "+name.Name+", which the generated "+LinksFileName+" declares as the companion of the link of "+
					c.route.page.describe()+" at "+c.route.page.where+": rename it")
			}
		}
	}
}

// answersGet reports whether a link can name the route: a page, or an
// endpoint that lists GET or no method.
func answersGet(r *route) bool {
	return r.page.kind == pageKind || len(r.page.methods) == 0 || slices.Contains(r.page.methods, "GET")
}

// shadows returns the routes among routes that serve a GET of some URL of
// r instead of r: their patterns match GET and are more specific than r's,
// as the route check allows. A shadow without a parameter serves every URL
// of r.
func shadows(r *route, routes []*route) []shadow {
	get := "GET"
	if len(r.methods()) == 0 {
		get = ""
	}
	var out []shadow
	for _, v := range r.variants() {
		mine := r.path(v)
		for _, o := range routes {
			if o == r {
				continue
			}
			for _, ov := range o.variants() {
				for _, p := range o.patterns(ov) {
					theirs := method(p)
					if theirs != "" && theirs != "GET" || combine(compareMethods(theirs, get), comparePaths(o.path(ov), mine)) != moreSpecific {
						continue
					}
					out = append(out, shadow{shadowParam(mine, o.path(ov)), escapedForm(o.path(ov))})
				}
			}
		}
	}
	slices.SortFunc(out, func(a, b shadow) int {
		return cmp.Or(strings.Compare(a.pattern, b.pattern), strings.Compare(a.param, b.param))
	})
	return slices.Compact(out)
}

// shadowParam returns the name of the first parameter of mine whose value
// decides whether the more specific path theirs takes the URL: one that
// theirs has a name for, or the rest parameter. It returns "" when
// theirs takes every URL of mine.
func shadowParam(mine, theirs []string) string {
	for i, s := range mine {
		if isMulti(s) || isParam(s) && i < len(theirs) && !isParam(theirs[i]) {
			return strings.Trim(s, "{}.")
		}
	}
	return ""
}

// escapedForm writes segments in the page list's form, each name escaped
// as a link escapes it.
func escapedForm(segments []string) string {
	var out []string
	for _, s := range segments {
		switch {
		case isMulti(s):
			s = "{...}"
		case isParam(s):
			s = "{}"
		default:
			s = url.PathEscape(s)
		}
		out = append(out, s)
	}
	return "/" + strings.Join(out, "/")
}

// linkName names the link of f: the directory path in CamelCase, a
// parameter directory by its parameter's name and a group by nothing, then
// the function's name with its first letter in upper case.
func (t *tree) linkName(f *fn) string {
	var b strings.Builder
	if f.dir.Rel != "" {
		prefix := ""
		for _, elem := range strings.Split(f.dir.Rel, "/") {
			prefix = path.Join(prefix, elem)
			d := t.byRel[prefix]
			switch {
			case d != nil && d.group:
			case d != nil && d.param != nil:
				b.WriteString(camel(d.param.name))
			default:
				b.WriteString(camel(elem))
			}
		}
	}
	return b.String() + camel(f.name)
}

// camel splits s at characters other than letters and digits and joins
// the parts, each with its first letter in upper case.
func camel(s string) string {
	var b strings.Builder
	for _, part := range strings.FieldsFunc(s, func(c rune) bool { return !unicode.IsLetter(c) && !unicode.IsDigit(c) }) {
		r := []rune(part)
		b.WriteRune(unicode.ToUpper(r[0]))
		b.WriteString(string(r[1:]))
	}
	return b.String()
}

// routePackages returns the import paths of the root and of every package
// that holds a marked function, which the root's handler imports.
func (t *tree) routePackages() map[string]bool {
	out := map[string]bool{t.dirs[0].ImportPath: true}
	for _, d := range t.dirs {
		if d.layout != nil || d.errorPage != nil {
			out[d.ImportPath] = true
		}
	}
	for _, f := range t.pages {
		out[f.dir.ImportPath] = true
	}
	return out
}

// imported reports whether the links file imports the package of the named
// type p: not the links package's own, and not a route package's.
func (s *linkSet) imported(p param) bool {
	return p.pkg != "" && p.pkg != s.dir.ImportPath && !s.routePkgs[p.pkg]
}

// linkCycles reports a parameter type whose package the links file would
// import, but which imports the links package: the two would import each
// other. Each package is reported once, at its first parameter.
func (t *tree) linkCycles(s *linkSet) {
	reported := map[string]bool{}
	for _, l := range s.links {
		for _, p := range l.params {
			if !s.imported(p) || reported[p.pkg] {
				continue
			}
			reported[p.pkg] = true
			if chain := t.importChain(p.pkg, s.dir.ImportPath); chain != nil {
				t.errorAt(p.pos, "parameter "+p.name+" of "+l.route.page.describe()+" has type "+p.typ+", whose package imports the links package ("+
					strings.Join(chain, " imports ")+"), so the generated "+LinksFileName+" cannot import it: move the type to a package that does not import the links")
			}
		}
	}
}

// importChain returns the import paths from from to target through
// imports, both included, or nil when from does not reach target.
func (t *tree) importChain(from, target string) []string {
	seen := map[string]bool{}
	var walk func(p string) []string
	walk = func(p string) []string {
		if p == target {
			return []string{p}
		}
		if seen[p] {
			return nil
		}
		seen[p] = true
		for _, imp := range t.importsOf(p) {
			if chain := walk(imp); chain != nil {
				return append([]string{p}, chain...)
			}
		}
		return nil
	}
	return walk(from)
}

// importsOf returns the sorted imports of the package at importPath: from
// the syntax of its files for a package of the tree, from Config.Imports
// for any other. The root imports the route packages too, through the
// generated handler, which is not among its files.
func (t *tree) importsOf(importPath string) []string {
	var out []string
	if importPath == t.dirs[0].ImportPath {
		for p := range t.routePackages() {
			if p != importPath {
				out = append(out, p)
			}
		}
	}
	inTree := false
	for _, d := range t.dirs {
		if d.ImportPath != importPath {
			continue
		}
		inTree = true
		for _, f := range d.Files {
			for _, spec := range f.Syntax.Imports {
				if p, err := strconv.Unquote(spec.Path.Value); err == nil {
					out = append(out, p)
				}
			}
		}
	}
	if !inTree && t.config.Imports != nil {
		out = slices.Clone(t.config.Imports(importPath))
	}
	slices.Sort(out)
	return slices.Compact(out)
}
