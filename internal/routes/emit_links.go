package routes

import (
	"bytes"
	"fmt"
	"maps"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
)

// linkHelpers are the functions the links file may declare, by name, each
// with the standard packages it uses and the helpers it calls.
var linkHelpers = map[string]struct {
	imports, calls []string
	src            string
}{
	"templstackString": {[]string{"net/url", "strings"}, nil, `
// templstackString escapes a string path value. It panics for a value the
// page refuses: empty, . or .., holding a slash, a backslash or a NUL byte,
// or not valid UTF-8. The message shows the value escaped, as the browser,
// which runs the links too, writes it alike.
func templstackString(link, param, v string) string {
	marks := 1 // a range reads U+FFFD for what is not valid UTF-8 too, Split finds the real ones
	for _, r := range v {
		if r == '\uFFFD' {
			marks++
		}
	}
	if v == "" || v == "." || v == ".." || strings.ContainsAny(v, "/\\\x00") || marks != len(strings.Split(v, "\uFFFD")) {
		panic(link + ": parameter " + param + " is \"" + url.PathEscape(v) +
			"\" (escaped), which names no page: a value may not be empty, . or .., hold /, \\ or a NUL byte, or be text that is not valid UTF-8")
	}
	return url.PathEscape(v)
}
`},
	"templstackInt": {[]string{"strconv"}, nil, `
// templstackInt writes an int path value in its canonical form.
func templstackInt(link, param string, v int) string { return strconv.Itoa(v) }
`},
	"templstackText": {[]string{"encoding", "net/url", "strconv"}, nil, `
// templstackText escapes the text of a path value of a named type. It
// panics when MarshalText fails or gives a text the page refuses: empty,
// . or .., a slash alone, or one that the type's UnmarshalText refuses.
func templstackText[T encoding.TextMarshaler, P templstackPointer[T]](link, param string, v T) string {
	text, err := v.MarshalText()
	if err != nil {
		panic(link + ": parameter " + param + ": " + err.Error())
	}
	s := string(text)
	if s == "" || s == "." || s == ".." || s == "/" {
		panic(link + ": parameter " + param + " is " + strconv.Quote(s) + ", which names no page: a value may not be empty, ., .. or /")
	}
	var back T
	if err := P(&back).UnmarshalText(text); err != nil {
		panic(link + ": parameter " + param + " is " + strconv.Quote(s) + ", which its UnmarshalText refuses: " + err.Error())
	}
	return url.PathEscape(s)
}

// templstackPointer is the pointer of a path value's type, through which
// templstackText reads the value back as the page does.
type templstackPointer[T any] interface {
	*T
	encoding.TextUnmarshaler
}
`},
	"templstackRest": {[]string{"net/url", "strings"}, []string{"templstackString"}, `
// templstackRest writes the values of a rest parameter, each after a slash.
// They are escaped joined, in time linear in them: none holds a slash, so
// each escaped one stands between two values.
func templstackRest(link, param string, v []string) string {
	if len(v) == 0 {
		return ""
	}
	for _, s := range v {
		templstackString(link, param, s) // panics for one the page refuses
	}
	return "/" + strings.ReplaceAll(url.PathEscape(strings.Join(v, "/")), "%2F", "/")
}
`},
	"templstackShadow": {[]string{"strings"}, nil, `
// templstackShadow returns the path p. It panics when a more specific route
// serves p: shadows are pairs of a parameter's name and that route's URL,
// {} standing for one segment and {...} for one or more, or none at the
// root. p is escaped: quoted, it holds no character Go would escape.
func templstackShadow(link, p string, shadows ...string) string {
	segments := func(p string) []string {
		if p = strings.TrimPrefix(p, "/"); p == "" {
			return nil
		}
		return strings.Split(p, "/")
	}
	for i := 0; i < len(shadows); i += 2 {
		ps, qs := segments(p), segments(shadows[i+1])
		match := len(ps) == len(qs)
		for j, q := range qs {
			if q == "{...}" {
				match = j < len(ps) || j == 0
				break
			}
			if j == len(ps) || q != "{}" && q != ps[j] {
				match = false
				break
			}
		}
		if match {
			panic(link + ": parameter " + shadows[i] + " gives the URL \"" + p + "\", which the more specific route " +
				shadows[i+1] + " serves")
		}
	}
	return p
}
`},
	"templstackAssets": {[]string{"strings"}, nil, `
// templstackAssets returns the path p, escaped. It panics when p starts
// with the segment _templstack: the handler gives such a path to the
// framework's browser files. p is escaped: quoted, it holds no character
// Go would escape.
func templstackAssets(link, param, p string) string {
	if p == "/_templstack" || strings.HasPrefix(p, "/_templstack/") {
		panic(link + ": parameter " + param + " gives the URL \"" + p + "\", which the framework's browser files serve: a first segment may not be _templstack")
	}
	return p
}
`},
	"templstackOK": {[]string{"strings"}, nil, `
// templstackOK returns the URL url gives and true, or "" and false when the
// link refuses its values: it recovers the panics of the link's own checks
// (they start with "LINK: parameter "), and no other.
func templstackOK(link string, url func() templstackc.SafeURL) (u templstackc.SafeURL, ok bool) {
	defer func() {
		if r := recover(); r != nil {
			if msg, refused := r.(string); !refused || !strings.HasPrefix(msg, link+": parameter ") {
				panic(r)
			}
			u, ok = "", false
		}
	}()
	return url(), true
}
`},
	"templstackOptionalString": {nil, []string{"templstackString"}, `
// templstackOptionalString writes an optional string path value after a
// slash, or nothing for nil: not generic, as templstackOptional is, so
// that the browser, which runs the links too, translates it.
func templstackOptionalString(link, param string, v *string) string {
	if v == nil {
		return ""
	}
	return "/" + templstackString(link, param, *v)
}
`},
	"templstackOptional": {nil, nil, `
// templstackOptional writes an optional path value after a slash, or
// nothing for nil.
func templstackOptional[T any](link, param string, v *T, write func(string, string, T) string) string {
	if v == nil {
		return ""
	}
	return "/" + write(link, param, *v)
}
`},
}

