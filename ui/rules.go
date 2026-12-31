package ui

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/render"
)

// Rule is a redirect or headers for the paths Path matches (Rules). A rule
// has Redirect with Status, or Header, never both.
type Rule struct {
	// Path is a path pattern of http.ServeMux without method or host:
	// "/blog/{rest...}", "/docs/", "/{$}".
	Path string
	// Redirect is the destination of a redirect rule: a path, or an
	// absolute URL of an origin AllowRedirect admitted. In its path, {name}
	// and, at the end only, {name...} stand for the wildcards of Path.
	Redirect string
	// Status is the status of a redirect rule: 301, 302, 303, 307 or 308.
	Status int
	// Header holds the headers a header rule adds to the answers of the
	// paths it matches.
	Header http.Header
}

// Rules returns h behind redirects and headers by path, normally around
// the generated Handler():
//
//	http.ListenAndServe(*addr, ui.Rules(Handler(),
//		ui.Rule{Path: "/blog/{rest...}", Redirect: "/posts/{rest...}", Status: http.StatusPermanentRedirect},
//		ui.Rule{Path: "/docs/", Header: http.Header{"X-Robots-Tag": {"noindex"}}},
//	))
//
// A path that is not in its canonical spelling (docs/routing.md,
// "Requests"), unclean ones included, is redirected to it with 307, query
// kept, as the generated Handler does, before any rule or h sees it. The
// request target * and a path under AssetsPath go to h untouched. A path
// holding an encoded slash, backslash or NUL, or a . or .. segment, gets
// header rules, matched on its segments, but no redirect rule. Otherwise every matching header rule sets its
// headers, in the order given, a later value replacing an earlier one; then
// the most specific matching redirect rule answers, as a page that
// redirects does; without one, h serves the request. A redirect rule wins
// over a page of h with the same path.
//
// A wildcard of a destination becomes its value escaped segment by
// segment. The request's query is kept when the destination has none.
//
// Rules panics, naming the rule, on a rule it cannot apply: a pattern the
// mux refuses, a method, a host or AssetsPath in it, two redirect patterns
// the mux finds conflicting, a destination the redirect rule refuses (an
// absolute one needs AllowRedirect of its origin before Rules is called, a
// path of the site in its canonical spelling only), a
// wildcard Path does not have, and a header the framework or the handler
// sets (Cache-Control, Content-Type, Location, Set-Cookie, an X-Templstack-
// name and others; docs/rules.md).
func Rules(h http.Handler, rules ...Rule) http.Handler {
	pr := &pathRules{next: h, redirects: http.NewServeMux()}
	for i, rule := range rules {
		if err := pr.add(i, rule); err != nil {
			panic(fmt.Sprintf("ui.Rules: %s: %v", ruleName(i, rule.Path), err))
		}
	}
	if loop := pr.loop(); loop != "" {
		panic("ui.Rules: redirect loop: " + loop)
	}
	return pr
}

func ruleName(i int, path string) string {
	return fmt.Sprintf("rule %d (Path %q)", i+1, path)
}

// pathRules is the handler Rules returns.
type pathRules struct {
	next      http.Handler
	headers   []*headerRule
	redirects *http.ServeMux // the redirect rules, each its own handler
	ordered   []*redirectRule
}

// headerRule is a header rule, alone in its mux: every header rule that
// matches applies, not only the most specific one.
type headerRule struct {
	mux    *http.ServeMux
	header http.Header // in canonical form
}

// ServeHTTP is never called: a header rule's mux only finds it.
func (*headerRule) ServeHTTP(http.ResponseWriter, *http.Request) {}

// redirectRule is a redirect rule: its destination, split at the
// wildcards, and its status.
type redirectRule struct {
	parts  []destinationPart
	tail   string // the query and fragment of the destination, as written
	status int
	index  int    // the rule's place in the arguments of Rules
	path   string // the rule's Path
	sample string // the destination built with sample values
}

// destinationPart is literal text of a destination's path, or a wildcard.
type destinationPart struct {
	text string // the text, or the wildcard's name
	name bool   // text names a wildcard
	rest bool   // a wildcard written {name...}
}

var redirectStatuses = []int{301, 302, 303, 307, 308}

