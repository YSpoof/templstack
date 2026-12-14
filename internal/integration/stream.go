package integration

import (
	"time"

	"github.com/yspoof/templstack/ui"
)

// wordStreamDelay is how long the stream takes for each word, as a search
// over a slow source would.
const wordStreamDelay = 50 * time.Millisecond

// wordStream sends the words that contain the query one by one. A
// stream's policy is ui.Latest unless it says otherwise: typing again
// replaces the stream under way; send fails once nobody reads, and the
// function stops.
var wordStream = ui.NewStream1("integration.words", func(cx *ui.Cx, query string, send func(string) error) error {
	for _, word := range matches(query, maxResults) {
		select {
		case <-cx.Done():
			return cx.Err()
		case <-time.After(wordStreamDelay):
		}
		if err := send(word); err != nil {
			return err
		}
	}
	return nil
})
