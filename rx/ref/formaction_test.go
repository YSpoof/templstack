package ref_test

import (
	"context"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

var refSave = ui.NewForm("refForm.save", func(*ui.Cx, struct{ Email string }) error { return nil }, ui.Action("/?save"))

// A form declared with ui.Action has its action on every render alike: a
// page's at any address, a shard rendered again, outside HTTP; an instance
// adds its key. Its marker carries the action last, after the time limit,
// null for the default.
func TestFormRefFixedAction(t *testing.T) {
	shard := renderCtx("/posts/3?x=1")
	render.From(shard).ShardRender = true
	for what, c := range map[string]struct {
		attrs  map[string]string
		action string
	}{
		"page":        {attrsOf(renderCtx("/posts/3?x=1"), refSave), "/?save&_form=refForm.save"},
		"not found":   {attrsOf(renderCtx("/missing/path"), refSave), "/?save&_form=refForm.save"},
		"shard":       {attrsOf(shard, refSave), "/?save&_form=refForm.save"},
		"outside":     {attrsOf(renderCtx(""), refSave), "/?save&_form=refForm.save"},
		"an instance": {attrsOf(renderCtx("/posts/3"), refSave.At("k 1")), "/?save&_form=refForm.save&_key=k+1"},
	} {
		if c.attrs["method"] != "post" || c.attrs["action"] != c.action {
			t.Errorf("%s: %v, want action %q", what, c.attrs, c.action)
		}
		if !strings.HasSuffix(c.attrs["data-ts-form"], `,null,"/?save"]`) {
			t.Errorf("%s: marker %q", what, c.attrs["data-ts-form"])
		}
	}
	// Without the option, the marker is as before.
	a := attrsOf(renderCtx("/signup"), refSignup)
	if _, entry, _ := strings.Cut(a["data-ts-form"], " "); entry != `["refForm.signup"]` {
		t.Errorf("marker without an action: %q", a["data-ts-form"])
	}
}

// attrsOf returns the attributes ref.FormRef writes for form.
func attrsOf(ctx context.Context, form any) map[string]string {
	out := map[string]string{}
	for _, kv := range ref.FormRef(ctx, form).Items() {
		out[kv.Key], _ = kv.Value.(string)
	}
	return out
}