// linkEmitter writes the links file.
type linkEmitter struct {
	t       *tree
	s       *linkSet
	b       bytes.Buffer
	helpers map[string]bool
	// aliases name the packages of imported parameter types by import path.
	aliases map[string]string
}

// emitLinks returns the source of the links file.
func (t *tree) emitLinks(s *linkSet) []byte {
	e := &linkEmitter{t: t, s: s, helpers: map[string]bool{}, aliases: map[string]string{}}
	var imported []string
	for _, l := range s.links {
		for _, p := range l.params {
			if s.imported(p) {
				imported = append(imported, p.pkg)
			}
		}
	}
	slices.Sort(imported)
	for _, p := range slices.Compact(imported) {
		e.aliases[p] = typeAlias(t.dirs[0].ImportPath, p)
	}
	var funcs bytes.Buffer
	for _, l := range s.links {
		e.link(&funcs, l)
	}

	b := &e.b
	b.WriteString(Header)
	fmt.Fprintf(b, "\npackage %s\n\nimport (\n", s.dir.Package)
	std := map[string]bool{}
	for name := range e.helpers {
		for _, p := range linkHelpers[name].imports {
			std[p] = true
		}
	}
	for _, p := range slices.Sorted(maps.Keys(std)) {
		fmt.Fprintf(b, "\t%q\n", p)
	}
	if len(std) > 0 {
		b.WriteString("\n")
	}
	specs := []importSpec{{"templstackc", t.config.ComponentPath}}
	for p, alias := range e.aliases {
		specs = append(specs, importSpec{alias, p})
	}
	slices.SortFunc(specs, func(a, b importSpec) int { return strings.Compare(a.path, b.path) })
	for _, spec := range specs {
		fmt.Fprintf(b, "\t%s %q\n", spec.alias, spec.path)
	}
	b.WriteString(")\n")
	b.Write(funcs.Bytes())
	b.WriteString(`
// templstackURL returns the path s, or / for an empty one.
func templstackURL(s string) templstackc.SafeURL {
	if s == "" {
		return "/"
	}
	return templstackc.SafeURL(s)
}
`)
	for _, name := range slices.Sorted(maps.Keys(e.helpers)) {
		b.WriteString(linkHelpers[name].src)
	}
	e.assertions()
	return b.Bytes()
}

