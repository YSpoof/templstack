package ui

import (
	"context"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

// zeroInput is the input of the zero form of these tests.
type zeroInput struct{ Email string }

// zeroHandles holds a handle of each kind left at its zero value, as an
// options field a caller leaves out holds it.
var zeroHandles = []any{Shard0{}, Shard1[int]{}, Proc0[int]{}, Proc1[int, int]{}, Stream0[int]{}, Resource0[int]{}, Resource1[int, int]{}, Form[zeroInput]{}}

// The server reads the state of a zero handle as it reads any handle's:
// nothing pending, nothing failed, no error, no progress. The browser's
// twin is browser/test/wire.zeroHandles.test.mjs.
func TestZeroHandleStateReads(t *testing.T) {
	var (
		sh Shard1[int]
		p  Proc1[int, int]
		s  Stream0[int]
		q  Resource0[int]
		f  Form[zeroInput]
	)
	ctx := render.With(context.Background(), &render.Context{})
	pending := []bool{sh.Pending(), p.Pending(), s.Pending(), q.Pending(), f.Pending()}
	failed := []string{sh.Failed(), p.Failed(), s.Failed(), q.Failed(), f.Failed(), formError(ctx, f, "Email"), formError(ctx, f, "")}
	for i, v := range pending {
		if v {
			t.Errorf("Pending %d of a zero handle is true", i)
		}
	}
	for i, v := range failed {
		if v != "" {
			t.Errorf("read %d of a zero handle is %q", i, v)
		}
	}
	if f.Progress() != 0 || f.Sent() != 0 || f.Total() != 0 {
		t.Errorf("a zero form's progress %v, sent %d, total %d", f.Progress(), f.Sent(), f.Total())
	}
}

// formError is ref.FormError, which a template's f.Error(field) becomes:
// the errors of the outcome the render shows for the form's name and key.
func formError(ctx context.Context, f Form[zeroInput], field string) string {
	if o := render.FormOutcomeOf(ctx, f.formName(), f.formKey()); o != nil {
		return o.Errors[field]
	}
	return ""
}

// A zero handle is written null in a payload, a form's capture too, inline
// and in a render that keeps a signal table, where it adds no entry: the
// browser reads its state as the server does (wire.js zeroHandles).
func TestZeroHandlePayload(t *testing.T) {
	for _, h := range zeroHandles {
		c := h
		if name, key, ok := render.FormOf(h); ok {
			c = render.FormCapture{Name: name, Key: key}
		}
		if got, err := render.Payload([]any{c}); err != nil || got != "[null]" {
			t.Errorf("%T: payload %s %v, want [null]", h, got, err)
		}
	}
	rc := &render.Context{}
	rc.KeepTable()
	if got, err := rc.Payload([]any{render.FormCapture{}, Shard0{}}); err != nil || got != "[null,null]" {
		t.Errorf("payload in a table %s %v", got, err)
	}
	if table := rc.SignalTable(); table != "" {
		t.Errorf("a zero form adds %s to the table", table)
	}
}

// Acting on a zero handle on the server: a call, a stream's Each, a
// refresh and a resource's Get panic, as for any handle there (Get names
// the resource never created); a form's ErrorFor panics, naming no field;
// a form's Reset and Cancel do nothing, as for any form there.
func TestZeroHandleActsOnTheServer(t *testing.T) {
	var (
		sh Shard0
		p  Proc0[int]
		s  Stream0[int]
		q  Resource0[int]
		f  Form[zeroInput]
	)
	ctx := render.With(context.Background(), &render.Context{})
	for name, act := range map[string]func(){
		"Call":             func() { p.Call() },
		"Each":             func() { s.Each(func(int) {}) },
		"shard Refresh":    sh.Refresh,
		"resource Refresh": q.Refresh,
		"Get":              func() { q.Get(ctx) },
		"ErrorFor":         func() { f.ErrorFor("Email") },
	} {
		if !panics(act) {
			t.Errorf("%s of a zero handle does not panic", name)
		}
	}
	f.Reset()
	f.Cancel()
	// Placing a zero shard fails too: today a nil dereference of its
	// function, which names nothing.
	var b strings.Builder
	var err error
	if !panics(func() { err = sh.Component().Render(ctx, &b) }) && err == nil {
		t.Errorf("placing a zero shard renders %q", b.String())
	}
}

func panics(fn func()) (yes bool) {
	defer func() { yes = recover() != nil }()
	fn()
	return false
}
