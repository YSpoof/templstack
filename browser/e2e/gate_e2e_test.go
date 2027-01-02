//go:build e2e

package e2e_test

import (
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
)

// gateLimit is how long a gate holds an answer for the driver.
var gateLimit = testscale.Limit(10 * time.Second)

// A gate holds a server's answer until the driver has seen what must come
// before it and opens the gate with a request: a fixed delay could end
// before the driver looks, on a loaded machine.
type gate struct {
	once   sync.Once
	open   chan struct{}
	missed atomic.Bool // the driver did not open it within gateLimit
}

func newGate() *gate { return &gate{open: make(chan struct{})} }

// wait returns once the driver opened the gate, or after gateLimit, which
// missed records for the test to report.
func (g *gate) wait() {
	select {
	case <-g.open:
	case <-time.After(gateLimit):
		g.missed.Store(true)
	}
}

// release is the handler of the request that opens the gate.
func (g *gate) release(w http.ResponseWriter, r *http.Request) {
	g.once.Do(func() { close(g.open) })
}
