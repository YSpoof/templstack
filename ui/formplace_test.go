package ui

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// placeRan lists the middleware of the place tree that ran, in order.
var placeRan []string

func placeRoot(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		placeRan = append(placeRan, "root")
		next.ServeHTTP(rw, r)
	})
}

// placeLogin sends a visitor without a session to /login, with a cookie
// and a Vary of its own.
func placeLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		placeRan = append(placeRan, "login")
		rw.Header().Add("Vary", "Cookie")
		http.SetCookie(rw, &http.Cookie{Name: "seen", Value: "1"})
		http.Redirect(rw, r, "/login", http.StatusSeeOther)
	})
}

// placeHidden answers ErrorPage(404) with X-Refuse: page, else hands on.
func placeHidden(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		placeRan = append(placeRan, "hidden")
		if r.Header.Get("X-Refuse") == "page" {
			ErrorPage(rw, r, http.StatusNotFound)
			return
		}
		next.ServeHTTP(rw, r)
	})
}

func placeSibling(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		placeRan = append(placeRan, "sibling")
		next.ServeHTTP(rw, r)
	})
}

func placeChild(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		placeRan = append(placeRan, "child")
		next.ServeHTTP(rw, r)
	})
}

// placeChain returns the chain of pkg below parent with own.
func placeChain(parent *link.Middleware, pkg string, own func(http.Handler) http.Handler) *link.Middleware {
	return &link.Middleware{
		Parent:     parent,
		Package:    "example.com/place/" + pkg,
		Own:        []func(http.Handler) http.Handler{own},
		ErrorPages: func(*http.Request, int) []func() templ.Component { return nil },
	}
}

var (
	placeRootChain    = placeChain(nil, "root", placeRoot)
	placeLoginChain   = placeChain(placeRootChain, "account", placeLogin)
	placeHiddenChain  = placeChain(placeRootChain, "hidden", placeHidden)
	placeSiblingChain = placeChain(placeRootChain, "sibling", placeSibling)
	placeChildChain   = placeChain(placeHiddenChain, "hidden/child", placeChild)
)

var (
	_ = NewForm("uiPlaceTest.form", func(*Cx, struct{ A string }) error { return nil })
	_ = NewForm("uiPlaceTest.direct", saveDirect, Direct(directHooks))
)

// placeTree serves a page behind each chain, as a generated handler does,
// and /bare behind none.
func placeTree(t *testing.T) http.Handler {
	withRouteView(t, viewIndex)
	withPageData(t)
	mux := http.NewServeMux()
	for path, m := range map[string]*link.Middleware{
		"/pub": placeRootChain, "/account": placeLoginChain, "/hidden/x": placeHiddenChain,
		"/sibling/x": placeSiblingChain, "/hidden/child/x": placeChildChain, "/bare": nil,
	} {
		page := behind(m, servePage(func(*http.Request) templ.Component { return text("<p>page</p>") }, nil))
		mux.Handle("GET "+path, page)
		mux.Handle("POST "+path, formPost(page))
	}
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
}

// Security: a form of a hidden directory posted at a page whose chain does
// not include the form's answers, byte for byte, as a name nothing
// declares, before any middleware of that page runs: at a public page, at a page of no middleware, at a
// page whose guard redirects to a sign-in, at a page of a sibling
// directory; an upload hook alike. Posted at a page behind the form's own
// chain, or a child page whose chain includes it, the form is served.
func TestFormNameBehindAnotherPage(t *testing.T) {
	captureCallLog(t)
	h := placeTree(t)
	withGuard(t, formEndpoint.key, "uiPlaceTest.form", placeHiddenChain)
	withGuard(t, formEndpoint.key, "uiPlaceTest.direct", placeHiddenChain)
	send := func(target, kind, body string, runtime bool) (int, string, http.Header, []string) {
		r := namesRequest(target, kind, body)
		if !runtime {
			r.Header.Del(requestHeader)
		}
		placeRan = nil
		rw := httptest.NewRecorder()
		h.ServeHTTP(rw, r)
		s, b, hd := alikeAnswer(rw)
		return s, b, hd, placeRan
	}
	urlencoded := "application/x-www-form-urlencoded"
	for _, page := range []string{"/pub", "/account", "/sibling/x", "/bare"} {
		for _, runtime := range []bool{false, true} {
			for _, c := range []struct{ what, query, form, kind, body string }{
				{"form", "?_form=", "uiPlaceTest.form", urlencoded, "A=1"},
				{"upload hook", "?_upload=begin&_form=", "uiPlaceTest.direct", "application/json", `{"field":"Cover","name":"a.png","type":"image/png","size":3}`},
			} {
				if c.what == "upload hook" && !runtime {
					continue
				}
				s, b, hd, ran := send(page+c.query+"uiPlaceTest.nothing", c.kind, c.body, runtime)
				if s != http.StatusNotFound || len(ran) != 0 {
					t.Errorf("%s, %s, runtime %t, unknown: %d %q, ran %v", page, c.what, runtime, s, b, ran)
				}
				s2, b2, hd2, ran2 := send(page+c.query+c.form, c.kind, c.body, runtime)
				if s2 != s || b2 != b || !maps.EqualFunc(hd2, hd, slices.Equal) || len(ran2) != 0 {
					t.Errorf("%s, %s, runtime %t: %d %q %v, ran %v\nunknown: %d %q %v", page, c.what, runtime, s2, b2, hd2, ran2, s, b, hd)
				}
			}
		}
	}
	for _, page := range []string{"/hidden/x", "/hidden/child/x"} {
		if s, b, _, ran := send(page+"?_form=uiPlaceTest.form", urlencoded, "A=1", false); s != http.StatusSeeOther || len(ran) == 0 {
			t.Errorf("%s: %d %q, ran %v, want 303 through the chain", page, s, b, ran)
		}
	}
}
