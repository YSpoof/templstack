package ui

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yspoof/templstack/internal/render"
)

// The hooks of direct uploads (Direct): a POST to the form's own address
// with _upload set to begin, sign, complete or abort, a JSON body, as the
// runtime sends it. checkForm runs the checks of a submission and those of
// the runtime's requests (checkUpload); serveForm, behind the page's
// middleware and after the page function, hands it to serveDirect.

// uploadQuery is the query parameter that names the hook of a request.
const uploadQuery = "_upload"

// The limits of the hooks (browser/testdata/direct.json).
const (
	maxRefBytes  = 1024
	maxParts     = 10000
	maxSignParts = 100
	// maxAbortTokens is the most stored files a submission can carry: one
	// per pair.
	maxAbortTokens  = render.FormPairs
	maxPartURL      = 8 << 10
	maxHeaders      = 32
	maxCollectBytes = 64
	maxTagBytes     = 256
	maxFileType     = 255
	maxSafeInt      = 1<<53 - 1
)

// checkUpload is the part of checkForm for a hook request to the form
// named name, before the name is looked up, and reports whether r passed:
// 400 for _upload given more than once or not one of the four hooks, 403
// without X-Templstack-Request: 1, 415 for a body that is not JSON. A
// request that passes has its body bounded at FormBodyBytes.
func checkUpload(rw http.ResponseWriter, r *http.Request, name string) bool {
	words := r.URL.Query()[uploadQuery]
	if len(words) != 1 || !slices.Contains([]string{"begin", "sign", "complete", "abort"}, words[0]) {
		badRequest(rw, r)
		return false
	}
	if !fromRuntime(rw, r, formEndpoint, name) || !jsonBody(rw, r) {
		return false
	}
	r.Body = http.MaxBytesReader(rw, r.Body, render.FormBodyBytes)
	return true
}

// hookRequest is a hook request being served.
type hookRequest struct {
	rw    http.ResponseWriter
	r     *http.Request
	f     *form
	name  string // the form's
	scope string // its tokens' (tokenScope)
	word  string // the hook's
	cx    *Cx
}

// serveDirect serves the hook request r of the form f named name: its body
// decoded strictly as the hook's request (413, 400), the hook's checks and
// its tokens (400), the hook, and the answer.
func serveDirect(rw http.ResponseWriter, r *http.Request, f *form, name string) {
	refuseFlash(r, "direct upload hook")
	h := &hookRequest{rw: rw, r: r, f: f, name: name, scope: tokenScope(name, r.URL.Query().Get(formKeyQuery)), word: r.URL.Query().Get(uploadQuery), cx: &Cx{ctx: r.Context(), request: r, form: true}}
	switch h.word {
	case "begin":
		var req struct {
			Field string `json:"field"`
			Name  string `json:"name"`
			Type  string `json:"type"`
			Size  int64  `json:"size"`
		}
		mangled := false
		if h.decode(&req, &mangled) {
			h.begin(FileInfo(req), mangled)
		}
	case "sign":
		var req struct {
			Token string `json:"token"`
			Parts []int  `json:"parts"`
		}
		if h.decode(&req, nil) {
			h.sign(req.Token, req.Parts)
		}
	case "complete":
		var req struct {
			Token string   `json:"token"`
			Tags  []string `json:"tags"`
		}
		if h.decode(&req, nil) {
			h.complete(req.Token, req.Tags)
		}
	default:
		var req struct {
			Tokens []string `json:"tokens"`
		}
		if h.decode(&req, nil) {
			h.abort(req.Tokens)
		}
	}
}

// decode reads the body into req, refusing a member req does not have: 413
// for a body over the limit, 400 for anything else that does not decode.
// With mangled, a body of UTF-8 whose strings escape a lone surrogate, as
// JSON.stringify writes one, decodes with each such escape U+FFFD and sets
// *mangled.
func (h *hookRequest) decode(req any, mangled *bool) bool {
	body, err := io.ReadAll(h.r.Body)
	if err == nil {
		err = json.Unmarshal(body, req, json.RejectUnknownMembers(true))
		if err != nil && mangled != nil && utf8.Valid(body) && json.Unmarshal(body, req, json.RejectUnknownMembers(true), jsontext.AllowInvalidUTF8(true)) == nil {
			err, *mangled = nil, true
		}
	}
	switch {
	case err == nil:
		return true
	case readError(err) != nil:
		answerError(h.rw, h.r, "413 request body too large", http.StatusRequestEntityTooLarge)
	default:
		h.bad()
	}
	return false
}

