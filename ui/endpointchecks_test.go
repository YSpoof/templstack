package ui

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Every endpoint of the browser runtime refuses alike, before any function
// of the application runs: a resource, a procedure, a shard, a stream, the
// live connection, an update of its names and a detach each answer 405 to
// every method but POST, 403 without X-Templstack-Request: 1, from another
// site (a sibling site included) or another origin, 415 to a body that is
// not JSON and 412 to a page of another build, all Cache-Control: no-store.
func TestEveryEndpointRefusesAlike(t *testing.T) {
	bodies := map[string]string{
		resourcePath + "uiResourceTest.how": `[["a"]]`,
		callPath + "uiCallTest.count":       `["1"]`,
		shardPath + "uiDigestTest.list":     `{"instance":"1","args":[],"signals":{}}`,
		streamPath + "uiStreamTest.refresh": `[]`,
		livePath:                            `{"shards":{"x":1}}`,
		namesPath:                           `{"conn":"AAAAAAAAAAAAAAAAAAAAAA","token":"AAAAAAAAAAAAAAAAAAAAAA","shards":{}}`,
		detachPath:                          `{"conn":"x","streams":[1]}`,
	}
	refusals := map[string]struct {
		edit func(r *http.Request)
		want int
	}{
		"GET":         {func(r *http.Request) { r.Method = http.MethodGet }, http.StatusMethodNotAllowed},
		"HEAD":        {func(r *http.Request) { r.Method = http.MethodHead }, http.StatusMethodNotAllowed},
		"PUT":         {func(r *http.Request) { r.Method = http.MethodPut }, http.StatusMethodNotAllowed},
		"OPTIONS":     {func(r *http.Request) { r.Method = http.MethodOptions }, http.StatusMethodNotAllowed},
		"no header":   {func(r *http.Request) { r.Header.Del(requestHeader) }, http.StatusForbidden},
		"header 0":    {func(r *http.Request) { r.Header.Set(requestHeader, "0") }, http.StatusForbidden},
		"cross-site":  {func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, http.StatusForbidden},
		"same-site":   {func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "same-site") }, http.StatusForbidden},
		"origin":      {func(r *http.Request) { r.Header.Del("Sec-Fetch-Site"); r.Header.Set("Origin", "https://evil.example") }, http.StatusForbidden},
		"a form":      {func(r *http.Request) { r.Header.Set("Content-Type", "application/x-www-form-urlencoded") }, http.StatusUnsupportedMediaType},
		"text":        {func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, http.StatusUnsupportedMediaType},
		"other build": {func(r *http.Request) { r.Header.Set(pageHeader, "another") }, http.StatusPreconditionFailed},
	}
	resources, calls, conns := resourceRuns.Load(), callRuns.Load(), liveConns()
	for path, body := range bodies {
		for what, c := range refusals {
			r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set(requestHeader, "1")
			r.Header.Set("Sec-Fetch-Site", "same-origin")
			c.edit(r)
			rw := httptest.NewRecorder()
			Assets().ServeHTTP(rw, r)
			if rw.Code != c.want || rw.Header().Get("Cache-Control") != "no-store" {
				t.Errorf("%s, %s: %d %v, want %d", path, what, rw.Code, rw.Header(), c.want)
			}
		}
	}
	if resourceRuns.Load() != resources || callRuns.Load() != calls || liveConns() != conns {
		t.Error("a function ran, or a live connection was counted, for a refused request")
	}
}

// liveConns returns how many live connections the hub counts.
func liveConns() int {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	return hub.conns
}
