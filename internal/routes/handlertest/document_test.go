package handlertest_test

import (
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/realdoc"
)

// A page without a layout renders its page region in the framework's
// default document; a csr=false one writes no browser runtime there; a page
// that writes the document itself fails, and the error page, in the default
// document too, answers.
func TestDocument(t *testing.T) {
	const head = `<!DOCTYPE html><html lang="en-US"><head><meta charset="utf-8">`
	h := realdoc.Handler()
	home := request(h, "GET", "/")
	if body := home.Body.String(); home.Code != 200 || !strings.HasPrefix(body, head) || !strings.Contains(body, "<p>home</p>") || !strings.Contains(body, "<script") {
		t.Errorf("GET /: %d\n%s", home.Code, body)
	}
	print := request(h, "GET", "/print")
	if body := print.Body.String(); print.Code != 200 || !strings.HasPrefix(body, head) || !strings.Contains(body, "<p>print</p>") ||
		strings.Contains(body, "<script") || strings.Contains(body, "modulepreload") {
		t.Errorf("GET /print, csr=false: %d\n%s", print.Code, body)
	}
	shell := request(h, "GET", "/shell")
	if body := shell.Body.String(); shell.Code != 500 || !strings.HasPrefix(body, head) || !strings.Contains(body, "<p>oops 500</p>") || strings.Count(body, "<!DOCTYPE") != 1 {
		t.Errorf("GET /shell, a page that writes the document: %d\n%s", shell.Code, body)
	}
}
