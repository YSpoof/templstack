package main

import (
	"errors"
	"strings"
	"time"

	"github.com/yspoof/templstack/ui"
)

// words stands for a slow source: a search over it, or a feed.
var words = []string{"stream", "street", "strong", "stripe", "string", "strike", "streak", "stride"}

// delay is how long the source takes for each word.
const delay = 200 * time.Millisecond

// feed sends the words that start with the query, one by one. A stream's
// policy is ui.Latest unless it says otherwise: typing again replaces the
// stream under way. The function watches cx, so a replaced stream stops, and
// stops when send fails: nobody reads any more. An error it returns ends the
// stream as failed; the browser shows only that it failed, the log has why.
var feed = ui.NewStream1("streams.feed", func(cx *ui.Cx, query string, send func(string) error) error {
	if query == "boom" {
		return errors.New("the source is down")
	}
	for _, word := range words {
		if !strings.HasPrefix(word, query) {
			continue
		}
		select {
		case <-cx.Done():
			return cx.Err()
		case <-time.After(delay):
		}
		if err := send(word); err != nil {
			return err
		}
	}
	return nil
})
