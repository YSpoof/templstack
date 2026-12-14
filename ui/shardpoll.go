package ui

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// The headers of a shard answer that say when to ask again and what it
// holds: the wait before the next poll in whole milliseconds, and the
// digest of the content, which a request sends back to get 204 for the
// same content.
const (
	pollHeader   = "X-Templstack-Poll"
	digestHeader = "X-Templstack-Digest"
)

// PollIn asks for the next poll of the shard rendering it in d, in place of
// the interval of Every, until an answer asks otherwise or asks nothing: a
// shard's render chooses how soon it is due again, as a job that runs
// polls fast and one that is done stops. It renders nothing.
//
// A positive wait below 1 s counts as 1 s, above 24 h as 24 h, and is
// rounded to milliseconds; zero stops polling until the shard's arguments change, it is
// refreshed or a frame of a live shard arrives. Of several asks in one
// render the shortest positive wait counts, zero only when every ask was
// zero.
//
// It counts only in the render again of the shard a request asks for: in a
// page's first render the first poll waits the interval of Every, and the
// ask of a shard nested in it is ignored. The render fails when PollIn is
// rendered outside every shard, in a shard registered without Every, or
// with a negative d.
func PollIn(d time.Duration) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, _ io.Writer) error {
		if d < 0 {
			return fmt.Errorf("ui.PollIn(%v): the wait is negative", d)
		}
		name, requested := render.ShardIn(ctx)
		if name == "" {
			return fmt.Errorf("ui.PollIn(%v) is rendered outside every shard; render it in a shard registered with ui.Every", d)
		}
		if sh := lookupShard(name); sh == nil || !sh.polled {
			return fmt.Errorf("ui.PollIn(%v): shard %q is registered without ui.Every", d, name)
		}
		if !requested {
			return nil
		}
		// Clamped to the bounds of Every (pollMinMs and pollMaxMs of
		// browser/testdata/shards.json) before rounding: a positive wait
		// never rounds to 0, which stops polling.
		if d > 0 {
			d = min(max(d, everyMin), everyMax)
		}
		d = d.Round(time.Millisecond)
		render.From(ctx).AskPoll(d)
		return nil
	})
}

// answerDigest returns the digest of a shard answer's content html: the
// first 16 bytes of its SHA-256 as 22 characters of unpadded base64url,
// with the render's token removed (when not empty) and each nonce
// attribute of the render's own nonce written as nonce="" (when not
// empty), so two renders of the same content have one digest. The nonce
// is replaced as a whole attribute, never as bare text, so a short nonce
// cannot erase content and make two different answers equal.
func answerDigest(html []byte, token, nonce string) string {
	if token != "" {
		html = bytes.ReplaceAll(html, []byte(token), nil)
	}
	if nonce != "" {
		html = bytes.ReplaceAll(html, []byte(` nonce="`+templ.EscapeString(nonce)+`"`), []byte(` nonce=""`))
	}
	sum := sha256.Sum256(html)
	return base64.RawURLEncoding.EncodeToString(sum[:16])
}
