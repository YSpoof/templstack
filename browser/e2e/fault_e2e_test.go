//go:build e2e

package e2e_test

import (
	"cmp"
	"net/http"
	"os"
	"os/exec"
	"path"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
)

// TestRuntimeFault shows what a test that waits for the runtime reports
// (notReady, loggedServer) when the server fails one module of the
// runtime's static graph in a known way, to compare with a report of a
// failure nobody caused. It fails on purpose, so it runs only when asked:
//
//	TEMPLSTACK_FAULT=reset,drop,500,slow scripts/e2e.sh -run TestRuntimeFault
//
// reset closes the connection without an answer, drop closes it in the
// middle of the body, 500 answers an error, slow answers 5 seconds after the
// wait for the runtime (20 seconds, testscale) has ended.
// netchange adds a network interface with an address, as starting a Docker
// container does, when the module is first asked for, and answers it 100
// ms later: Chrome fails the requests waiting for a connection with
// ERR_NETWORK_CHANGED. It changes the network namespace e2e.sh runs the
// tests in, where they are root; use TEMPLSTACK_FAULT_MODULE=expr.js, a
// module asked for among the first. TEMPLSTACK_FAULT_MODULE names the
// module (default style.js).
func TestRuntimeFault(t *testing.T) {
	kinds := os.Getenv("TEMPLSTACK_FAULT")
	if kinds == "" {
		t.Skip("set TEMPLSTACK_FAULT to see the reports of failed modules")
	}
	module := cmp.Or(os.Getenv("TEMPLSTACK_FAULT_MODULE"), "style.js")
	for kind := range strings.SplitSeq(kinds, ",") {
		t.Run(kind, func(t *testing.T) {
			server := loggedServer(t, faulty(t, kind, module, regionKeptServer(false)))
			t.Cleanup(server.Close)
			t.Cleanup(server.CloseClientConnections)
			_, stop := openPageFor(t, server.URL+"/one", time.Minute)
			stop()
		})
	}
}

// faulty answers every request for module with the fault kind and passes
// the others to next.
func faulty(t *testing.T, kind, module string, next http.Handler) http.Handler {
	var changed sync.Once
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if path.Base(r.URL.Path) != module {
			next.ServeHTTP(w, r)
			return
		}
		switch kind {
		case "reset":
			if conn, _, err := http.NewResponseController(w).Hijack(); err == nil {
				conn.Close()
			}
		case "drop":
			w.Header().Set("Content-Type", "text/javascript")
			w.Header().Set("Content-Length", "100000")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("export const"))
			http.NewResponseController(w).Flush()
			panic(http.ErrAbortHandler)
		case "500":
			http.Error(w, "a fault on purpose", http.StatusInternalServerError)
		case "netchange":
			changed.Do(func() {
				script := "ip link del e2e0 2>/dev/null; ip link add e2e0 type veth peer name e2e1 && ip addr add 10.9.9.1/24 dev e2e0 && ip link set e2e0 up && ip link set e2e1 up"
				if out, err := exec.Command("sh", "-c", script).CombinedOutput(); err != nil {
					t.Errorf("the network did not change: %v %s", err, out)
				}
			})
			time.Sleep(100 * time.Millisecond)
			next.ServeHTTP(w, r)
		case "slow":
			time.Sleep(testscale.Limit(20*time.Second) + 5*time.Second) // outlasts the ready wait
			next.ServeHTTP(w, r)
		default:
			next.ServeHTTP(w, r)
		}
	})
}
