package render

import (
	"net/http/httptest"
	"testing"
)

// TestFrameTableURLState: an entry of URL state counts as [id, TYPE,
// BINDING], without a named visitor too; whole once a shard took it as its
// argument or a Set ended the mark, before or after its first capture. Live
// state beside it is [id, TYPE] for a named visitor alone, until a Set too.
func TestFrameTableURLState(t *testing.T) {
	withFakes(t, map[int]any{0: "a", 1: 5})
	url := &fakeSignal{id: ID{Key: 0, N: 0}, binding: []any{"q", "q", "", "flag"}}
	live := &fakeSignal{id: ID{Key: 1, N: 1}}
	const cut, whole = `[0,"t",["q","q","","flag"]]` + "\n", `[0,"t","a",["q","q","","flag"]]` + "\n"
	for _, test := range []struct {
		name  string
		named bool
		edit  func(rc *Context, captured bool)
		want  string
	}{
		{"no visitor", false, nil, cut + `[1,"i","5"]` + "\n"},
		{"a visitor", true, nil, cut + `[1,"i"]` + "\n"},
		{"a shard's argument", false, func(rc *Context, _ bool) { rc.PinLive([]any{url}) }, whole + `[1,"i","5"]` + "\n"},
		{"Set before", false, func(rc *Context, captured bool) {
			if !captured {
				rc.NoteSet(url.id)
			}
		}, whole + `[1,"i","5"]` + "\n"},
		{"Set after", false, func(rc *Context, captured bool) {
			if captured {
				rc.NoteSet(url.id)
			}
		}, whole + `[1,"i","5"]` + "\n"},
		{"live state Set before", true, func(rc *Context, captured bool) {
			if !captured {
				rc.NoteSet(live.id)
			}
		}, cut + `[1,"i","5"]` + "\n"},
		{"live state Set after", true, func(rc *Context, captured bool) {
			if captured {
				rc.NoteSet(live.id)
			}
		}, cut + `[1,"i","5"]` + "\n"},
	} {
		rc := tableRender(t)
		rc.NamedVisitor = test.named
		rc.MarkURL(url.id)
		rc.MarkLive(live.id)
		for _, captured := range []bool{false, true} {
			if test.edit != nil {
				test.edit(rc, captured)
			}
			payloadOf(t, rc, url, live)
		}
		if got := rc.FrameTable(); got != test.want {
			t.Errorf("%s: frame table\n%s\nwant\n%s", test.name, got, test.want)
		}
	}
}