// refusedHeaders are the names, in canonical form, a header rule may not
// set besides X-Templstack- ones and the cache directives targeted at CDNs
// (cdnCacheControl): caching, what describes one answer, state, and hop by
// hop headers.
var refusedHeaders = []string{
	"Cache-Control",
	"Content-Type", "Content-Length", "Content-Encoding", "Content-Range", "Content-Location",
	"Location", "Vary", "Etag", "Last-Modified", "Accept-Ranges", "Allow",
	"Set-Cookie",
	"Connection", "Keep-Alive", "Proxy-Connection", "Te", "Trailer", "Transfer-Encoding", "Upgrade",
}

func (pr *pathRules) add(i int, rule Rule) error {
	if err := checkPattern(rule.Path); err != nil {
		return err
	}
	switch {
	case (rule.Redirect == "") == (len(rule.Header) == 0):
		return errors.New("a rule has either Redirect, with Status, or Header")
	case len(rule.Header) > 0:
		if rule.Status != 0 {
			return errors.New("Status goes with Redirect only")
		}
		header, err := ruleHeader(rule.Header)
		if err != nil {
			return err
		}
		hr := &headerRule{mux: http.NewServeMux(), header: header}
		hr.mux.Handle(rule.Path, hr)
		pr.headers = append(pr.headers, hr)
		return nil
	}
	if !slices.Contains(redirectStatuses, rule.Status) {
		return fmt.Errorf("Status %d: a redirect rule needs 301, 302, 303, 307 or 308", rule.Status)
	}
	rr, err := newRedirectRule(rule)
	if err != nil {
		return err
	}
	rr.index, rr.path = i, rule.Path
	pr.ordered = append(pr.ordered, rr)
	return handle(pr.redirects, rule.Path, rr)
}

// loop follows each redirect rule's sample destination through the rules,
// as a browser would follow the redirects, and returns the rules of the
// first loop it meets ("" for none): a rule met twice, or one that matches
// its own destination. It stops at a destination no rule matches, an
// absolute one and, as a guard, after a hop per rule and one more.
func (pr *pathRules) loop() string {
	for _, start := range pr.ordered {
		met := []*redirectRule{start}
		to := start.sample
		for range len(pr.ordered) + 1 {
			r, err := http.NewRequest(http.MethodGet, to, nil)
			if !LocalPath(to) || err != nil {
				break
			}
			// The rules see the destination in its canonical spelling.
			canonical := canonicalPath(r.URL.EscapedPath())
			r.URL.Path, _ = url.PathUnescape(canonical) // valid: the escaped path was
			r.URL.RawPath = canonical
			if !ruled(r) || !redirectable(r) {
				break
			}
			next, _ := ruleFor(pr.redirects, r).(*redirectRule)
			if next == nil {
				break
			}
			if slices.Contains(met, next) {
				var b strings.Builder
				for _, rr := range met {
					b.WriteString(ruleName(rr.index, rr.path) + " -> ")
				}
				return fmt.Sprintf("%srule %d", b.String(), next.index+1)
			}
			met = append(met, next)
			answer := &probe{header: http.Header{}}
			pr.redirects.ServeHTTP(answer, r) // sets the wildcard values
			to = answer.header.Get("Location")
		}
	}
	return ""
}

// probe is the ResponseWriter of loop: it keeps the headers of an answer
// and drops the rest.
type probe struct{ header http.Header }

func (p *probe) Header() http.Header         { return p.header }
func (p *probe) Write(b []byte) (int, error) { return len(b), nil }
func (p *probe) WriteHeader(int)             {}

// checkPattern reports what is wrong with pattern as a rule's Path.
func checkPattern(pattern string) error {
	if !strings.HasPrefix(pattern, "/") {
		return errors.New("Path is a path pattern starting with /, without method or host")
	}
	if err := handle(http.NewServeMux(), pattern, http.NotFoundHandler()); err != nil {
		return err
	}
	// The mux decodes a pattern's segments, so /%5Ftemplstack/ is under the
	// prefix too.
	if decoded, err := url.PathUnescape(pattern); err != nil || underAssets(decoded) {
		return fmt.Errorf("Path is under %s, which belongs to the framework", AssetsPath)
	}
	return nil
}

