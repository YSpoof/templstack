package integration

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// slowSearchDelay is how long a render again of slowSearch takes.
const slowSearchDelay = 600 * time.Millisecond

// failingQuery is the query for which slowSearch fails, so the page can
// show a failure.
const failingQuery = "fail"

// slowSearch is the shard of /searching: the matches of the query, which
// the server takes slowSearchDelay to render again, as a search over a
// slow service would, and fails to render for failingQuery. While it
// renders, slowSearch.Pending() is true; after a failure slowSearch.Failed()
// says why.
var slowSearch = ui.NewShard1("integration.slowSearch", SlowSearch)

// SlowSearch lists the words that contain query. The first render, with
// the empty query, does not wait.
func SlowSearch(query rx.Signal[string]) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if query.Get() == failingQuery {
			return errors.New("the search service did not answer")
		}
		if query.Get() != "" {
			time.Sleep(slowSearchDelay)
		}
		return slowMatches(matches(query.Get(), maxResults)).Render(ctx, w)
	})
}
