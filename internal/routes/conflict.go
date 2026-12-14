package routes

import "strings"

// relation is how the requests two mux patterns match compare, as
// http.ServeMux compares them.
type relation int

const (
	equivalent   relation = iota // the same requests
	moreSpecific                 // a strict subset of the other's
	moreGeneral                  // a strict superset
	overlaps                     // some in common, neither a subset
	disjoint                     // none in common
)

// combine is the relation of two patterns from the relations of two of
// their parts.
func combine(a, b relation) relation {
	switch {
	case a == equivalent:
		return b
	case b == equivalent, a == b:
		return a
	case a == disjoint || b == disjoint:
		return disjoint
	}
	return overlaps
}

func isParam(s string) bool { return strings.HasPrefix(s, "{") }

func isMulti(s string) bool { return strings.HasSuffix(s, "...}") }

// comparePaths compares two patterns of literal segments, parameters
// ({name}, one non-empty segment) and a last rest parameter ({name...}, one
// segment or more, or none at the root). It follows http.ServeMux for the
// paths a route tree gives: no trailing slashes, and the empty pattern is
// /{$}, which /{name...} also matches.
func comparePaths(a, b []string) relation {
	rel := equivalent
	for i := 0; ; i++ {
		switch {
		case i == len(a) && i == len(b):
			return rel
		case len(a) == 0 && isMulti(b[0]):
			// /{p...} matches the root, /, too: /{$} is a part of it.
			return moreSpecific
		case len(b) == 0 && isMulti(a[0]):
			return moreGeneral
		case i == len(a) || i == len(b):
			// One pattern has ended; the other wants more segments.
			return disjoint
		}
		aMulti, bMulti := isMulti(a[i]), isMulti(b[i])
		switch {
		case aMulti && bMulti:
			return rel
		case aMulti:
			return combine(rel, moreGeneral)
		case bMulti:
			return combine(rel, moreSpecific)
		}
		aParam, bParam := isParam(a[i]), isParam(b[i])
		switch {
		case !aParam && !bParam && a[i] != b[i]:
			return disjoint
		case !aParam && bParam:
			rel = combine(rel, moreSpecific)
		case aParam && !bParam:
			rel = combine(rel, moreGeneral)
		}
		if rel == disjoint {
			return rel
		}
	}
}

// compareMethods compares the methods of two patterns, "" for none: a GET
// pattern matches HEAD too.
func compareMethods(a, b string) relation {
	switch {
	case a == b:
		return equivalent
	case a == "":
		return moreGeneral
	case b == "":
		return moreSpecific
	case a == "GET" && b == "HEAD":
		return moreGeneral
	case a == "HEAD" && b == "GET":
		return moreSpecific
	}
	return disjoint
}

// method returns the method of a mux pattern, or "".
func method(pattern string) string {
	m, _, found := strings.Cut(pattern, " ")
	if !found {
		return ""
	}
	return m
}

// conflicts reports, at r's function, a route among earlier that
// http.ServeMux would refuse beside r: some request both match and neither
// is more specific. Such a mux panics when the second pattern is
// registered; here the error names both files. A page and a handler may
// not share a URL either, whatever the methods.
func (t *tree) conflicts(r *route, earlier []*route) bool {
	for _, other := range earlier {
		for _, mine := range r.variants() {
			for _, theirs := range other.variants() {
				if msg := t.conflict(r, mine, other, theirs); msg != "" {
					t.errorAt(r.page.pos, msg)
					return true
				}
			}
		}
	}
	return false
}

// conflict returns the message for a conflict of two routes, each with its
// tail or without, or "".
func (t *tree) conflict(a *route, aTail bool, b *route, bTail bool) string {
	paths := comparePaths(a.path(aTail), b.path(bTail))
	urls := "URL " + muxPath(a.path(aTail)) + " of " + a.page.describe() + " conflicts with URL " +
		muxPath(b.path(bTail)) + " of " + b.page.describe() + " at " + b.page.where
	switch {
	case paths == disjoint:
		return ""
	case paths == equivalent && a.page.kind != b.page.kind:
		return urls + ": a page and a handler cannot share a URL"
	case a.page.kind == pageKind && b.page.kind == pageKind:
		if paths == overlaps || paths == equivalent {
			return urls
		}
		return ""
	}
	for _, pa := range a.registered(aTail) {
		for _, pb := range b.registered(bTail) {
			if muxConflict(pa, pb) {
				return "pattern " + pa + " of " + a.page.describe() + " conflicts with pattern " + pb + " of " + b.page.describe() + " at " + b.page.where +
					": http.ServeMux cannot tell which one serves the requests both match"
			}
		}
	}
	return ""
}

// registered returns the patterns the handler registers for the route, with
// its tail or without: a page's GET pattern, and its POST for the
// submissions of forms (templstackPage); a handler's patterns.
func (r *route) registered(withTail bool) []string {
	patterns := r.patterns(withTail)
	if r.page.kind == handlerKind {
		return patterns
	}
	return append(patterns, "POST "+strings.TrimPrefix(patterns[0], "GET "))
}

// muxConflict reports whether http.ServeMux refuses two patterns of the form
// a route tree registers, "[METHOD ]/path", side by side: some request
// matches both and neither is more specific.
func muxConflict(a, b string) bool {
	methods := compareMethods(method(a), method(b))
	if methods == disjoint {
		return false
	}
	rel := combine(methods, comparePaths(muxSegments(a), muxSegments(b)))
	return rel == equivalent || rel == overlaps
}

// muxSegments returns the segments of a pattern's path; none for /{$}.
func muxSegments(pattern string) []string {
	if _, p, found := strings.Cut(pattern, " "); found {
		pattern = p
	}
	if pattern == "/{$}" {
		return nil
	}
	return strings.Split(strings.TrimPrefix(pattern, "/"), "/")
}
