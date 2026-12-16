package open

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
)

// Reference is the golden file that both forms of the tree must serve
// byte for byte, below this package's directory: the one marked publiccode
// at the root, in the test of package codetest, and the one without
// middleware at the root, in this package's test, which writes it with
// UPDATE_GOLDEN=1.
const Reference = "testdata/public.txt"

// token matches the render's token of a page, which differs by render;
// build its build value and head digest, which hashes the head with the
// build value in it: both differ by program; and runtime the name of the
// runtime directory, which hashes the runtime's files and changes with any
// of them.
var (
	token   = regexp.MustCompile(`data-templstack-token="([^"]+)"`)
	build   = regexp.MustCompile(`data-templstack-(build|head)="[^"]+"`)
	runtime = regexp.MustCompile(`runtime-[0-9a-f]{24}`)
)

// Public returns what h serves of the tree's public code to a visitor who
// named no one: its exprs.js, in the runtime directory and at the plain
// path, and the page /, its render token, build value, head digest and
// runtime directory written as TOKEN, BUILD, HEAD and runtime-RUNTIME.
func Public(h http.Handler) string {
	get := func(target string) string {
		rw := httptest.NewRecorder()
		h.ServeHTTP(rw, httptest.NewRequest(http.MethodGet, target, nil))
		return rw.Body.String()
	}
	page := get("/")
	_, rest, _ := strings.Cut(page, `<script type="module" src="`)
	dir, _, _ := strings.Cut(rest, "runtime.js")
	if m := token.FindStringSubmatch(page); m != nil {
		page = strings.ReplaceAll(page, m[1], "TOKEN")
	}
	page = build.ReplaceAllStringFunc(page, func(attr string) string {
		if strings.HasPrefix(attr, "data-templstack-build") {
			return `data-templstack-build="BUILD"`
		}
		return `data-templstack-head="HEAD"`
	})
	page = runtime.ReplaceAllString(page, "runtime-RUNTIME")
	return get(dir+"exprs.js") + "\n" + get("/_templstack/exprs.js") + "\n" + page + "\n"
}
