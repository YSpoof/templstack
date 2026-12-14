package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// contextError renders as generated templ code does once the request's
// context is done: it returns the context's error, counting its renders.
func contextError(renders *int) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, _ io.Writer) error {
		*renders++
		return ctx.Err()
	})
}

var _ = NewShard0("uiFailureTest.gone", func() templ.Component { n := 0; return contextError(&n) })

// A client that went away is no failure: the render that returns the
// context's error is logged at debug level, not told, and no error page is
// tried for it; the same for a shard.
func TestClientGoneNotTold(t *testing.T) {
	log := captureCallLog(t)
	got := recordFailures(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	pageRenders, errorPageRenders := 0, 0
	h := servePage(pageFn(contextError(&pageRenders)), pages(contextError(&errorPageRenders), contextError(&errorPageRenders)))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, http.MethodGet, "/x", nil))
	if len(got()) != 0 || pageRenders != 1 || errorPageRenders != 0 || strings.Contains(log.String(), "level=ERROR") {
		t.Errorf("page: told %+v, error pages rendered %d times, log %s", got(), errorPageRenders, log)
	}

	r := httptest.NewRequestWithContext(ctx, http.MethodPost, shardPath+"uiFailureTest.gone", strings.NewReader(failureShardBody))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	Assets().ServeHTTP(httptest.NewRecorder(), r)
	if len(got()) != 0 || strings.Contains(log.String(), "level=ERROR") {
		t.Errorf("shard: told %+v, log %s", got(), log)
	}
}
