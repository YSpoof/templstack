package ui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// FormName tells the form a request addresses from its method and query
// alone: a POST's first _form, also of an upload hook; "" for any other
// request, and the body is never read.
func TestFormNameOfRequest(t *testing.T) {
	for _, c := range []struct {
		method, target, header, want string
	}{
		{"GET", "/login?_form=a", "", ""},
		{"HEAD", "/login?_form=a", "", ""},
		{"POST", "/login", "", ""},
		{"POST", "/login?_form=", "", ""},
		{"POST", "/login?_form=a", "", "a"},
		{"POST", "/login?_form=a&_form=b", "", "a"},
		{"POST", "/login?_upload=begin&_form=a", "", "a"},
		{"POST", "/login?_upload=begin", "", ""},    // the framework answers it before middleware, naming no form
		{"POST", "/login", dataHeader, ""},          // a page data request
		{"POST", "/login?_form=a", dataHeader, "a"}, // a page data request that carries _form: the gate refuses too much, never too little
		{"POST", "/login?_form=", dataHeader, ""},   // and with an empty one
	} {
		r := httptest.NewRequest(c.method, c.target, strings.NewReader("_form=body"))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if c.header != "" {
			r.Header.Set(c.header, "1")
		}
		if got := FormName(r); got != c.want {
			t.Errorf("%s %s %s: %q, want %q", c.method, c.target, c.header, got, c.want)
		}
		if body, _ := io.ReadAll(r.Body); string(body) != "_form=body" || r.Form != nil {
			t.Errorf("%s %s: the body was read", c.method, c.target)
		}
	}
}

// formNameRan lists the form functions of the gate tree that ran.
var formNameRan []string

// formNamePublic is the gate's allow-list: the forms each public page
// admits.
var formNamePublic = map[string][]string{"/login": {"uiFormNameTest.login"}}

// formNameGate admits a POST to a public page only for that page's forms,
// as docs/middlewarecode.md, "A page a gate lets through", has it.
func formNameGate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if name := FormName(r); name != "" && !slices.Contains(formNamePublic[r.URL.Path], name) {
			http.Error(rw, "403 forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(rw, r)
	})
}

var formNameRoot = placeChain(nil, "formname", formNameGate)

var (
	_ = NewForm("uiFormNameTest.login", func(*Cx, struct{ A string }) error { formNameRan = append(formNameRan, "login"); return nil })
	_ = NewForm("uiFormNameTest.close", func(*Cx, struct{ A string }) error { formNameRan = append(formNameRan, "close"); return nil })
	_ = NewForm("uiFormNameTest.direct", saveDirect, Direct(directHooks))
)

// A gate at the root that admits /login by path refuses, by FormName, a
// signed-in form and a signed-in form's upload hook posted there, before
// either function runs, and lets the page's own form through.
func TestFormNameGate(t *testing.T) {
	captureCallLog(t)
	for _, name := range []string{"uiFormNameTest.login", "uiFormNameTest.close", "uiFormNameTest.direct"} {
		withGuard(t, formEndpoint.key, name, formNameRoot)
	}
	page := behind(formNameRoot, servePage(func(*http.Request) templ.Component { return text("<p>login</p>") }, nil))
	mux := http.NewServeMux()
	mux.Handle("GET /login", page)
	mux.Handle("POST /login", formPost(page))
	send := func(target, kind, body string, runtime bool) int {
		r := namesRequest(target, kind, body)
		if !runtime {
			r.Header.Del(requestHeader)
		}
		formNameRan = nil
		rw := httptest.NewRecorder()
		rw2, r2 := install(rw, r)
		mux.ServeHTTP(rw2, r2)
		return rw.Code
	}
	urlencoded := "application/x-www-form-urlencoded"
	if s := send("/login?_form=uiFormNameTest.close", urlencoded, "A=1", false); s != http.StatusForbidden || len(formNameRan) != 0 {
		t.Errorf("signed-in form at /login: %d, ran %v; want 403 from the gate", s, formNameRan)
	}
	begun := len(directLog.begun)
	hook := `{"field":"Cover","name":"a.png","type":"image/png","size":3}`
	if s := send("/login?_upload=begin&_form=uiFormNameTest.direct", "application/json", hook, true); s != http.StatusForbidden || len(directLog.begun) != begun {
		t.Errorf("signed-in upload hook at /login: %d, begun %d; want 403 from the gate", s, len(directLog.begun)-begun)
	}
	if s := send("/login?_form=uiFormNameTest.login", urlencoded, "A=1", false); s != http.StatusSeeOther || !slices.Equal(formNameRan, []string{"login"}) {
		t.Errorf("public form at /login: %d, ran %v; want 303 and its function", s, formNameRan)
	}
}