// assertions writes, for every imported parameter type, an instantiation
// of templstackText, so the compiler reports a type without MarshalText at
// package level, where the checks of the packages that import the links
// see it.
func (e *linkEmitter) assertions() {
	var refs []string
	for _, l := range e.s.links {
		for _, p := range l.params {
			if e.s.imported(p) || p.pkg == e.s.dir.ImportPath {
				refs = append(refs, p.ref(e.aliases))
			}
		}
	}
	if len(refs) == 0 {
		return
	}
	slices.Sort(refs)
	e.b.WriteString("\n// Every named parameter type must implement encoding.TextMarshaler, and\n// its pointer encoding.TextUnmarshaler: for a type that does not, the\n// compiler reports it here.\nvar (\n")
	for _, ref := range slices.Compact(refs) {
		fmt.Fprintf(&e.b, "\t_ = templstackText[%s]\n", ref)
	}
	e.b.WriteString(")\n")
}

// use records that the file calls the helper name.
func (e *linkEmitter) use(name string) {
	e.helpers[name] = true
	for _, c := range linkHelpers[name].calls {
		e.use(c)
	}
}

// link writes the function of l.
func (e *linkEmitter) link(b *bytes.Buffer, l *link) {
	r := l.route
	slashed := e.t.slashed(r)
	var forms []string
	for _, withTail := range r.variants() {
		form := "/" + strings.Join(r.path(withTail), "/")
		if slashed && form != "/" {
			form += "/"
		}
		forms = append(forms, form)
	}
	what := r.page.describe()
	if r.page.kind == handlerKind {
		what = "endpoint " + r.page.name
	}
	fmt.Fprintf(b, "\n// %s returns the URL of %s in %s: %s.\n", l.name, what, path.Join(r.page.dir.Rel, r.page.file), strings.Join(forms, " or "))
	for _, line := range e.panics(l) {
		b.WriteString("// " + line + "\n")
	}

	var typeParams, params []string
	used := map[string]bool{}
	for _, p := range l.params {
		used[p.name] = true
		if p.pkg == e.s.dir.ImportPath {
			used[p.tname] = true // a type of the links package, named bare
		}
	}
	args := func(p param) string { return strconv.Quote(l.name) + ", " + strconv.Quote(p.name) + ", " + p.name }
	var parts []string
	static, next := "", 0
	for _, s := range r.segments {
		if next < len(r.params) && s == "{"+r.params[next].name+"}" {
			p := r.params[next].param
			next++
			write, typ := e.writer(p, &typeParams, used)
			params = append(params, p.name+" "+typ)
			parts = append(parts, strconv.Quote(static+"/"), write+"("+args(p)+")")
			static = ""
			continue
		}
		static += "/" + url.PathEscape(s)
	}
	if static != "" {
		parts = append(parts, strconv.Quote(static))
	}
	if r.tail != nil {
		p := r.tail.param
		if p.rest {
			e.use("templstackRest")
			params = append(params, p.name+" ...string")
			parts = append(parts, "templstackRest("+args(p)+")")
		} else if write, typ := e.writer(p, &typeParams, used); write == "templstackString" {
			e.use("templstackOptionalString")
			params = append(params, p.name+" *string")
			parts = append(parts, "templstackOptionalString("+args(p)+")")
		} else {
			e.use("templstackOptional")
			params = append(params, p.name+" *"+typ)
			parts = append(parts, "templstackOptional("+args(p)+", "+write+")")
		}
	}
	if len(parts) == 0 {
		parts = []string{`"/"`}
	}
	expr := strings.Join(parts, " + ")
	if len(l.shadows) > 0 {
		e.use("templstackShadow")
		args := []string{strconv.Quote(l.name), expr}
		for _, s := range l.shadows {
			args = append(args, strconv.Quote(s.param), strconv.Quote(s.pattern))
		}
		expr = "templstackShadow(" + strings.Join(args, ", ") + ")"
	}
	if first := firstParam(r); first != "" {
		e.use("templstackAssets")
		expr = "templstackAssets(" + strconv.Quote(l.name) + ", " + strconv.Quote(first) + ", " + expr + ")"
	}
	// The final slash of a slash tree's address comes last, after the
	// checks, which read the path by segments.
	if slashed {
		if s, err := strconv.Unquote(expr); err == nil {
			expr = strconv.Quote(s + "/")
		} else {
			expr += ` + "/"`
		}
	}
	tp := ""
	if len(typeParams) > 0 {
		tp = "[" + strings.Join(typeParams, ", ") + "]"
	}
	fmt.Fprintf(b, "func %s%s(%s) templstackc.SafeURL {\n\treturn templstackURL(%s)\n}\n", l.name, tp, strings.Join(params, ", "), expr)
	if len(params) > 0 {
		e.companion(b, l, tp, params)
	}
}