// TestFollowed: a marker of the frame follows URL state whoever the
// visitor is, live state for a named one alone; none in the page region,
// inside a block that is cut already, or without tokens.
func TestFollowed(t *testing.T) {
	withFakes(t, map[int]any{0: "a", 1: 5, 2: "b"})
	oldResource := ResourceOf
	t.Cleanup(func() { ResourceOf = oldResource })
	type liveResource struct{}
	ResourceOf = func(c any) (string, []string, bool) {
		_, ok := c.(liveResource)
		return "x.live", []string{liveResourceWord}, ok
	}
	url, live, plain := &fakeSignal{id: ID{Key: 0, N: 0}}, &fakeSignal{id: ID{Key: 1, N: 1}}, &fakeSignal{id: ID{Key: 2, N: 2}}
	for _, named := range []bool{false, true} {
		rc := tableRender(t)
		withTokens(t, true)
		rc.NamedVisitor = named
		rc.MarkURL(url.id)
		rc.MarkLive(live.id)
		derived := func(ref string) any { return &fakeDerived{id: ID{Key: 0, N: 3}, ref: ref, captures: []any{url}} }
		for name, got := range map[string]struct {
			captures []any
			want     bool
		}{
			"URL state":               {[]any{plain, url}, true},
			"live state":              {[]any{live}, named},
			"a live resource":         {[]any{liveResource{}}, named},
			"a State":                 {[]any{plain}, false},
			"a derived value":         {[]any{derived("0000000a.1")}, true},
			"a derived value's value": {[]any{derived("")}, false},
		} {
			if rc.Followed(got.captures) != got.want {
				t.Errorf("%s, named %v: %v", name, named, !got.want)
			}
			live := named && (name == "live state" || name == "a live resource")
			if rc.FollowedLive(got.captures) != live {
				t.Errorf("%s, named %v: a block's body cut: %v", name, named, !live)
			}
		}
		rc.regionDepth++
		if rc.Followed([]any{url}) {
			t.Error("followed in the region")
		}
		rc.regionDepth--
		rc.OpenBlock(true)
		if rc.Followed([]any{url}) {
			t.Error("followed inside a block that is cut")
		}
		rc.CloseBlock()
		rc.NoteSet(plain.id)
		constant := &fakeDerived{id: ID{Key: 2, N: 4}, ref: "0000000a.1", captures: []any{plain}}
		if rc.Followed([]any{url, plain}) || rc.Followed([]any{url, constant}) || !rc.Followed([]any{url}) {
			t.Error("a State the server Set beside URL state")
		}
		rc.NoteSet(url.id)
		rc.NoteSet(live.id)
		if rc.Followed([]any{url}) || rc.Followed([]any{live}) || rc.Followed([]any{derived("0000000a.1")}) {
			t.Error("followed after a Set")
		}
		fresh := tableRender(t) // turns tokens off
		fresh.MarkURL(url.id)
		if fresh.Followed([]any{url}) {
			t.Error("followed without tokens")
		}
	}
	var none *Context
	none.MarkURL(url.id)
	none.NoteSet(url.id)
	if none.Followed([]any{url}) || (&Context{}).Followed([]any{url}) {
		t.Error("followed without a render or its table")
	}
}

// TestFollowedForm: a form among the captures, or in a derived value's,
// keeps the span in the frame while the render shows the outcome of that
// very instance, whose values no entry counts. A derived value holds its
// form converted (FormCapture), with errors or, after ui.Again, without.
func TestFollowedForm(t *testing.T) {
	withFakes(t, map[int]any{0: "a"})
	oldForm := FormOf
	t.Cleanup(func() { FormOf = oldForm })
	type form struct{ name, key string }
	FormOf = func(c any) (string, string, bool) {
		f, ok := c.(form)
		return f.name, f.key, ok
	}
	url := &fakeSignal{id: ID{Key: 0, N: 0}}
	for _, outcome := range []*FormOutcome{nil, {Name: "x.f", Key: "1"}} {
		rc := tableRender(t)
		withTokens(t, true)
		r := httptest.NewRequest("POST", "/", nil)
		rc.Request = r.WithContext(WithFormOutcome(r.Context(), outcome))
		rc.MarkURL(url.id)
		shown, other := form{"x.f", "1"}, form{"x.f", "2"}
		derived := &fakeDerived{id: ID{Key: 0, N: 3}, ref: "0000000a.1", captures: []any{url, shown}}
		for _, c := range []FormCapture{{Name: "x.f", Key: "1"}, {Name: "x.f", Key: "1", Errors: map[string]string{"A": "b"}}} {
			converted := &fakeDerived{id: ID{Key: 0, N: 4}, ref: "0000000a.1", captures: []any{url, c}}
			if rc.Followed([]any{converted}) != (outcome == nil) || rc.FollowedLive([]any{converted}) {
				t.Errorf("outcome %v: a derived value over %v", outcome, c)
			}
		}
		if beside := []any{url, FormCapture{Name: "x.f", Key: "2"}}; !rc.Followed([]any{&fakeDerived{id: ID{Key: 0, N: 5}, ref: "0000000a.1", captures: beside}}) {
			t.Errorf("outcome %v: another instance keeps the span in the frame", outcome)
		}
		if rc.Followed([]any{url, shown}) != (outcome == nil) || rc.Followed([]any{derived}) != (outcome == nil) || !rc.Followed([]any{url, other}) {
			t.Errorf("outcome %v", outcome)
		}
	}
}
