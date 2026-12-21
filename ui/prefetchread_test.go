package ui

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

// A page data request the runtime sends ahead of a navigation runs each
// read behind its resource's middleware with IsPrefetch true there too, as
// on the page's chain, so a side effect skipped for a prefetch is skipped
// on both. The click's own data request is no prefetch on either chain,
// and neither is a request to the resource's endpoint with the header: no
// prefetch sends one.
func TestIsPrefetchInResourceChain(t *testing.T) {
	var seen []bool
	record := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			seen = append(seen, IsPrefetch(r))
			next.ServeHTTP(rw, r)
		})
	}
	vh := viewNavHandler(t, withResourceChain(t, "uiResourceTest.how", record))
	_, frame := navigation(vh, "/posts/3", nil)
	reads := `[["uiResourceTest.how",["3"]]]`
	ahead := func(r *http.Request) { r.Header.Set(prefetchHeader, "1") }
	for _, c := range []struct {
		name string
		send func() *httptest.ResponseRecorder
		want []bool // the page's chain, then the resource's
	}{
		{"data request fetched ahead", func() *httptest.ResponseRecorder { return postData(vh, "/posts/3", reads, ahead) }, []bool{true, true}},
		{"data request of the click", func() *httptest.ResponseRecorder { return postData(vh, "/posts/3", reads, nil) }, []bool{false, false}},
		{"view navigation fetched ahead", func() *httptest.ResponseRecorder { return postView(vh, "/posts/3", reads, frame, "", ahead) }, []bool{true, true}},
		{"view navigation of the click", func() *httptest.ResponseRecorder { return postView(vh, "/posts/3", reads, frame, "", nil) }, []bool{false, false}},
		{"resource endpoint with the header", func() *httptest.ResponseRecorder {
			return postResource("uiResourceTest.how", `[["3"]]`, ahead)
		}, []bool{false}},
	} {
		seen = nil
		if rw := c.send(); rw.Code != http.StatusOK || !slices.Equal(seen, c.want) {
			t.Errorf("%s: %d %v, want %v", c.name, rw.Code, seen, c.want)
		}
	}
}