// handle registers h for pattern in mux, the mux's panic returned as an
// error: a pattern it cannot parse, or one that conflicts with another.
func handle(mux *http.ServeMux, pattern string, h http.Handler) (err error) {
	defer func() {
		if v := recover(); v != nil {
			err = fmt.Errorf("%v", v)
		}
	}()
	mux.Handle(pattern, h)
	return nil
}

// ruleHeader returns h in canonical form, or what a header rule may not
// set in it.
func ruleHeader(h http.Header) (http.Header, error) {
	header := http.Header{}
	for name, values := range h {
		canonical := http.CanonicalHeaderKey(name)
		switch {
		case !httpToken(name):
			return nil, fmt.Errorf("header %q is not a header name", name)
		case slices.Contains(refusedHeaders, canonical) || strings.HasPrefix(canonical, "X-Templstack-") || cdnCacheControl(canonical):
			return nil, fmt.Errorf("header %s is set by the framework or the handler, never by a rule", canonical)
		case len(values) == 0:
			return nil, fmt.Errorf("header %s has no value", canonical)
		}
		for _, v := range values {
			if strings.ContainsAny(v, "\r\n\x00") {
				return nil, fmt.Errorf("a value of header %s holds CR, LF or NUL", canonical)
			}
			header.Add(canonical, v)
		}
	}
	return header, nil
}

// cdnCacheControl reports whether the canonical name is a cache field of
// CDNs: Surrogate-Control, Edge-Control, or a targeted one of RFC 9213, such
// as CDN-Cache-Control or Cloudflare-CDN-Cache-Control, by the RFC's naming
// convention: the suffix -Cache-Control. A CDN obeys one in place of Cache-Control, so a rule's
// public there would share one render, with its token, as Cache-Control
// would.
func cdnCacheControl(canonical string) bool {
	return canonical == "Surrogate-Control" || canonical == "Edge-Control" || strings.HasSuffix(canonical, "-Cache-Control")
}

// newRedirectRule splits the rule's destination at its wildcards and
// checks it, built with a sample value for each wildcard, against the
// destination rule.
func newRedirectRule(rule Rule) (*redirectRule, error) {
	rests := wildcards(rule.Path)
	dest, tail := rule.Redirect, ""
	if i := strings.IndexAny(dest, "?#"); i >= 0 {
		dest, tail = dest[:i], dest[i:]
	}
	// The path of an absolute URL starts after its origin.
	start := 0
	if i := strings.Index(dest, "://"); i >= 0 {
		start = len(dest)
		if j := strings.IndexByte(dest[i+3:], '/'); j >= 0 {
			start = i + 3 + j
		}
	}
	if strings.ContainsAny(dest[:start]+tail, "{}") {
		return nil, errors.New("Redirect has a wildcard outside its path")
	}
	rr := &redirectRule{tail: tail, status: rule.Status}
	for rest := dest; rest != ""; {
		open := strings.IndexByte(rest, '{')
		if open < 0 {
			open = len(rest)
		}
		if strings.Contains(rest[:open], "}") {
			return nil, errors.New("Redirect has a } without its {")
		}
		if open > 0 {
			rr.parts = append(rr.parts, destinationPart{text: rest[:open]})
		}
		rest = rest[open:]
		if rest == "" {
			break
		}
		end := strings.IndexByte(rest, '}')
		if end < 0 {
			return nil, errors.New("Redirect has a { without its }")
		}
		name, isRest := strings.CutSuffix(rest[1:end], "...")
		patternRest, ok := rests[name]
		switch {
		case !ok:
			return nil, fmt.Errorf("Redirect names the wildcard %s, which Path does not have", name)
		case isRest != patternRest:
			return nil, fmt.Errorf("Redirect writes the wildcard %s otherwise than Path", name)
		case isRest && end != len(rest)-1:
			return nil, fmt.Errorf("Redirect has text after the rest wildcard %s", name)
		}
		rr.parts = append(rr.parts, destinationPart{text: name, name: true, rest: isRest})
		rest = rest[end+1:]
	}
	rr.sample = rr.build(func(name string) string {
		if rests[name] {
			return ""
		}
		return "x"
	}) + tail
	if !redirectAllowed(rr.sample) {
		if form, origin := render.RedirectForm(rr.sample); form == render.Absolute {
			return nil, fmt.Errorf("Redirect goes to %s, which ui.AllowRedirect has not admitted: call it before ui.Rules", origin)
		}
		return nil, fmt.Errorf("Redirect %q is no redirect destination: a path that starts with one /, or an absolute http or https URL", rule.Redirect)
	}
	// A path of this site in another spelling would be redirected to the
	// canonical one, and from there by this rule again.
	if start == 0 {
		if _, err := url.PathUnescape(dest); err != nil {
			return nil, fmt.Errorf("Redirect %q has a malformed escape", rule.Redirect)
		}
		if canonical := canonicalPath(dest); canonical != dest {
			return nil, fmt.Errorf("Redirect %q is not in its canonical spelling (docs/routing.md, Requests), to which a request is redirected first: write %q", rule.Redirect, canonical+tail)
		}
	}
	return rr, nil
}

