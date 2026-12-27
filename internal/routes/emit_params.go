package routes

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// The path parameters the generated file reads (emit.go): their types, the
// functions that read their values, and the conversion of a route's.

// readers writes the functions that read path values: those the routes
// need.
func (e *emitter) readers(routes []*route, ints bool) {
	b := &e.b
	if slices.ContainsFunc(routes, func(r *route) bool { return r.tail != nil && r.tail.rest }) {
		path, final := "r.URL.EscapedPath()", ""
		if e.t.slashMode() {
			path, final = `strings.TrimSuffix(r.URL.EscapedPath(), "/")`, " The final slash of\n// the path is its form, not a segment."
		}
		fmt.Fprintf(b, `
// templstackRest returns the segments of r's path after the first n, each
// percent-decoded on its own. It reports false when one of them is empty,
// . or .., malformed or not valid UTF-8, or holds a slash, a backslash or a
// NUL byte.%s
func templstackRest(r *http.Request, n int) ([]string, bool) {
	s := strings.Split(%s, "/")[1+n:]
	for i, segment := range s {
		v, err := url.PathUnescape(segment)
		if err != nil || v == "" || v == "." || v == ".." || strings.ContainsAny(v, "/\\\x00") || strings.ToValidUTF8(v, "") != v {
			return nil, false
		}
		s[i] = v
	}
	return s, true
}
`, final, path)
	}
	if len(e.textTypes) > 0 {
		b.WriteString(`
// templstackText reads a path value of a type whose pointer implements
// encoding.TextUnmarshaler; an error means the path names no page.
func templstackText[T any, P interface {
	*T
	encoding.TextUnmarshaler
}](s string) (T, bool) {
	var v T
	if s == "." || s == ".." {
		return v, false
	}
	err := P(&v).UnmarshalText([]byte(s))
	return v, err == nil
}

// The pointer of every path parameter type must implement
// encoding.TextUnmarshaler: for a type that does not, the compiler reports
// it here.
var (
`)
		for _, typ := range e.textTypes {
			fmt.Fprintf(b, "\t_ encoding.TextUnmarshaler = (*%s)(nil)\n", typ)
		}
		b.WriteString(")\n")
	}
	b.WriteString(`
// templstackString reads a string path value: any but . and .., which would
// stand for a directory, one holding a slash, a backslash or a NUL byte, and
// one that is not valid UTF-8, which no string of the browser holds.
func templstackString(s string) (string, bool) {
	return s, s != "." && s != ".." && !strings.ContainsAny(s, "/\\\x00") && strings.ToValidUTF8(s, "") == s
}
`)
	if ints {
		b.WriteString(`
// templstackInt reads an int path value, in its canonical decimal form only, so
// that each page has one URL: 042, +42 and -0 name no page.
func templstackInt(s string) (int, bool) {
	v, err := strconv.Atoi(s)
	return v, err == nil && strconv.Itoa(v) == s
}
`)
	}
}

// paramTypes returns the named parameter types the file reads, each with
// the first parameter, by position, that is written with it.
func (e *emitter) paramTypes() []ParamType {
	type use struct {
		p     param
		label string
	}
	var uses []use
	for _, d := range e.t.dirs {
		if d.param != nil {
			uses = append(uses, use{*d.param, "parameter " + d.param.name + " of directory " + d.Rel})
		}
		if d.layout != nil {
			for _, p := range d.layout.params {
				uses = append(uses, use{p, "parameter " + p.name + " of " + d.layout.describe()})
			}
		}
	}
	for _, f := range e.t.pages {
		for _, p := range f.params {
			uses = append(uses, use{p, "parameter " + p.name + " of " + f.describe()})
		}
	}
	fset := e.t.config.Fset
	slices.SortStableFunc(uses, func(a, b use) int {
		pa, pb := fset.Position(a.p.pos), fset.Position(b.p.pos)
		return cmp.Or(strings.Compare(pa.Filename, pb.Filename), cmp.Compare(pa.Line, pb.Line), cmp.Compare(pa.Column, pb.Column))
	})
	var out []ParamType
	for _, u := range uses {
		ref := u.p.ref(e.typeAliases)
		if u.p.pkg == "" || !slices.Contains(e.textTypes, ref) || slices.ContainsFunc(out, func(t ParamType) bool { return t.Ref == ref }) {
			continue
		}
		pos := fset.Position(u.p.pos)
		out = append(out, ParamType{Pkg: u.p.pkg, Name: u.p.tname, Ref: ref,
			Param: Error{File: pos.Filename, Line: pos.Line, Column: pos.Column, Msg: u.label + " has type " + u.p.typ}})
	}
	return out
}

