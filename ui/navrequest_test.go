package ui

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// predicatesSeen returns middleware that records, for the page's chain and
// each resource's, what IsDataRequest, IsViewNavigation and IsNavigation
// said, in the order the chains ran: "page dv-", "resource ---", d, v and
// n for true.
func predicatesSeen(seen *[]string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			chain := "page"
			if strings.HasPrefix(r.URL.Path, resourcePath) {
				chain = "resource"
			}
			mark := func(yes bool, c string) string {
				if yes {
					return c
				}
				return "-"
			}
			*seen = append(*seen, chain+" "+mark(IsDataRequest(r), "d")+mark(IsViewNavigation(r), "v")+mark(IsNavigation(r), "n"))
			next.ServeHTTP(rw, r)
		})
	}
}

// Every request of the runtime to a page, as the page's chain and a
// resource's see it, each with its own answer of the three predicates: the
// document load none; the GET navigation (X-Templstack-Navigate: 1) a
// navigation, its HEAD too; the page data request a data request, and with
// the frame on screen (X-Templstack-Navigate and X-Templstack-Frame) a view
// navigation too, never a navigation; with X-Templstack-Navigate alone it
// is the data request alone. The endpoint request a read runs with behind
// its resource's chain is none, as its endpoint's.
func TestIsDataRequestAndViewNavigation(t *testing.T) {
	var seen []string
	vh := viewNavHandler(t, withResourceChain(t, "uiResourceTest.how", predicatesSeen(&seen)))
	_, frame := navigation(vh, "/posts/3", nil)
	reads := `[["uiResourceTest.how",["3"]]]`
	for _, c := range []struct {
		name string
		send func() *httptest.ResponseRecorder
		want string
	}{
		{"document load", func() *httptest.ResponseRecorder { return getPage(vh, "/posts/3", nil) }, "[page ---]"},
		{"GET navigation", func() *httptest.ResponseRecorder { rw, _ := navigation(vh, "/posts/3", nil); return rw }, "[page --n]"},
		{"HEAD navigation", func() *httptest.ResponseRecorder {
			return getPage(vh, "/posts/3", func(r *http.Request) { r.Method = http.MethodHead; r.Header.Set(navigateHeader, "1") })
		}, "[page --n]"},
		{"navigation header 0", func() *httptest.ResponseRecorder {
			return getPage(vh, "/posts/3", func(r *http.Request) { r.Header.Set(navigateHeader, "0") })
		}, "[page ---]"},
		{"page data request", func() *httptest.ResponseRecorder { return postData(vh, "/posts/3", reads, nil) }, "[page d-- resource ---]"},
		{"view navigation", func() *httptest.ResponseRecorder { return postView(vh, "/posts/3", reads, frame, "", nil) }, "[page dv- resource ---]"},
		{"navigation without a frame", func() *httptest.ResponseRecorder {
			return postData(vh, "/posts/3", reads, func(r *http.Request) { r.Header.Set(navigateHeader, "1") })
		}, "[page d-- resource ---]"},
	} {
		seen = nil
		if rw := c.send(); rw.Code != http.StatusOK {
			t.Errorf("%s: %d\n%s", c.name, rw.Code, rw.Body)
		}
		if got := fmt.Sprint(seen); got != c.want {
			t.Errorf("%s: %s, want %s", c.name, got, c.want)
		}
	}
	// A form submission and a procedure call: POSTs of the runtime without
	// X-Templstack-Data.
	form := httptest.NewRequest(http.MethodPost, "/posts/3", strings.NewReader("a=1"))
	form.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	form.Header.Set(requestHeader, "1")
	form.Header.Set(navigateHeader, "1")
	call := httptest.NewRequest(http.MethodPost, callPath+"uiTest.call", strings.NewReader("[]"))
	call.Header.Set("Content-Type", "application/json")
	call.Header.Set(requestHeader, "1")
	for name, r := range map[string]*http.Request{"form submission": form, "procedure call": call} {
		if IsDataRequest(r) || IsViewNavigation(r) || IsNavigation(r) {
			t.Errorf("%s: a data request %t, a view navigation %t, a navigation %t", name, IsDataRequest(r), IsViewNavigation(r), IsNavigation(r))
		}
	}
}

// rotating is middleware that, as a membership middleware rotating its
// tokens at the start of a page's request, stores the viewer in the
// context: "rotated" in the page's chain, "arrived" in a resource's, which
// gets the request as it arrived. With X-Test: page it asks for the whole
// page (AnswerWithPage) in either chain; with X-Test: resource, in a
// resource's chain alone.
func rotating(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		viewer := "rotated"
		resource := strings.HasPrefix(r.URL.Path, resourcePath)
		if resource {
			viewer = "arrived"
		}
		if ask := r.Header.Get("X-Test"); ask == "page" || ask == "resource" && resource {
			AnswerWithPage(r.Context())
		}
		next.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), resourceKey{}, viewer)))
	})
}

