package codetest_test

import (
	"encoding/json/v2"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/codetest/site"
)

// ruleMessage is the log line of a render that uses the code of the
// package pkg, below the root, whose group is the directory group, outside
// its middleware.
func ruleMessage(file, group string) string {
	return "ui: the expressions of " + site.Path + "/" + file + " are behind the middleware of " + site.Path + "/" + group +
		", which did not run for this request: move the component to a package outside that middleware, or render it only behind it"
}

func TestGuardedCodeNeedsItsMiddleware(t *testing.T) {
	cases := []struct {
		target, user string
		status       int
		message      string
	}{
		{"/leak/root", "", 200, ""},
		{"/leak/admin", "admin", 500, ruleMessage("account/admin/admin.go", "account/admin")},
		{"/leak/account", "bob", 500, ruleMessage("account/account.go", "account")},
		{"/leak/users", "bob", 500, ruleMessage("account/users/users.go", "account")},
		// A deeper page of the same group.
		{"/account/users/leak/account", "bob", 200, ""},
		{"/account/users/leak/admin", "admin", 500, ruleMessage("account/admin/admin.go", "account/admin")},
		// Another section.
		{"/staff/leak/admin", "staff", 500, ruleMessage("account/admin/admin.go", "account/admin")},
		{"/staff/leak/users", "staff", 500, ruleMessage("account/users/users.go", "account")},
		{"/account/admin", "admin", 200, ""},
	}
	for _, c := range cases {
		log := len(logs.String())
		rw := get(c.target, as(c.user))
		if rw.Code != c.status {
			t.Errorf("%s as %q: %d, want %d", c.target, c.user, rw.Code, c.status)
		}
		if c.message != "" && !strings.Contains(strings.ReplaceAll(logs.String()[log:], `\"`, `"`), c.message) {
			t.Errorf("%s: log %q lacks %q", c.target, logs.String()[log:], c.message)
		}
	}
}

// A block's function is an entry of its file's table: a block of a guarded
// package rendered outside its chain is the render failure of guarded code;
// behind the chain the page names the group's module, which holds it.
func TestGuardedBlockNeedsItsMiddleware(t *testing.T) {
	log := len(logs.String())
	if rw := get("/leak/accountBlock", as("bob")); rw.Code != 500 || strings.Contains(rw.Body.String(), "ts%") {
		t.Errorf("outside the chain: %d %q", rw.Code, rw.Body)
	}
	if want := ruleMessage("account/block.go", "account"); !strings.Contains(strings.ReplaceAll(logs.String()[log:], `\"`, `"`), want) {
		t.Errorf("log %q lacks %q", logs.String()[log:], want)
	}
	rw := get("/account/users/leak/accountBlock", as("bob"))
	if rw.Code != 200 || !strings.Contains(rw.Body.String(), "<!--ts% ") {
		t.Fatalf("behind the chain: %d %q", rw.Code, rw.Body)
	}
	if got := tableCode(t, rw.Body.String()); !slices.Equal(got, []string{moduleOf("account")}) {
		t.Errorf("the page names %v, want account's module", got)
	}
}

// A page that a middleware renders to refuse has passed the middleware
// before it: it may use their code, not its own directory's.
func TestRefusalPageUsesTheCodeAbove(t *testing.T) {
	rw := get("/account/admin", as("bob"))
	if rw.Code != 200 || !strings.Contains(rw.Body.String(), ">account<") {
		t.Errorf("refusal page: %d %q", rw.Code, rw.Body)
	}
	if got := tableCode(t, rw.Body.String()); !slices.Equal(got, []string{moduleOf("account")}) {
		t.Errorf("refusal page loads %v, want account's module", got)
	}
	log := len(logs.String())
	own := func(r *http.Request) { r.Header.Set("X-Refusal", "own") }
	if rw := get("/account/admin", as("bob"), own); rw.Code != 500 || strings.Contains(rw.Body.String(), "admin") {
		t.Errorf("refusal page with its own directory's code: %d %q", rw.Code, rw.Body)
	}
	if !strings.Contains(strings.ReplaceAll(logs.String()[log:], `\"`, `"`), ruleMessage("account/admin/admin.go", "account/admin")) {
		t.Errorf("log: %q", logs.String()[log:])
	}
}

