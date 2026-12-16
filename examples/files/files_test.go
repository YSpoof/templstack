package main

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/examples/files/assets"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest"
)

const immutable = "public, max-age=31536000, immutable"

// addresses returns the addresses of the set's files the page writes.
func addresses(t *testing.T, c *uitest.Client) map[string]string {
	t.Helper()
	page := c.Get("/")
	found := map[string]string{}
	for _, m := range regexp.MustCompile(`(?:href|src)="(/static/[0-9a-f]{24}/([a-z.]+))"`).FindAllStringSubmatch(page.Body, -1) {
		found[m[2]] = m[1]
	}
	if page.Status != http.StatusOK || len(found) != 3 {
		t.Fatalf("status %d, addresses %v in:\n%s", page.Status, found, page.Body)
	}
	return found
}

// TestAddresses: the page's addresses carry the set's hash and are cached
// for a year; the plain address is revalidated.
func TestAddresses(t *testing.T) {
	c := uitest.New(t, app())
	for name, address := range addresses(t, c) {
		response := c.Get(address)
		if response.Status != http.StatusOK || response.Header.Get("Cache-Control") != immutable || response.Header.Get("ETag") == "" {
			t.Errorf("%s: status %d, header %v", address, response.Status, response.Header)
		}
		if plain := c.Get("/static/" + name); plain.Status != http.StatusOK || plain.Header.Get("Cache-Control") != "no-cache" || plain.Body != response.Body {
			t.Errorf("/static/%s: status %d, header %v", name, plain.Status, plain.Header)
		}
	}
	if response := c.Get("/static/" + strings.Repeat("0", 24) + "/app.js"); response.Status != http.StatusNotFound || response.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("another hash: status %d, header %v", response.Status, response.Header)
	}
}

// TestRelativeAddresses: the module's import and the stylesheet's url(...)
// resolve in the hashed directory, to files cached for a year.
func TestRelativeAddresses(t *testing.T) {
	c := uitest.New(t, app())
	found := addresses(t, c)
	for _, ref := range []struct{ from, to, contentType, holds string }{
		{found["app.js"], "./util.js", "text/javascript; charset=utf-8", "export const greeting"},
		{found["app.css"], "logo.png", "image/png", "PNG"},
	} {
		base, _ := url.Parse(ref.from)
		target := base.ResolveReference(&url.URL{Path: ref.to}).String()
		response := c.Get(target)
		dir := ref.from[:strings.LastIndex(ref.from, "/")+1]
		if !strings.HasPrefix(target, dir) || response.Status != http.StatusOK ||
			response.Header.Get("Cache-Control") != immutable || response.Header.Get("Content-Type") != ref.contentType || !strings.Contains(response.Body, ref.holds) {
			t.Errorf("%s from %s: %s, status %d, header %v", ref.to, ref.from, target, response.Status, response.Header)
		}
	}
}

// TestPublicFiles: a fingerprinted address is a valid entry of the service
// worker's PublicFiles, and its build module lists it.
func TestPublicFiles(t *testing.T) {
	logo := assets.Static.URL("logo.png")
	handler := ServiceWorker(app(), ui.Worker{PublicFiles: []string{logo}})
	if build := uitest.New(t, handler).Get("/_templstack/serviceWorkerBuild.js").Body; !strings.Contains(build, `export const publicFiles = ["`+logo+`"];`) {
		t.Errorf("the build module lacks %s:\n%s", logo, build)
	}
}