// companion writes the form of the link l with parameters that does not
// panic, NameOK, which calls the link, so the two check alike: for a value a
// user chose, before it is stored.
func (e *linkEmitter) companion(b *bytes.Buffer, l *link, tp string, params []string) {
	e.use("templstackOK")
	var names, args []string
	for _, p := range params {
		name, typ, _ := strings.Cut(p, " ")
		if strings.HasPrefix(typ, "...") {
			name += "..."
		}
		args = append(args, name)
	}
	if tp != "" {
		for _, t := range strings.Split(strings.Trim(tp, "[]"), ", ") {
			name, _, _ := strings.Cut(t, " ")
			names = append(names, name)
		}
	}
	inst := ""
	if len(names) > 0 {
		inst = "[" + strings.Join(names, ", ") + "]"
	}
	fmt.Fprintf(b, "\n// %sOK returns the URL %s gives and true, or \"\" and false where %s panics:\n// check a path value a user chose with it before it is stored.\n", l.name, l.name, l.name)
	fmt.Fprintf(b, "func %sOK%s(%s) (templstackc.SafeURL, bool) {\n\treturn templstackOK(%q, func() templstackc.SafeURL { return %s%s(%s) })\n}\n",
		l.name, tp, strings.Join(params, ", "), l.name, l.name, inst, strings.Join(args, ", "))
}

// writer returns the helper that writes a value of p's type and the type
// as the link takes it, adding type parameters for a type of a route
// package: the type, and its pointer, which the caller never writes.
func (e *linkEmitter) writer(p param, typeParams *[]string, used map[string]bool) (write, typ string) {
	switch {
	case p.rest || p.pkg == "" && p.typ == "string":
		e.use("templstackString")
		return "templstackString", "string"
	case p.pkg == "":
		e.use("templstackInt")
		return "templstackInt", "int"
	}
	e.use("templstackText")
	if e.s.routePkgs[p.pkg] && p.pkg != e.s.dir.ImportPath {
		name := "T"
		for i := 2; used[name]; i++ {
			name = "T" + strconv.Itoa(i)
		}
		used[name] = true
		ptr := "P" + strings.TrimPrefix(name, "T")
		for i := 2; used[ptr]; i++ {
			ptr = "P" + strconv.Itoa(i)
		}
		used[ptr] = true
		*typeParams = append(*typeParams, name+" encoding.TextMarshaler", ptr+" templstackPointer["+name+"]")
		return "templstackText[" + name + ", " + ptr + "]", name
	}
	return "templstackText", p.ref(e.aliases)
}

// panics returns the lines of the doc comment that say when the link
// panics, or none.
func (e *linkEmitter) panics(l *link) []string {
	var strs, texts []string
	for _, p := range l.params {
		switch {
		case p.rest:
			strs = append(strs, "a value of "+p.name)
		case p.pkg == "" && p.typ == "string":
			strs = append(strs, p.name)
		case p.pkg != "":
			texts = append(texts, p.name)
		}
	}
	var lines []string
	if len(strs) > 0 {
		lines = append(lines, "It panics when "+orList(strs)+" is empty, . or .., holds /, \\ or a NUL byte,",
			"or is not valid UTF-8, which the page refuses.")
	}
	if len(texts) > 0 {
		lines = append(lines, "It panics when the MarshalText of "+orList(texts)+" fails or gives an empty",
			"text, . or .., or a text that UnmarshalText refuses, which the page refuses.")
	}
	if len(l.shadows) > 0 {
		var patterns []string
		for _, s := range l.shadows {
			patterns = append(patterns, s.pattern)
		}
		lines = append(lines, "It panics when it gives a URL that a more specific route serves: "+orList(slices.Compact(patterns))+".")
	}
	if first := firstParam(l.route); first != "" {
		lines = append(lines, "It panics when "+first+" makes the first segment _templstack, which the browser files serve.")
	}
	return lines
}

// firstParam returns the name of the parameter that gives the first
// segment of r's URL, or "" when that segment is a name or r has none.
func firstParam(r *route) string {
	switch {
	case len(r.segments) > 0 && isParam(r.segments[0]):
		return r.params[0].name
	case len(r.segments) == 0 && r.tail != nil:
		return r.tail.name
	}
	return ""
}

// orList joins names as "a", "a or b", "a, b or c".
func orList(names []string) string {
	if len(names) == 1 {
		return names[0]
	}
	return strings.Join(names[:len(names)-1], ", ") + " or " + names[len(names)-1]
}
