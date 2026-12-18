//go:build e2e

package main

import (
	_ "embed"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yspoof/templstack/ui"
)

//go:embed testdata/joinDriver.js
var joinDriver string

// TestJoinRenderedByTheBrowser drives /join in headless Chrome while views
// navigate: a navigation to it renders the page from its view, its form
// written by the browser (b.formAttrs, b.formField, b.errorFor), whose
// module, formRender.js, loads once; a submission
// with errors shows them in place, with the aria attributes of join.Field;
// a valid one redirects with its flash.
func TestJoinRenderedByTheBrowser(t *testing.T) {
	ui.ServerNavigation(false)
	t.Cleanup(func() { ui.ServerNavigation(true) })
	results := make(chan []byte, 1)
	var formModules atomic.Int64
	mux := http.NewServeMux()
	mux.HandleFunc("GET /e2e/driver.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(joinDriver))
	})
	mux.HandleFunc("POST /e2e/result", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		select {
		case results <- body:
		default:
		}
	})
	mux.HandleFunc("GET /e2e/modules", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, formModules.Load()) })
	h := Handler()
	mux.Handle("/", withDriver(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/formRender.js") {
			formModules.Add(1)
		}
		h.ServeHTTP(w, r)
	})))
	srv := httptest.NewServer(mux)
	defer srv.Close()
	defer srv.CloseClientConnections()

	seen := runChrome(t, srv.URL+"/", results)
	want := map[string]any{
		"ready": true, "navigates": true, "viewLoaded": true,
		// / has a form view too, so the form module loads with the first page.
		"modulesOnFirst": 1.0,
		"warmUp":         "server", "back": "server", "join": "browser",
		"form":          map[string]any{"action": "/join?_form=forms.join", "marker": true, "name": "Name"},
		"modulesOnJoin": 1.0,
		"failed": map[string]any{
			"name": "is required", "terms": "must be accepted", "invalid": "true", "described": "ts:forms.join:Name", "url": "/join",
		},
		"joined": map[string]any{"url": "/", "flash": "Joined, ann!"},
		// The layout shows the flash of the redirect: its markup differs from
		// the next page's frame, so the next navigation goes through the server.
		"again":        "server",
		"modulesAtEnd": 1.0,
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v\nwant %v", seen, want)
	}
}
