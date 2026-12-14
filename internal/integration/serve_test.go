package integration

import (
	"net/http"
	"os"
	"testing"
	"time"
)

// TestServe serves the application on INTEGRATION_ADDR, for trying it by
// hand, until the test is interrupted; without the variable it is skipped:
//
//	INTEGRATION_ADDR=127.0.0.1:8090 PKGS=./internal/integration/... scripts/test.sh -run TestServe -timeout 0
func TestServe(t *testing.T) {
	addr := os.Getenv("INTEGRATION_ADDR")
	if addr == "" {
		t.Skip("set INTEGRATION_ADDR to serve the application")
	}
	t.Logf("listening on http://%s", addr)
	server := &http.Server{Addr: addr, Handler: app(), ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	if err := server.ListenAndServe(); err != nil {
		t.Fatal(err)
	}
}