// askFor returns an edit of a request that sets X-Test to ask.
func askFor(ask string) func(r *http.Request) {
	return func(r *http.Request) { r.Header.Set("X-Test", ask) }
}

// A view navigation's reads run behind their resource's chain, with the
// viewer as the request arrived; a middleware of the page's chain that
// calls AnswerWithPage has it answered with the whole page instead, as its
// GET navigation, byte for byte, with the headers of the fallback for no
// frame on screen: no read runs in a batch, the page's render reads with
// the viewer the page's chain stored.
func TestAnswerWithPage(t *testing.T) {
	vh := viewNavHandler(t, withResourceChain(t, "uiResourceTest.how", rotating))
	_, frame := navigation(vh, "/posts/value", nil)
	reads := `[["uiResourceTest.how",["value"]]]`

	frameDoc := postView(vh, "/posts/value", reads, frame, "", nil)
	if body := frameDoc.Body.String(); frameDoc.Code != http.StatusOK || frameDoc.Header().Get(viewHeader) != "1" || !strings.Contains(body, `"arrived"`) || strings.Contains(body, "rotated") {
		t.Errorf("without the call: %d %v\n%s", frameDoc.Code, frameDoc.Header(), body)
	}

	want, _ := navigation(vh, "/posts/value", askFor("page"))
	noFrame := postView(vh, "/posts/value", reads, "", "", nil)
	pages, runs := viewPageRuns.Load(), resourceRuns.Load()
	got := postView(vh, "/posts/value", reads, frame, "", askFor("page"))
	if !samePage(got, want) || !strings.Contains(got.Body.String(), "<p>rotated</p>") {
		t.Errorf("with the call: %d %v\n%s\nthe GET navigation: %d\n%s", got.Code, got.Header(), got.Body, want.Code, want.Body)
	}
	if g, n := got.Header().Clone(), noFrame.Header().Clone(); g.Get(pageHeader) != currentBuild() || len(g) != len(n) || g.Get("Content-Type") != n.Get("Content-Type") || g.Get("Cache-Control") != n.Get("Cache-Control") {
		t.Errorf("headers %v, the fallback's %v", g, n)
	}
	if p, r := viewPageRuns.Load()-pages, resourceRuns.Load()-runs; p != 1 || r != 1 {
		t.Errorf("page function %d, reads %d runs, want 1 each (the page's own)", p, r)
	}
}

// AnswerWithPage does nothing but for a view navigation, from its page's
// chain: a GET navigation, a page data request without navigation and the
// resource's endpoint answer as without it, and from a resource's chain,
// which runs once the page's chain ran, the view navigation is answered
// with its frame document.
func TestAnswerWithPageElsewhere(t *testing.T) {
	vh := viewNavHandler(t, withResourceChain(t, "uiResourceTest.how", rotating))
	_, frame := navigation(vh, "/posts/value", nil)
	reads := `[["uiResourceTest.how",["value"]]]`

	if got, _ := navigation(vh, "/posts/value", askFor("page")); !strings.Contains(got.Body.String(), "<p>rotated</p>") {
		t.Errorf("GET navigation: %d\n%s", got.Code, got.Body)
	}
	plain, asked := postData(vh, "/posts/value", reads, nil), postData(vh, "/posts/value", reads, askFor("page"))
	if asked.Code != http.StatusOK || asked.Body.String() != plain.Body.String() || !strings.Contains(asked.Body.String(), `"arrived"`) {
		t.Errorf("page data request: %d %s, without the call %s", asked.Code, asked.Body, plain.Body)
	}
	plain, asked = postResource("uiResourceTest.how", `[["value"]]`, nil), postResource("uiResourceTest.how", `[["value"]]`, askFor("page"))
	if asked.Code != http.StatusOK || asked.Body.String() != plain.Body.String() {
		t.Errorf("resource endpoint: %d %s, without the call %s", asked.Code, asked.Body, plain.Body)
	}
	if got := postView(vh, "/posts/value", reads, frame, "", askFor("resource")); got.Code != http.StatusOK || got.Header().Get(viewHeader) != "1" {
		t.Errorf("from a resource's chain: %d %v\n%s", got.Code, got.Header(), got.Body)
	}
}