// wildcards returns the wildcard names of pattern, a valid one, each with
// whether it is a rest wildcard.
func wildcards(pattern string) map[string]bool {
	names := map[string]bool{}
	for segment := range strings.SplitSeq(pattern, "/") {
		if inner, ok := strings.CutPrefix(segment, "{"); ok && inner != "$}" {
			name, rest := strings.CutSuffix(strings.TrimSuffix(inner, "}"), "...")
			names[name] = rest
		}
	}
	return names
}

// build returns the destination's path with each wildcard replaced by its
// value, escaped segment by segment.
func (rr *redirectRule) build(value func(name string) string) string {
	var b strings.Builder
	for _, p := range rr.parts {
		switch {
		case !p.name:
			b.WriteString(p.text)
		case p.rest:
			segments := strings.Split(value(p.text), "/")
			for i, s := range segments {
				segments[i] = url.PathEscape(s)
			}
			b.WriteString(strings.Join(segments, "/"))
		default:
			b.WriteString(url.PathEscape(value(p.text)))
		}
	}
	return b.String()
}

// ServeHTTP answers with the redirect, as a page that redirects; the mux
// set the request's wildcard values. A destination longer than the
// destination rule allows is the visitor's doing, since Rules checked the
// rule's own text: 414, not logged. answerPageRedirect checks the
// destination again. It answers every request, one from another site
// included: the rule is the application's own, and the destination runs
// its own cross-site check (an open endpoint that moved keeps working).
func (rr *redirectRule) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	r, report := collectFailures(r)
	defer report()
	to := rr.build(r.PathValue)
	switch {
	case strings.HasPrefix(rr.tail, "?"), r.URL.RawQuery == "":
		to += rr.tail
	default:
		to += "?" + escapeQuery(r.URL.RawQuery) + rr.tail
	}
	if len(to) > render.MaxDestination {
		answerError(w, r, "414 URI Too Long", http.StatusRequestURITooLong)
		return
	}
	answerPageRedirect(w, r, to, rr.status, currentBuild())
}

// escapeQuery percent-encodes what of a request's raw query the
// destination rule refuses, and #, which a request line may hold in it.
func escapeQuery(q string) string {
	var b strings.Builder
	for _, c := range []byte(q) {
		if c <= ' ' || c >= 0x7f || c == '\\' || c == '#' {
			fmt.Fprintf(&b, "%%%02X", c)
		} else {
			b.WriteByte(c)
		}
	}
	return b.String()
}

func (pr *pathRules) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// A path in another spelling gets the generated handler's redirect here
	// already, so neither a rule nor a handler beside the tree (an
	// http.ServeMux decodes segments) sees it. A request without a path
	// (CONNECT host:port) has no spelling: it goes to next untouched.
	// An unsafe request from another site or origin gets the one refusal
	// instead, as at every address (refuseCrossOrigin).
	if canonical, escaped := CanonicalPath(r), r.URL.EscapedPath(); escaped != "" && canonical != escaped {
		if refuseCrossOrigin(w, r, false) {
			return
		}
		unescaped, _ := url.PathUnescape(canonical) // valid: the escaped path was
		http.Redirect(w, r, (&url.URL{Path: unescaped, RawPath: canonical, RawQuery: r.URL.RawQuery}).String(), http.StatusTemporaryRedirect)
		return
	}
	if !ruled(r) {
		pr.next.ServeHTTP(w, r)
		return
	}
	for _, hr := range pr.headers {
		if ruleFor(hr.mux, r) == hr {
			for name, values := range hr.header {
				w.Header()[name] = slices.Clone(values)
			}
		}
	}
	if redirectable(r) && ruleFor(pr.redirects, r) != nil {
		pr.redirects.ServeHTTP(w, r) // sets the wildcard values
		return
	}
	pr.next.ServeHTTP(w, r)
}