// bad answers 400 (badRequest).
func (h *hookRequest) bad() { badRequest(h.rw, h.r) }

// refuse answers 422 with the field error p of field, worded for the
// request: the browser shows it at the field and uploads nothing.
func (h *hookRequest) refuse(field string, p render.Problem) {
	h.invalid(map[string]string{field: wordProblem(h.cx, field, p, http.StatusUnprocessableEntity)})
}

// invalid answers 422 with the field errors errs, or 500, logged, for one
// that cannot travel.
func (h *hookRequest) invalid(errs map[string]string) {
	if err := writeFieldErrors(h.rw, h.r, errs, nil); err != nil {
		h.failed(err)
	}
}

// failed answers 500 for err, logged with the form's name and the hook.
func (h *hookRequest) failed(err error) {
	formEndpoint.failed(h.rw, h.r, h.name, fmt.Errorf("direct upload %s: %w", h.word, err))
}

// answer writes v as the JSON answer, 200.
func (h *hookRequest) answer(v any) {
	body, err := json.Marshal(v, json.Deterministic(true))
	if err != nil {
		h.failed(err)
		return
	}
	h.rw.Header().Set("Content-Type", "application/json")
	_, _ = h.rw.Write(body) // the client went away; nothing to do
}

// run calls the hook fn and reports whether it succeeded; for a failure it
// answers: cx.Fail's status, a 422 with the field errors of an error made
// of Invalid, or a 500, logged, for a panic, any other error, and a call of
// Redirect, Stay, Emit or Refresh.
func (h *hookRequest) run(fn func() error) bool {
	var err error
	panicked := true
	func() {
		defer recoverPanic(&err)
		err = fn()
		panicked = false
	}()
	cx := h.cx
	switch {
	case panicked:
	case cx.redirected || cx.stay || cx.refreshPage || len(cx.refresh) > 0 || len(cx.emits.events) > 0 || cx.emits.problem != "":
		err = errors.New("a hook may not call cx.Redirect, cx.Stay, cx.Emit, cx.Refresh or cx.RefreshPage")
	case cx.failure != nil:
		if status, chosen := errors.AsType[failStatus](cx.failure); chosen {
			answerFailure(h.rw, h.r, int(status))
			return false
		}
		err = cx.failure
	case err == nil:
		return true
	default:
		if errs, again, ok := fieldErrors(err, h.f); ok && !again.IsValid() {
			h.invalid(errs)
			return false
		}
	}
	h.failed(err)
	return false
}

// isStored reports whether path is a stored file field of f.
func isStored(f *form, path string) bool { return render.IsStored(f.fields, path) }

// openBegun returns the payload of raw when it opens as a begun token of
// the form, not expired, whose field is a stored file field of it.
func (h *hookRequest) openBegun(raw string) (uploadToken, bool) {
	t, ok, expired := openToken(begunKey(), h.scope, raw)
	return t, ok && !expired && isStored(h.f, t.Field)
}

// begin serves the begin hook for the file f: Begin, then its answer
// checked, sealed and sent, with the field error of the file if the
// browser cannot upload it (UploadFailed). A request no browser sends for
// a real file is a 400; a name a real file can have and the server does
// not take (fileName), or one with a lone surrogate (mangled, decode), is
// the field error UploadFailed, before Begin.
func (h *hookRequest) begin(f FileInfo, mangled bool) {
	if !isStored(h.f, f.Field) || f.Name == "" || strings.ContainsAny(f.Name, "/\x00") ||
		len(f.Type) > maxFileType || !printable(f.Type) || f.Size < 0 || f.Size > maxSafeInt {
		h.bad()
		return
	}
	if mangled || !fileName(f.Name) {
		h.refuse(f.Field, render.UploadFailed)
		return
	}
	var p Parts
	if !h.run(func() (err error) { p, err = h.f.direct.Begin(h.cx, f); return err }) {
		return
	}
	parts, header, err := checkParts(p, f.Size, h.f.direct.Sign != nil, plainPage(h.r))
	if err != nil {
		// The application may have created the upload at the store.
		if validRef(p.Ref) {
			h.callAbort(p.Ref)
		}
		if errors.Is(err, errTooManyParts) {
			// The size is the visitor's claim: their error, not logged.
			h.refuse(f.Field, render.UploadTooLarge)
			return
		}
		h.failed(fmt.Errorf("Begin's answer: %w", err))
		return
	}
	token, _ := sealToken(begunKey(), h.scope, uploadToken{Field: f.Field, Ref: p.Ref, Name: f.Name, Type: f.Type, Size: f.Size, PartSize: p.Size, Parts: parts, Collect: p.Collect})
	h.answer(map[string]any{
		"token": token, "partSize": p.Size, "parts": parts, "urls": append([]string{}, p.URLs...),
		"header": header, "collect": p.Collect, "signs": h.f.direct.Sign != nil,
		"failed": wordProblem(h.cx, f.Field, render.UploadFailed, http.StatusOK),
	})
}

