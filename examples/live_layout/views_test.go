package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	internalrender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/uitest"
)

// TestViewOnlyInDevelopment: /plain has a view; in development its page
// carries member v naming the view's module, which answers; in production
// the page carries nothing of it and the module answers 404.
func TestViewOnlyInDevelopment(t *testing.T) {
	c := uitest.New(t, Handler())
	if !c.HasView("/plain") {
		t.Fatal("/plain has no view: templstack generate -explain says why")
	}
	dev, module, served := inDevelopment(t, c, "/plain")
	if !strings.Contains(dev, `"v":`) || served != http.StatusOK {
		t.Fatalf("development: v %v, %s answers %d", strings.Contains(dev, `"v":`), module, served)
	}
	page := c.Get("/plain")
	if strings.Contains(page.Body, `"v":`) || strings.Contains(page.Body, "view-") || strings.Contains(page.Body, "view\\u002d") {
		t.Errorf("production: the page carries its view:\n%s", page.Body)
	}
	if s := c.Get(module).Status; s != http.StatusNotFound {
		t.Errorf("production: %s answers %d", module, s)
	}
}

// inDevelopment returns, in development mode, the page at path, the
// address of the view module its table names and that module's status.
func inDevelopment(t *testing.T, c *uitest.Client, path string) (page, module string, status int) {
	t.Helper()
	defer internalrender.SwitchDev(true)()
	page = c.Get(path).Body
	// The table escapes the hyphen of the module's name.
	id := regexp.MustCompile(`view(?:-|\\u002d)([0-9a-f]{24})\.js`).FindStringSubmatch(page)
	if id == nil {
		t.Fatalf("development: no view module in\n%s", page)
	}
	module = regexp.MustCompile(`/_templstack/runtime-[0-9a-f]+/`).FindString(page) + "view-" + id[1] + ".js"
	return page, module, c.Get(module).Status
}
