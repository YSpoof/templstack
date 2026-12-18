package ui

import (
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// The declarations the test reaches behind the hidden directory's guard,
// each answering when the guard lets the request pass.
var (
	_ = NewProc0("uiNamesTest.proc", func(*Cx) int { return 7 })
	_ = NewShard0("uiNamesTest.shard", func() templ.Component { return text("<p>shard</p>") })
	_ = NewStream0("uiNamesTest.stream", func(_ *Cx, send func(int) error) error { return send(1) })
	_ = NewForm("uiNamesTest.form", func(*Cx, struct{ A string }) error { return nil })
	_ = NewForm("uiNamesTest.direct", saveDirect, Direct(directHooks))
	_ = NewForm("uiNamesTest.files", func(*Cx, struct {
		A string
		F *multipart.FileHeader
	}) error {
		return nil
	}, UploadLimit(8<<20))
)

// A multipart body of one value, A=1, and its type.
const (
	namesMultipart     = "--x\r\nContent-Disposition: form-data; name=\"A\"\r\n\r\n1\r\n--x--\r\n"
	namesMultipartType = "multipart/form-data; boundary=x"
)

// namesRow is one malformed request: what it is, how it changes the
// well-formed request, and the status of a name the guard lets through.
// late marks a refusal that depends on the declaration (its body, a token):
// it comes after the guard, so a refused name answers as its guard does.
type namesRow struct {
	what   string
	edit   func(r *http.Request)
	public int
	late   bool
}

// namesKind is one endpoint kind: the well-formed request to the name, the
// guarded name it declares, and the malformed requests it refuses.
type namesKind struct {
	kind    string
	request func(name string) *http.Request
	h       http.Handler
	name    string
	ok      int // the status of the well-formed request the guard lets through
	rows    []namesRow
}

// namesRequest returns a request of the runtime: method POST, target,
// Content-Type kind and body.
func namesRequest(target, kind, body string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
	r.Header.Set("Content-Type", kind)
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	r.Header.Set(requestHeader, "1")
	return r
}

// badBody replaces the body of r with body.
func badBody(body string) func(r *http.Request) {
	return func(r *http.Request) {
		r.Body, r.ContentLength = io.NopCloser(strings.NewReader(body)), int64(len(body))
	}
}

// namesBodyOf replaces the body of r with body, of type kind.
func namesBodyOf(kind, body string) func(r *http.Request) {
	return func(r *http.Request) {
		r.Header.Set("Content-Type", kind)
		badBody(body)(r)
	}
}

// badQuery adds query to the target of r.
func badQuery(query string) func(r *http.Request) {
	return func(r *http.Request) {
		r.URL.RawQuery += query
		r.RequestURI = r.URL.RequestURI()
	}
}

// The refusals every name-addressed endpoint makes before it reads the
// name: the origin, the content type, for the runtime's requests the build
// and, for json ones, the header; the body's own after the guard.
func namesGeneric(runtime, json bool) []namesRow {
	rows := []namesRow{
		{"cross-site", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, http.StatusForbidden, false},
		{"foreign Origin", func(r *http.Request) { r.Header.Del("Sec-Fetch-Site"); r.Header.Set("Origin", "https://evil.example") }, http.StatusForbidden, false},
		{"text body", func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, http.StatusUnsupportedMediaType, false},
	}
	if runtime {
		rows = append(rows, namesRow{"other build", func(r *http.Request) { r.Header.Set(pageHeader, "another") }, http.StatusPreconditionFailed, false})
	}
	if json {
		rows = append(rows,
			namesRow{"no header", func(r *http.Request) { r.Header.Del(requestHeader) }, http.StatusForbidden, false},
			namesRow{"a form body", func(r *http.Request) { r.Header.Set("Content-Type", "application/x-www-form-urlencoded") }, http.StatusUnsupportedMediaType, false},
			namesRow{"malformed JSON", badBody(`{`), http.StatusBadRequest, true},
			namesRow{"oversized body", badBody(strings.Repeat(" ", maxBody+1)), http.StatusRequestEntityTooLarge, true},
		)
	}
	return rows
}

// Security: a declared name answers a malformed request as a name nothing
// declares. At every endpoint that addresses a declaration by name, the
// checks that do not depend on the declaration (method, origin, the
// runtime's header, the build, the content type, the query's shape) answer
// before the name is looked up, the unknown name gets the plain 404, the
// declaration's chain runs next and the checks of the declaration itself
// (its body, a form's encoding of it, a token) come last. So a name of a
// directory whose guard answers ErrorPage(404) answers every malformed
// request byte for byte as an unknown name; a guard that answers 401
// answers 401 there; only a visitor the guard lets through gets the
// refusals of the declaration's own checks, a form's own body type
// included.
func TestDeclaredNameAnswersBadRequestsAsUnknown(t *testing.T) {
	captureCallLog(t)
	tree := alikeTree(t)
	assets := Assets()
	withGuard(t, procEndpoint.key, "uiNamesTest.proc", alikeChain)
	withGuard(t, shardEndpoint.key, "uiNamesTest.shard", alikeChain)
	withGuard(t, streamEndpoint.key, "uiNamesTest.stream", alikeChain)
	withGuard(t, resourceEndpoint.key, "uiResourceTest.how", alikeChain)
	endpoint := func(path, body string) func(name string) *http.Request {
		return func(name string) *http.Request { return namesRequest(path+name, "application/json", body) }
	}
	// A submission of kind and body, of the runtime or without JavaScript.
	submit := func(kind, body string, runtime bool) func(name string) *http.Request {
		return func(name string) *http.Request {
			r := namesRequest("/hidden/x?_form="+name, kind, body)
			if !runtime {
				r.Header.Del(requestHeader)
			}
			return r
		}
	}
	urlencoded := "application/x-www-form-urlencoded"
	upload := func(name string) *http.Request {
		return namesRequest("/hidden/x?_form="+name+"&_upload=begin", "application/json", `{"field":"Cover","name":"a.png","type":"image/png","size":3}`)
	}
	formRows := []namesRow{
		{"empty _key", badQuery("&_key="), http.StatusBadRequest, false},
		{"_key twice", badQuery("&_key=a&_key=b"), http.StatusBadRequest, false},
		{"JSON body", func(r *http.Request) { r.Header.Set("Content-Type", "application/json") }, http.StatusUnsupportedMediaType, false},
		{"malformed body", badBody("A=%zz"), http.StatusBadRequest, true},
		{"oversized body", badBody("A=" + strings.Repeat("a", render.FormBodyBytes)), http.StatusRequestEntityTooLarge, true},
		{"multipart body", namesBodyOf(namesMultipartType, namesMultipart), http.StatusUnsupportedMediaType, true},
	}
	fileRows := []namesRow{
		formRows[0], formRows[1], formRows[2],
		{"URL-encoded body", namesBodyOf(urlencoded, "A=1"), http.StatusUnsupportedMediaType, true},
		{"malformed multipart body", badBody("--x\r\nbroken"), http.StatusBadRequest, true},
	}
	// A GET of a page with _form shows the page: the method is the
	// endpoints' alone.
	endpointRows := namesGeneric(true, true)
	for _, method := range []string{http.MethodGet, http.MethodHead, http.MethodOptions} {
		endpointRows = append(endpointRows, namesRow{method, func(r *http.Request) { r.Method = method }, http.StatusMethodNotAllowed, false})
	}
	kinds := []namesKind{
		{"procedure", endpoint(callPath, `[]`), assets, "uiNamesTest.proc", http.StatusOK, endpointRows},
		{"resource", endpoint(resourcePath, `[["a"]]`), assets, "uiResourceTest.how", http.StatusOK, endpointRows},
		{"shard", endpoint(shardPath, emptyShardBody), assets, "uiNamesTest.shard", http.StatusOK, endpointRows},
		{"stream", endpoint(streamPath, `[]`), assets, "uiNamesTest.stream", http.StatusOK, endpointRows},
		{"form post", submit(urlencoded, "A=1", false), tree, "uiNamesTest.form", http.StatusSeeOther, append(namesGeneric(false, false), formRows...)},
		{"form post of the runtime", submit(urlencoded, "A=1", true), tree, "uiNamesTest.form", http.StatusNoContent, append(namesGeneric(true, false), formRows...)},
		{"file form post", submit(namesMultipartType, namesMultipart, false), tree, "uiNamesTest.files", http.StatusSeeOther, append(namesGeneric(false, false), fileRows...)},
		{"file form post of the runtime", submit(namesMultipartType, namesMultipart, true), tree, "uiNamesTest.files", http.StatusNoContent, append(namesGeneric(true, false), fileRows...)},
		{"upload hook", upload, tree, "uiNamesTest.direct", http.StatusOK, append(namesGeneric(true, true),
			namesRow{"no such hook", func(r *http.Request) {
				r.URL.RawQuery = strings.Replace(r.URL.RawQuery, "_upload=begin", "_upload=nope", 1)
			}, http.StatusBadRequest, false},
			namesRow{"hook twice", badQuery("&_upload=sign"), http.StatusBadRequest, false},
			namesRow{"bad token", func(r *http.Request) {
				r.URL.RawQuery = strings.Replace(r.URL.RawQuery, "_upload=begin", "_upload=complete", 1)
				badBody(`{"token":"x","tags":["t"]}`)(r)
			}, http.StatusBadRequest, true},
		)},
	}
	serve := func(k namesKind, name, refuse string, edit func(r *http.Request)) (int, string, http.Header) {
		r := k.request(name)
		if edit != nil {
			edit(r)
		}
		if refuse != "" {
			r.Header.Set("X-Refuse", refuse)
		}
		rw := httptest.NewRecorder()
		k.h.ServeHTTP(rw, r)
		return alikeAnswer(rw)
	}
	for _, k := range kinds {
		if s, b, _ := serve(k, k.name, "", nil); s != k.ok {
			t.Errorf("%s, well formed: %d %q, want %d", k.kind, s, b, k.ok)
		}
		for _, row := range k.rows {
			status, body, header := serve(k, "uiNamesTest.nothing", "page", row.edit)
			if header.Get("Cache-Control") != "no-store" {
				t.Errorf("%s, %s, unknown: %v", k.kind, row.what, header)
			}
			want := row.public
			if row.late {
				want = http.StatusNotFound
			}
			if status != want {
				t.Errorf("%s, %s, unknown: %d %q, want %d", k.kind, row.what, status, body, want)
			}
			s, b, h := serve(k, k.name, "page", row.edit)
			if s != status || b != body || !maps.EqualFunc(h, header, slices.Equal) {
				t.Errorf("%s, %s, refused with 404: %d %q %v\nunknown: %d %q %v", k.kind, row.what, s, b, h, status, body, header)
			}
			want401 := want
			if row.late {
				want401 = http.StatusUnauthorized
			}
			if s, b, _ := serve(k, k.name, "401", row.edit); s != want401 {
				t.Errorf("%s, %s, refused with 401: %d %q, want %d", k.kind, row.what, s, b, want401)
			}
			if s, b, h := serve(k, k.name, "", row.edit); s != row.public || h.Get("Cache-Control") != "no-store" {
				t.Errorf("%s, %s, let through: %d %q %v, want %d", k.kind, row.what, s, b, h, row.public)
			}
		}
	}
}

// A request of several sets of a resource answers one item per set, past
// the reordered checks: a result beside a set that failed.
func TestResourceSetsAnswerPerItem(t *testing.T) {
	rw := httptest.NewRecorder()
	Assets().ServeHTTP(rw, namesRequest(resourcePath+"uiResourceTest.how", "application/json", `[["a"],["fail"]]`))
	if rw.Code != http.StatusOK || rw.Body.String() != `[["t","a"],[404]]` {
		t.Errorf("%d %q", rw.Code, rw.Body)
	}
}