// readParams returns every parameter the generated code reads: those of the
// routes, and those the layouts around error pages take.
func (e *emitter) readParams(routes []*route) []param {
	var out []param
	for _, r := range routes {
		for _, p := range r.params {
			out = append(out, p.param)
		}
		if r.tail != nil {
			out = append(out, r.tail.param)
		}
	}
	for _, d := range e.t.dirs {
		if d.errorPage == nil {
			continue
		}
		_, params := e.t.dirURL(d.Rel)
		for _, p := range params {
			if takenBy(e.t.layouts(d), p.name) {
				out = append(out, p.param)
			}
		}
	}
	return out
}

// isInt reports whether p is read as an int.
func isInt(p param) bool { return p.pkg == "" && p.typ == "int" && !p.rest }

// reader returns the function that reads a path value of p's type; a rest
// parameter has none (templstackRest reads its segments).
func (e *emitter) reader(p param) string {
	switch {
	case p.pkg != "":
		return "templstackText[" + p.ref(e.typeAliases) + "]"
	case p.typ == "int":
		return "templstackInt"
	}
	return "templstackString"
}

// convert writes the conversion of the route's parameters that need one,
// and returns the expression of every parameter by name. A value that is
// not an int in canonical form means the path names no page. The
// conversion runs inside the page, after the mux matched the pattern, so a
// method other than GET or HEAD on the page's URL gets 405 from the mux
// whatever the value. withTail selects the URL with the tail; fail is the
// statement that answers a path whose parameter does not convert.
func (e *emitter) convert(r *route, withTail bool, fail string) (vars map[string]string, code string) {
	var b strings.Builder
	vars = map[string]string{}
	params := r.params
	if r.tail != nil {
		params = append(slices.Clip(params), *r.tail)
	}
	check := func() { fmt.Fprintf(&b, "\t\tif !%s {\n\t\t\t%s\n\t\t}\n", okName, fail) }
	for i, p := range params {
		tail := r.tail != nil && i == len(params)-1
		switch {
		case tail && !withTail && p.rest:
			vars[p.name] = "[]string{}"
		case tail && !withTail:
			vars[p.name] = "nil"
		case p.rest:
			vars[p.name] = varName(i)
			fmt.Fprintf(&b, "\t\t%s, %s := templstackRest(%s, %d)\n", varName(i), okName, reqName, len(r.segments))
			check()
		case p.used:
			vars[p.name] = varName(i)
			fmt.Fprintf(&b, "\t\t%s, %s := %s(%s)\n", varName(i), okName, e.reader(p.param), pathValue(p.name))
			check()
		default:
			fmt.Fprintf(&b, "\t\tif _, %s := %s(%s); !%s {\n\t\t\t%s\n\t\t}\n", okName, e.reader(p.param), pathValue(p.name), okName, fail)
		}
		if tail && withTail && p.optional {
			vars[p.name] = "&" + vars[p.name]
		}
	}
	return vars, b.String()
}

func pathValue(name string) string {
	return reqName + ".PathValue(" + strconv.Quote(name) + ")"
}

// varName names the variable holding the parameter at index i.
func varName(i int) string { return "templstackP" + strconv.Itoa(i+1) }