// Every request that is ahead of a navigation, or is not, with the answers
// of IsDataRequest, IsViewNavigation, IsNavigation and IsPrefetch (d, v, n
// and p) on the page's chain. The runtime's prefetch of a page, its
// development check of a view navigation included, is a GET with
// X-Templstack-Navigate and X-Templstack-Prefetch: a navigation too; the
// prefetch header alone is a prefetch still. A page the browser renders is
// fetched ahead by its view navigation's request, a POST marked with
// X-Templstack-Prefetch: a prefetch; no other POST is one. The browser's
// own prefetch is a document load with Sec-Purpose; Purpose, the older
// name, is not read.
func TestIsPrefetch(t *testing.T) {
	var seen []string
	record := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			mark := func(yes bool, c string) string {
				if yes {
					return c
				}
				return "-"
			}
			seen = append(seen, mark(IsDataRequest(r), "d")+mark(IsViewNavigation(r), "v")+mark(IsNavigation(r), "n")+mark(IsPrefetch(r), "p"))
			next.ServeHTTP(rw, r)
		})
	}
	vh := viewNavHandler(t, withResourceChain(t, "uiResourceTest.how", record))
	_, frame := navigation(vh, "/posts/3", nil)
	headers := func(method string, kv ...string) func(r *http.Request) {
		return func(r *http.Request) {
			r.Method = method
			for i := 0; i < len(kv); i += 2 {
				r.Header.Set(kv[i], kv[i+1])
			}
		}
	}
	get := func(kv ...string) func(r *http.Request) { return headers(http.MethodGet, kv...) }
	reads := `[["uiResourceTest.how",["3"]]]`
	for _, c := range []struct {
		name string
		edit func(r *http.Request)
		want string
	}{
		{"document load", get(), "----"},
		{"GET navigation", get(navigateHeader, "1"), "--n-"},
		{"runtime prefetch", get(navigateHeader, "1", prefetchHeader, "1"), "--np"},
		{"runtime prefetch, HEAD", headers(http.MethodHead, navigateHeader, "1", prefetchHeader, "1"), "--np"},
		{"prefetch header 0", get(navigateHeader, "1", prefetchHeader, "0"), "--n-"},
		{"prefetch header alone", get(prefetchHeader, "1"), "---p"},
		{"browser prefetch", get("Sec-Purpose", "prefetch"), "---p"},
		{"browser prefetch, HEAD", headers(http.MethodHead, "Sec-Purpose", "prefetch"), "---p"},
		{"browser prerender", get("Sec-Purpose", "prefetch;prerender"), "---p"},
		{"browser prefetch of a navigation", get(navigateHeader, "1", "Sec-Purpose", "prefetch"), "--np"},
		{"another purpose", get("Sec-Purpose", "preview"), "----"},
		{"the older Purpose", get("Purpose", "prefetch"), "----"},
	} {
		seen = nil
		if rw := getPage(vh, "/posts/3", c.edit); rw.Code != http.StatusOK || len(seen) != 1 || seen[0] != c.want {
			t.Errorf("%s: %d %v, want %s", c.name, rw.Code, seen, c.want)
		}
	}
	// The POSTs: a view navigation, as the runtime sends it on a click and,
	// marked X-Templstack-Prefetch, ahead of one; Sec-Purpose, which no
	// browser sends on a POST, does not count.
	for _, c := range []struct {
		name string
		edit func(r *http.Request)
		want string
	}{
		{"view navigation", nil, "dv--"},
		{"view navigation fetched ahead", headers(http.MethodPost, prefetchHeader, "1"), "dv-p"},
		{"view navigation, prefetch header 0", headers(http.MethodPost, prefetchHeader, "0"), "dv--"},
		{"view navigation with Sec-Purpose", headers(http.MethodPost, "Sec-Purpose", "prefetch"), "dv--"},
	} {
		seen = nil
		if rw := postView(vh, "/posts/3", reads, frame, "", c.edit); rw.Code != http.StatusOK || len(seen) < 1 || seen[0] != c.want {
			t.Errorf("%s: %d %v, want %s first", c.name, rw.Code, seen, c.want)
		}
	}
	// A page data request alone marked as one is a prefetch too; a POST of
	// the application's, which no prefetch sends, never is.
	seen = nil
	if rw := postData(vh, "/posts/3", reads, headers(http.MethodPost, prefetchHeader, "1")); rw.Code != http.StatusOK || len(seen) < 1 || seen[0] != "d--p" {
		t.Errorf("page data request fetched ahead: %d %v, want d--p first", rw.Code, seen)
	}
	seen = nil
	application := func(r *http.Request) {
		r.Header.Del(dataHeader)
		r.Header.Set(navigateHeader, "1")
		r.Header.Set(prefetchHeader, "1")
	}
	if postData(vh, "/posts/3", reads, application); len(seen) != 1 || seen[0] != "----" {
		t.Errorf("an application's POST with the runtime's headers: %v, want ----", seen)
	}
}
