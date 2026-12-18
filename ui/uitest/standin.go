package uitest

import (
	"context"
	"net/http"
	"sync/atomic"
	"testing"

	"github.com/yspoof/templstack/ui/internal/link"
)

// standUse is what the clients of one PastGuards call share: whether a
// request of theirs reached a chain, which constructed the stand-in, and
// the first request answered with a success.
type standUse struct {
	reached  atomic.Bool
	answered atomic.Pointer[string]
}

// withStand returns ctx with the client's stand-in (link.StandInKey), which
// records that a chain constructed it.
func (c *Client) withStand(ctx context.Context) context.Context {
	stand := func(next http.Handler) http.Handler {
		c.use.reached.Store(true)
		return c.stand(next)
	}
	return context.WithValue(ctx, link.StandInKey{}, stand)
}

// noteAnswer records r, answered status, for the check of PastGuards.
func (c *Client) noteAnswer(r *http.Request, status int) {
	if c.use != nil && status < http.StatusMultipleChoices {
		request := r.Method + " " + r.URL.RequestURI()
		c.use.answered.CompareAndSwap(nil, &request)
	}
}

// check fails t when a request was answered with a success but none
// reached a chain: every one ran behind no directory middleware, so the
// stand-in never ran, and a test that passed proved nothing of it.
func (u *standUse) check(t testing.TB) {
	if request := u.answered.Load(); request != nil && !u.reached.Load() {
		t.Errorf("uitest.PastGuards: no request of the client ran behind a directory's middleware, so the stand-in never ran (%s was answered without it): send the requests to a path of the directory whose middleware it stands for", *request)
	}
}