// tableComment matches the signal table of a page or answer: its JSON.
var tableComment = regexp.MustCompile(`<!--ts= \S+ (\{.*?\})-->`)

// tableCode returns the code modules the table of the answer body names.
func tableCode(t *testing.T, body string) []string {
	t.Helper()
	m := tableComment.FindAllStringSubmatch(body, -1)
	if len(m) == 0 {
		return nil
	}
	var table struct {
		M []string `json:"m"`
	}
	if err := json.Unmarshal([]byte(m[len(m)-1][1]), &table); err != nil {
		t.Fatalf("table %s: %v", m[len(m)-1][1], err)
	}
	return table.M
}

func TestAnswersNameTheirCode(t *testing.T) {
	both := []string{moduleOf("account"), moduleOf("account/admin")}
	slices.Sort(both)
	for _, c := range []struct {
		target, user string
		want         []string
	}{
		{"/", "", nil},
		{"/account/admin", "admin", both},
		// A table that names only modules.
		{"/account/users", "bob", []string{moduleOf("account")}},
		{"/staff", "staff", []string{moduleOf("staff")}},
	} {
		rw := get(c.target, as(c.user))
		if got := tableCode(t, rw.Body.String()); !slices.Equal(got, c.want) {
			t.Errorf("%s: table names %v, want %v", c.target, got, c.want)
		}
	}
	shard := fetch(http.MethodPost, "/_templstack/shard/account.panel", as("bob"), func(r *http.Request) {
		r.Header.Set("X-Templstack-Request", "1")
		r.Header.Set("Content-Type", "application/json")
	}, withBody(`{"instance": "1", "args": [], "signals": {}}`))
	if got := tableCode(t, shard.Body.String()); shard.Code != 200 || !slices.Equal(got, []string{moduleOf("account")}) {
		t.Errorf("shard answer: %d %q names %v", shard.Code, shard.Body, got)
	}
}

func TestPreloadOfAPagesCode(t *testing.T) {
	nonce := func(r *http.Request) { *r = *r.WithContext(templ.WithNonce(r.Context(), "n0nce")) }
	body := get("/account/admin", as("admin"), nonce).Body.String()
	head, _, _ := strings.Cut(body, "</head>")
	links, script, _ := strings.Cut(head, `<script type="module"`)
	if script == "" {
		t.Fatalf("no script element: %s", head)
	}
	for _, dir := range []string{"account", "account/admin"} {
		if link := `<link rel="modulepreload" href="` + moduleURL(dir) + `" nonce="n0nce">`; !strings.Contains(links, link) {
			t.Errorf("head lacks %s before the script element: %s", link, head)
		}
	}
	navigate := func(r *http.Request) { r.Header.Set("X-Templstack-Navigate", "1") }
	answer := get("/account/admin", as("admin"), navigate).Body.String()
	if strings.Contains(answer, "modulepreload") || len(tableCode(t, answer)) != 2 {
		t.Errorf("navigation answer: %s", answer)
	}
	if plain := get("/").Body.String(); strings.Contains(plain, "code-") {
		t.Errorf("public page names code: %s", plain)
	}
	if a, b := headDigest(t, get("/").Body.String()), headDigest(t, get("/account/admin", as("admin")).Body.String()); a != b {
		t.Errorf("head digests %s and %s differ", a, b)
	}
}

var headAttribute = regexp.MustCompile(`data-templstack-head="([^"]*)"`)

func headDigest(t *testing.T, body string) string {
	t.Helper()
	m := headAttribute.FindStringSubmatch(body)
	if m == nil || m[1] == "" {
		t.Fatalf("no head digest: %s", body)
	}
	return m[1]
}