// sign serves the sign hook: the URLs of parts of the upload of token.
func (h *hookRequest) sign(token string, parts []int) {
	if h.f.direct.Sign == nil {
		answerNotFound(h.rw, h.r)
		return
	}
	t, ok := h.openBegun(token)
	if !ok || len(parts) == 0 || len(parts) > maxSignParts {
		h.bad()
		return
	}
	for i, n := range parts {
		if n < 1 || n > t.Parts || slices.Contains(parts[:i], n) {
			h.bad()
			return
		}
	}
	var urls []string
	if !h.run(func() (err error) { urls, err = h.f.direct.Sign(h.cx, t.Ref, parts); return err }) {
		return
	}
	if len(urls) != len(parts) {
		h.failed(fmt.Errorf("Sign returned %d URLs for %d parts", len(urls), len(parts)))
		return
	}
	for _, u := range urls {
		if err := checkPartURL(u, plainPage(h.r)); err != nil {
			h.failed(fmt.Errorf("Sign's answer: %w", err))
			return
		}
	}
	h.answer(map[string]any{"urls": urls})
}

// complete serves the complete hook: Complete with the tags of the parts,
// then the stored token of the file.
func (h *hookRequest) complete(token string, tags []string) {
	t, ok := h.openBegun(token)
	want := 0
	if t.Collect != "" {
		want = t.Parts
	}
	if !ok || len(tags) != want || slices.ContainsFunc(tags, func(tag string) bool { return tag == "" || len(tag) > maxTagBytes || !printable(tag) }) {
		h.bad()
		return
	}
	if want == 0 {
		tags = nil
	}
	if !h.run(func() error { return h.f.direct.Complete(h.cx, t.Ref, tags) }) {
		return
	}
	stored, expires := sealToken(storedKey(), h.scope, uploadToken{Field: t.Field, Ref: t.Ref, Name: t.Name, Type: t.Type, Size: t.Size})
	h.answer(map[string]any{"stored": stored, "expires": expires})
}

// abort serves the abort hook: Abort for each distinct token that opens as
// a begun token of the form, in order, a panic logged and the rest run;
// 204.
func (h *hookRequest) abort(tokens []string) {
	if len(tokens) == 0 || len(tokens) > maxAbortTokens {
		h.bad()
		return
	}
	seen := map[string]bool{}
	for _, raw := range tokens {
		if seen[raw] {
			continue
		}
		seen[raw] = true
		if t, ok := h.openBegun(raw); ok {
			h.callAbort(t.Ref)
		}
	}
	h.rw.WriteHeader(http.StatusNoContent)
}

// callAbort calls Abort for ref, its panic logged.
func (h *hookRequest) callAbort(ref string) {
	var err error
	func() {
		defer recoverPanic(&err)
		h.f.direct.Abort(h.cx, ref)
	}()
	if err != nil {
		formEndpoint.logFailed(h.r, h.name, fmt.Errorf("direct upload abort: %w", err))
	}
}

// errTooManyParts is checkParts' error for a file that would make more
// than maxParts parts, answered by begin as the field error UploadTooLarge:
// a Begin that does not bound the size leaves that to the claim.
var errTooManyParts = fmt.Errorf("more than %d parts", maxParts)

