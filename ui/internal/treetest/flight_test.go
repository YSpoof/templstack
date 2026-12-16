package treetest_test

import (
	"net/http"
	"strings"
	"testing"
)

// Scenario "Shard of another tree": lan.flight declares lan's list and
// web's admin.stats and refreshes both; its answer carries the render of
// lan's only, and names lan's only.
func TestSingleFlightOtherTree(t *testing.T) {
	const instance = `"request":{"instance":"1","args":[],"signals":{}}`
	body := `{"args":[],"shards":[{"name":"lan.list",` + instance + `},{"name":"admin.stats",` + instance + `}]}`
	rw := send(lanH, http.MethodPost, "/_templstack/call/lan.flight", "application/json", body, runtimeRequest)
	got := rw.Body.String()
	if rw.Code != http.StatusOK || !strings.HasPrefix(got, `{"result":["t",""],"shards":[{"name":"lan.list","instance":"1","html":"list",`) || strings.Contains(got, "admin.stats") ||
		rw.Header().Get("X-Templstack-Refresh") != "lan.list" {
		t.Errorf("%d %q %v", rw.Code, rw.Body, rw.Header())
	}
}
