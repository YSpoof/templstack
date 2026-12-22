package ui

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"time"

	"github.com/a-h/templ"
)

// The limits of the options, those of browser/testdata/shards.json, which
// the browser checks again when it reads a marker.
const (
	debounceMax = 10 * time.Second
	everyMin    = time.Second
	everyMax    = 24 * time.Hour
)

// ShardOption says when the browser asks the server for a shard, and how
// long it waits. Debounce, Every, Live and TimeLimit make one; pass them
// after the function to NewShard0 to NewShard3. Each is a ResourceOption
// too, which a resource refuses where it says.
type ShardOption interface {
	ResourceOption
	shardOption()
}

// shardWord is the ShardOption of Debounce, Every and Live.
type shardWord struct {
	word string // the marker word's name
	ms   int64  // its number, in milliseconds; Live's Reconnect bound, 0 for none
	// audience is Live's Audience function, nil for none.
	audience func(ctx context.Context) string
}

func (shardWord) shardOption()    {}
func (shardWord) resourceOption() {}

// Debounce makes a change of a signal argument wait d without a further
// change before the request is sent, so a burst of keystrokes in a field
// bound to the argument sends one request. The signal updates at once; the
// shard's Pending is true from the change. Refresh, a deferred or lazy load
// and polling do not wait. d is rounded to milliseconds and must be from
// 1 ms to 10 s.
func Debounce(d time.Duration) ShardOption {
	d = d.Round(time.Millisecond)
	if d < time.Millisecond || d > debounceMax {
		panic(fmt.Sprintf("ui: Debounce(%v): the delay must be from 1ms to %v", d, debounceMax))
	}
	return shardWord{word: "debounce", ms: d.Milliseconds()}
}

// Every renders each instance of the shard on the page again d after its
// last request ended, so requests never overlap. No poll is sent while the
// document is hidden; one that came due is sent when it shows again. After
// a failure the wait doubles, up to 8 times d. d is rounded to milliseconds
// and must be from 1 s to 24 h.
func Every(d time.Duration) ShardOption {
	d = d.Round(time.Millisecond)
	if d < everyMin || d > everyMax {
		panic(fmt.Sprintf("ui: Every(%v): the interval must be from %v to %v", d, everyMin, everyMax))
	}
	return shardWord{word: "every", ms: d.Milliseconds()}
}

// optionWords returns the marker words of the options of shard name, in the
// order debounce, every, limit, whether it is live, whose word placedWords
// adds, its Audience function, and the TimeLimit's milliseconds
// (limitMillis). It records a live shard's Reconnect
// bound, and panics on a kind given twice or an option not made by
// Debounce, Every, Live or TimeLimit.
func optionWords(name string, options []ShardOption) (words []string, live bool, audience func(context.Context) string, limit int64) {
	byWord := map[string]shardWord{}
	var limits []LimitOption
	for _, o := range options {
		switch o := o.(type) {
		case LimitOption:
			limits = append(limits, o)
		case shardWord:
			if _, ok := byWord[o.word]; ok {
				panic(fmt.Sprintf("ui: shard %q: the option %s is given twice", name, o.word))
			}
			byWord[o.word] = o
		default:
			panic(fmt.Sprintf("ui: shard %q: an option not made by ui.Debounce, ui.Every, ui.Live or ui.TimeLimit", name))
		}
	}
	for _, word := range []string{"debounce", "every"} {
		if o, ok := byWord[word]; ok {
			words = append(words, word+"="+strconv.FormatInt(o.ms, 10))
		}
	}
	limit = limitMillis("shard", name, limits)
	words = append(words, limitWord(limit)...)
	o, live := byWord[liveWord]
	if o.ms > 0 {
		reconnectBounds.Store(name, o.ms) // Reconnect's bound, written in the open frame
	}
	return words, live, o.audience, limit
}

// placedWords returns the option words of shard name, none for a shard that
// was never created; a live shard's last word is live=GEN, its generation
// now for the audience of the render of ctx, read before its content
// renders.
func placedWords(ctx context.Context, name string) ([]string, error) {
	sh := lookupShard(name)
	switch {
	case sh == nil:
		return nil, nil
	case sh.live:
		audience, err := audienceOf(ctx, sh.audience)
		if err != nil {
			return nil, err
		}
		return append(slices.Clip(sh.words), liveWord+"="+strconv.FormatUint(hub.generationFor(name, audience), 10)), nil
	default:
		return sh.words, nil
	}
}

// Lazy places the shard as Defer does, but the browser loads it when its
// fallback comes near the viewport: give the fallback an element with the
// height the content will have. Without an element in the fallback, or in a
// browser without IntersectionObserver, it loads when the page is bound.
// Inside a shard's render again, Lazy renders like Component.
func (s Shard0) Lazy(fallback templ.Component) templ.Component {
	return placeShardAs(s.name, nil, s.fn, &deferral{"lazy", fallback})
}

// Lazy places the shard, loaded when seen. See Shard0.Lazy.
func (s Shard1[A]) Lazy(a A, fallback templ.Component) templ.Component {
	return placeShardAs(s.name, []any{a}, func() templ.Component { return s.fn(a) }, &deferral{"lazy", fallback})
}

// Lazy places the shard, loaded when seen. See Shard0.Lazy.
func (s Shard2[A, B]) Lazy(a A, b B, fallback templ.Component) templ.Component {
	return placeShardAs(s.name, []any{a, b}, func() templ.Component { return s.fn(a, b) }, &deferral{"lazy", fallback})
}

// Lazy places the shard, loaded when seen. See Shard0.Lazy.
func (s Shard3[A, B, C]) Lazy(a A, b B, c C, fallback templ.Component) templ.Component {
	return placeShardAs(s.name, []any{a, b, c}, func() templ.Component { return s.fn(a, b, c) }, &deferral{"lazy", fallback})
}
