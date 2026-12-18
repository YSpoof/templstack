package ref_test

import (
	"context"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
)

// A block that writes a form's attributes notes the form before it opens:
// the page's table carries the form's descriptor (member d), from which a
// render of the block in the browser writes them; anything but a form
// panics.
func TestUseForm(t *testing.T) {
	rc := &render.Context{}
	rc.KeepTable()
	ctx := render.With(context.Background(), rc)
	ref.UseForm(ctx, refSignup.At("k"))
	if got := rc.SignalTable(); !strings.Contains(got, `"d":[["refForm.signup",false,0,null,null,null,null]]`) {
		t.Errorf("table %s", got)
	}
	ref.UseForm(context.Background(), refSignup) // no render: nothing to note
	if recoverText(func() { ref.UseForm(ctx, "refForm.signup") }) == "" {
		t.Error("UseForm of a string did not panic")
	}
}
