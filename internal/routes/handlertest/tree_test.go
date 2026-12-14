package handlertest_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/realattach"
	"github.com/yspoof/templstack/internal/routes/testdata/golden/reallan"
	"github.com/yspoof/templstack/ui"
)

// fixture is declared at package level of handlertest_test, which is below
// no root: it belongs to no tree.
var fixture = ui.NewProc0("handlertest.fixture", func(*ui.Cx) string { return "fixture" })

// The generated handlers of two golden trees, served at once on two
// servers: realattach attaches realfeature and imports reallib; reallan
// imports realmisc without the directive, as realattach would without its
// directive.
func TestTreesOnTwoServers(t *testing.T) {
	attach, lan := httptest.NewServer(realattach.Handler()), httptest.NewServer(reallan.Handler())
	defer attach.Close()
	defer lan.Close()
	do := func(server *httptest.Server, method, path, contentType, body string) (int, string) {
		t.Helper()
		r, err := http.NewRequest(method, server.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if contentType != "" {
			r.Header.Set("Content-Type", contentType)
		}
		r.Header.Set("X-Templstack-Request", "1")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		res, err := server.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, string(b)
	}
	call := func(server *httptest.Server, kind, name, body string) int {
		status, _ := do(server, "POST", "/_templstack/"+kind+"/"+name, "application/json", body)
		return status
	}
	const shardBody = `{"instance": "1", "args": [], "signals": {}}`
	for _, c := range []struct {
		what       string
		server     *httptest.Server
		kind, name string
		body       string
		want       int
	}{
		{"own procedure", attach, "call", "realattach.ping", "[]", 200},
		{"own shard", attach, "shard", "realattach.clock", shardBody, 200},
		{"own stream", attach, "stream", "realattach.feed", "[]", 200},
		{"attached procedure", attach, "call", "realfeature.ping", "[]", 200},
		{"attached shard", attach, "shard", "realfeature.list", shardBody, 200},
		{"other tree's procedure", lan, "call", "realattach.ping", "[]", 404},
		{"other tree's shard", lan, "shard", "realattach.clock", shardBody, 404},
		{"other tree's stream", lan, "stream", "realattach.feed", "[]", 404},
		{"package attached by the other tree", lan, "call", "realfeature.ping", "[]", 404},
		{"own procedure of lan", lan, "call", "reallan.open", "[]", 200},
		{"other tree's procedure on attach", attach, "call", "reallan.open", "[]", 404},
		{"imported without the directive", lan, "call", "realmisc.ping", "[]", 404},
		{"no directive, on the other tree", attach, "call", "realmisc.ping", "[]", 404},
		{"fixture of handlertest_test", attach, "call", "handlertest.fixture", "[]", 404},
		{"fixture of handlertest_test on lan", lan, "call", "handlertest.fixture", "[]", 404},
	} {
		if got := call(c.server, c.kind, c.name, c.body); got != c.want {
			t.Errorf("%s: %s %s: %d, want %d", c.what, c.kind, c.name, got, c.want)
		}
	}
	form := url.Values{"Text": {"x"}}.Encode()
	if status, _ := do(attach, "POST", "/?_form=realattach.note", "application/x-www-form-urlencoded", form); status != 204 {
		t.Errorf("own form: %d, want 204", status)
	}
	if status, _ := do(lan, "POST", "/x?_form=realattach.note", "application/x-www-form-urlencoded", form); status != 404 {
		t.Errorf("other tree's form: %d, want 404", status)
	}
	if status, body := do(attach, "GET", "/", "", ""); status != 200 || !strings.Contains(body, "card") {
		t.Errorf("page of attach: %d %q", status, body)
	}
	if status, _ := do(lan, "GET", "/", "", ""); status != 404 {
		t.Errorf("page of attach on lan: %d, want 404", status)
	}
	if _, body := do(attach, "GET", "/_templstack/pages.js", "", ""); body != "export default [\"/\"];\n" {
		t.Errorf("pages.js of attach: %q", body)
	}
	if _, body := do(lan, "GET", "/_templstack/pages.js", "", ""); strings.Contains(body, `"/"`) {
		t.Errorf("pages.js of lan: %q, holds attach's page", body)
	}
	if _, body := do(attach, "GET", "/_templstack/exprs.js", "", ""); !strings.Contains(body, `"c1c1"`) {
		t.Errorf("exprs.js of attach lacks the library it imports: %q", body)
	}
	if _, body := do(lan, "GET", "/_templstack/exprs.js", "", ""); strings.Contains(body, `"c1c1"`) {
		t.Errorf("exprs.js of lan holds a library only attach imports: %q", body)
	}
	_ = fixture
}