// ruleFor returns the rule of mux that matches r: nil for none, and for
// the mux's own redirect to a path with a trailing slash, which is no rule.
func ruleFor(mux *http.ServeMux, r *http.Request) http.Handler {
	switch found, _ := mux.Handler(r); found.(type) {
	case *headerRule, *redirectRule:
		return found
	}
	return nil
}

// ruled reports whether rules apply to r: not to the request target * nor
// to the framework's paths, tested as the generated Handler tests them, so
// its 400 comes first; not to a request without a path (CONNECT) or a path
// in another spelling (ServeHTTP redirects it first).
func ruled(r *http.Request) bool {
	escaped := r.URL.EscapedPath()
	return r.RequestURI != "*" && canonicalPath(escaped) == escaped && !underAssets(escaped)
}

// redirectable reports whether redirect rules apply to r, to which rules
// apply: not to a path holding an encoded slash, backslash or NUL, or a . or
// .. segment once decoded, so a wildcard value never holds a separator the
// client hid (nor a segment that is an encoded slash alone, which the mux
// would take for the end of the path). Header rules apply, matched on the
// segments.
func redirectable(r *http.Request) bool {
	lower := strings.ToLower(r.URL.EscapedPath())
	if strings.Contains(lower, "%2f") || strings.Contains(lower, "%5c") || strings.Contains(lower, "%00") {
		return false
	}
	for segment := range strings.SplitSeq(r.URL.Path, "/") {
		if segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

// underAssets reports whether the path p is under AssetsPath, with or
// without its trailing slash.
func underAssets(p string) bool {
	return strings.HasPrefix(p, AssetsPath) || p == strings.TrimSuffix(AssetsPath, "/")
}

// unreserved holds the unreserved characters of RFC 3986.
const unreserved = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~"

// CanonicalPath returns the canonical spelling of r's path, escaped and
// without the query: the path that a generated Handler, and Rules, redirect r
// to (307; a navigation in place gets the redirect answer of
// docs/redirects.md for the same path), for every method and before any
// middleware, whatever the path names; r.URL.EscapedPath() itself when r is in
// its canonical spelling and for the request target *. An empty path (CONNECT
// host:port, an absolute-form request line without a path) gives /; Rules
// hands such a request on unchanged. CanonicalPath(r) == r.URL.EscapedPath()
// asks whether r is in its canonical spelling: a router of the application's
// own that routes by that path stays in step with the tree
// (docs/routing.md). It reads r.URL as the caller left it, so after
// http.StripPrefix or a rewrite it answers for the rewritten path: call it on
// the request as received. r.URL must not be nil, as for every handler of
// net/http.
func CanonicalPath(r *http.Request) string {
	escaped := r.URL.EscapedPath() // valid escapes, whatever Path and RawPath hold
	if r.RequestURI == "*" {
		return escaped
	}
	return canonicalPath(escaped)
}

// canonicalPath returns the canonical spelling of the escaped path p, as
// the generated templstackCanonical does: the normal form of RFC 3986 for
// each segment between slashes (escapes in upper case, an escape of an
// unreserved character decoded, all else as written), but an escaped . or
// .. kept escaped; then the path as ServeMux cleans it: rooted, without dot
// elements or repeated slashes, keeping a trailing slash.
func canonicalPath(p string) string {
	segments := strings.Split(p, "/")
	for i, s := range segments {
		var b strings.Builder
		for j := 0; j < len(s); j++ {
			if s[j] != '%' {
				b.WriteByte(s[j])
				continue
			}
			e := strings.ToUpper(s[j : j+3]) // valid: an escaped path is
			if c, _ := url.PathUnescape(e); strings.Contains(unreserved, c) {
				e = c
			}
			b.WriteString(e)
			j += 2
		}
		segments[i] = b.String()
		if v := segments[i]; (v == "." || v == "..") && v != s {
			segments[i] = strings.Repeat("%2E", len(v))
		}
	}
	p = "/" + strings.Join(segments, "/")
	clean := path.Clean(p)
	if p[len(p)-1] == '/' && clean != "/" {
		clean += "/"
	}
	return clean
}
