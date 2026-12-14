package render

import (
	"context"
	"regexp"
	"sync"
	"testing"
)

// withTokens switches MarkerTokens for the rest of the test. Tests that use
// it must not run in parallel: the switch is package state.
func withTokens(t *testing.T, on bool) {
	old := MarkerTokens
	MarkerTokens = on
	t.Cleanup(func() { MarkerTokens = old })
}

// TestMarkerForms pins every marker form with tokens and without.
func TestMarkerForms(t *testing.T) {
	rc := &Context{}
	ctx := With(context.Background(), rc)
	token := rc.Token()
	if !regexp.MustCompile(`^[A-Z2-7]{26}$`).MatchString(token) || rc.Token() != token {
		t.Fatalf("token %q: want 26 base32 characters, the same for the whole render", token)
	}
	if other := (&Context{}).Token(); other == token {
		t.Errorf("two renders have the token %q", token)
	}
	shard := func() string {
		start, end := ShardComments(ctx, "list", "3", nil, `["a-b"]`)
		return start + "x" + end
	}
	for _, tc := range []struct {
		name    string
		got     func() string
		off, on string
	}{
		{"attribute", func() string { return Marker(ctx, "b title []") }, "b title []", token + " b title []"},
		{"model", func() string { return rc.Marker("[]") }, "[]", token + " []"},
		{"text", func() string { return CommentStart(ctx, "ts$", "a.1 []") + "x" + CommentEnd(ctx, "ts$") },
			"<!--ts$ a.1 []-->x<!--/ts$-->", "<!--ts$ " + token + " a.1 []-->x<!--/ts$ " + token + "-->"},
		{"effect", func() string { return CommentStart(ctx, "ts!", "a.1 a.2 [[],[]]") },
			"<!--ts! a.1 a.2 [[],[]]-->", "<!--ts! " + token + " a.1 a.2 [[],[]]-->"},
		{"shard", shard, `<!--ts# list 3 ["a\u002db"]-->x<!--/ts#-->`, "<!--ts# " + token + ` list 3 ["a\u002db"]-->x<!--/ts# ` + token + "-->"},
		{"announcement", func() string { return TokenAttribute(ctx) }, "", ` data-templstack-token="` + token + `"`},
	} {
		for _, on := range []bool{false, true} {
			withTokens(t, on)
			want := tc.off
			if on {
				want = tc.on
			}
			if got := tc.got(); got != want {
				t.Errorf("%s, tokens %v: %q, want %q", tc.name, on, got, want)
			}
		}
	}
	withTokens(t, true)
	if got := TokenAttribute(context.Background()); got != "" {
		t.Errorf("TokenAttribute without render context: %q", got)
	}
	// Without tokens no render context is needed.
	withTokens(t, false)
	if got := Marker(context.Background(), "e click []"); got != "e click []" {
		t.Errorf("Marker without render context: %q", got)
	}
}

// TestTokenOnce asks a new render for its token from many goroutines at
// once: all get the same token.
func TestTokenOnce(t *testing.T) {
	for range 200 {
		rc := &Context{}
		tokens := make([]string, 16)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := range tokens {
			wg.Go(func() {
				<-start
				tokens[i] = rc.Token()
			})
		}
		close(start)
		wg.Wait()
		for _, token := range tokens {
			if token != tokens[0] {
				t.Fatalf("one render, two tokens: %q and %q", tokens[0], token)
			}
		}
	}
}
