//go:build e2e

package main

import (
	_ "embed"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/yspoof/templstack/ui"
)

//go:embed testdata/newsletterDriver.js
var newsletterDriver string

// TestNewsletterInTheBrowser drives the choice that must be made (a *bool
// select) in headless Chrome while views navigate: the placeholder sent
// fails in place at the field and the select still shows "Choose…"; the same
// submission as a document gives the server's page with the same. The failed
// submission belongs to that page: after a navigation away and back the
// page's view renders no error and "Choose…", with the select and error
// markup of the server's GET of the page. "no" then signs up, and the
// welcome names it. A view rendering the page with the failed submission is
// TestPagesCoherence's (internal/coherence/pages, POST /choices with News
// empty): no action of the visitor renders this page's view while one shows.
func TestNewsletterInTheBrowser(t *testing.T) {
	ui.ServerNavigation(false)
	t.Cleanup(func() { ui.ServerNavigation(true) })
	results := make(chan []byte, 1)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /e2e/driver.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		w.Write([]byte(newsletterDriver))
	})
	mux.HandleFunc("POST /e2e/result", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		select {
		case results <- body:
		default:
		}
	})
	mux.Handle("/", withDriver(Handler()))
	srv := httptest.NewServer(mux)
	defer srv.Close()
	defer srv.CloseClientConnections()

	seen := runChrome(t, srv.URL+"/", results)
	shown := map[string]any{"error": "choose yes or no", "value": "", "label": "Choose…"}
	want := map[string]any{
		"ready":   true,
		"inPlace": shown,
		"server":  shown,
		"render":  "browser",
		"view":    map[string]any{"error": "", "value": "", "label": "Choose…"},
		// The markup of the select and of the error element, as the server
		// writes it for a GET of the page.
		"sameMarkup": true,
		"chosen":     map[string]any{"url": "/", "flash": "Welcome, ann! Newsletter: no"},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v\nwant %v", seen, want)
	}
}