// checkParts checks Begin's answer p for a file of size bytes, signs when
// the form has Sign and plain when the page is plain HTTP (plainPage), and
// returns the count of parts and the header to send, one value per name.
// Too many parts is told before the rules of URLs, headers and Collect.
func checkParts(p Parts, size int64, signs, plain bool) (int, map[string]string, error) {
	if !validRef(p.Ref) {
		return 0, nil, fmt.Errorf("Ref is not 1 to %d bytes of UTF-8 without control characters", maxRefBytes)
	}
	if p.Size < 0 {
		return 0, nil, fmt.Errorf("Size %d is negative", p.Size)
	}
	parts := int64(1)
	if size > 0 && p.Size > 0 {
		parts = (size-1)/p.Size + 1 // without overflow for any Size
	}
	switch {
	case parts > maxParts:
		return 0, nil, errTooManyParts
	case !signs && int64(len(p.URLs)) != parts:
		return 0, nil, fmt.Errorf("%d URLs for %d parts, without Sign", len(p.URLs), parts)
	case int64(len(p.URLs)) > parts:
		return 0, nil, fmt.Errorf("%d URLs for %d parts", len(p.URLs), parts)
	case len(p.Header) > maxHeaders:
		return 0, nil, fmt.Errorf("%d header names: at most %d", len(p.Header), maxHeaders)
	case p.Collect != "" && (len(p.Collect) > maxCollectBytes || !httpToken(p.Collect)):
		return 0, nil, fmt.Errorf("Collect %q is not a header name of at most %d bytes", p.Collect, maxCollectBytes)
	}
	for _, u := range p.URLs {
		if err := checkPartURL(u, plain); err != nil {
			return 0, nil, err
		}
	}
	header := map[string]string{}
	for name, values := range p.Header {
		lower := strings.ToLower(name)
		switch {
		case !httpToken(name) || slices.Contains(forbiddenHeaders, lower) || strings.HasPrefix(lower, "proxy-") || strings.HasPrefix(lower, "sec-") || strings.HasPrefix(lower, "x-templstack-"):
			return 0, nil, fmt.Errorf("the header %q is no name a browser sends, or the framework's", name)
		case len(values) != 1 || strings.ContainsFunc(values[0], func(c rune) bool { return c != '\t' && (c < ' ' || c == 0x7f) }):
			return 0, nil, fmt.Errorf("the header %q has not one value a browser sends", name)
		}
		header[name] = values[0]
	}
	return int(parts), header, nil
}

// validRef reports whether ref can be Begin's Ref: 1 to maxRefBytes bytes
// of UTF-8 without control characters.
func validRef(ref string) bool {
	return ref != "" && len(ref) <= maxRefBytes && utf8.ValidString(ref) && !strings.ContainsFunc(ref, unicode.IsControl)
}

// forbiddenHeaders are the request headers a browser does not let a page
// set, lower case; Proxy-* and Sec-* too. X-Templstack-* are the
// framework's: X-Templstack-Request would make the runtime add the page's
// build to the PUTs (browser/stale.js).
var forbiddenHeaders = []string{"accept-charset", "accept-encoding", "access-control-request-headers", "access-control-request-method",
	"access-control-request-private-network", "connection", "content-length", "cookie", "cookie2", "date", "dnt", "expect", "host",
	"keep-alive", "origin", "referer", "set-cookie", "te", "trailer", "transfer-encoding", "upgrade", "via"}

// checkPartURL returns an error when raw is no URL the runtime may PUT a
// part to: absolute, at most 8 KiB, without user information or fragment,
// https, or http for a loopback host or when plain, the page is plain HTTP
// (plainPage).
func checkPartURL(raw string, plain bool) error {
	u, err := url.Parse(raw)
	switch {
	case len(raw) > maxPartURL:
		return fmt.Errorf("a URL of %d bytes: at most %d", len(raw), maxPartURL)
	case err != nil || !u.IsAbs() || u.Host == "" || u.Opaque != "":
		return fmt.Errorf("the URL %.80q is not absolute", raw)
	case u.User != nil:
		return fmt.Errorf("the URL %.80q has user information", raw)
	case strings.Contains(raw, "#"):
		return fmt.Errorf("the URL %.80q has a fragment", raw)
	case u.Scheme == "https", u.Scheme == "http" && (plain || localHost(u.Host)):
		return nil
	}
	return fmt.Errorf("the URL %.80q is not https", raw)
}

// fileName reports whether name can be a file's name in a begin request:
// 1 to FormFileNameBytes bytes of UTF-8, as the multipart path bounds it,
// and a base name, as the standard library gives one of a multipart body
// (filepath.Base), so without a slash, and without control characters.
func fileName(name string) bool {
	return name != "" && len(name) <= render.FormFileNameBytes && utf8.ValidString(name) &&
		!strings.ContainsFunc(name, func(c rune) bool { return c == '/' || unicode.IsControl(c) })
}

// printable reports whether s is printable ASCII, 0x20 to 0x7e.
func printable(s string) bool {
	return !strings.ContainsFunc(s, func(c rune) bool { return c < ' ' || c > '~' })
}
