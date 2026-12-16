package codetest_test

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/internal/codetest/gate"
	"github.com/yspoof/templstack/ui/internal/codetest/gate/parts"
)

var gateH = gate.Handler()

func gateGet(target string) *httptest.ResponseRecorder {
	rw := httptest.NewRecorder()
	gateH.ServeHTTP(rw, httptest.NewRequest(http.MethodGet, target, nil))
	return rw
}

// A tree with middleware at its root, a gate that sends every request
// outside the framework's path to /setup: every package is in the root's
// group, helpers below the root included, exprs.js holds none of it, and the
// page the gate lets through loads its code, whose address is under the
// framework's path.
func TestRootGate(t *testing.T) {
	if rw := gateGet("/"); rw.Code != http.StatusSeeOther || rw.Header().Get("Location") != "/setup" {
		t.Fatalf("/: %d %v, want the gate's 303", rw.Code, rw.Header())
	}
	sum := sha256.Sum256([]byte(gate.Path))
	module := "code-" + hex.EncodeToString(sum[:12]) + ".js"
	page := gateGet("/setup")
	body := page.Body.String()
	if got := tableCode(t, body); page.Code != 200 || !slices.Equal(got, []string{module}) {
		t.Fatalf("/setup: %d, loads %v, want [%s]", page.Code, got, module)
	}
	if !strings.Contains(body, `<link rel="modulepreload" href="`+runtimeDir()+module+`">`) || !strings.HasPrefix(runtimeDir(), "/_templstack/") {
		t.Errorf("/setup preloads no %s under /_templstack/: %s", module, body)
	}
	code := gateGet(runtimeDir() + module)
	if code.Code != 200 || !strings.Contains(code.Body.String(), gate.Constant) || !strings.Contains(code.Body.String(), parts.Constant) {
		t.Errorf("module: %d %q", code.Code, code.Body)
	}
	if exprs := gateGet(runtimeDir() + "exprs.js").Body.String(); exprs != "import * as $ from \"./expr.js\";\nexport default {};\n" {
		t.Errorf("exprs.js: %q", exprs)
	}
}
