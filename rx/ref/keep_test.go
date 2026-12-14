package ref_test

import (
	"context"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// The mark of Keep carries the render's token, alone for the whole form,
// followed by the names for the list form.
func TestKeepMark(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	token := render.Must(ctx, "test").Token()
	for _, c := range []struct {
		names []string
		want  string
	}{
		{nil, token},
		{[]string{"class"}, token + " class"},
		{[]string{"class", "aria-expanded", "data-tab"}, token + " class aria-expanded data-tab"},
	} {
		items := ref.KeepRef(ctx, c.names...).Items()
		if len(items) != 1 || items[0].Key != "data-templstack-keep" || items[0].Value != c.want {
			t.Errorf("%v: got %v, want data-templstack-keep=%q", c.names, items, c.want)
		}
	}
}

func TestKeepRefusesANameItDoesNotKeep(t *testing.T) {
	for _, name := range []string{"href", "data-templstack", "aria-current", "Class", "data-a b", ""} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("KeepRef took %q", name)
				}
			}()
			ref.KeepRef(ui.NewContext(context.Background()), name)
		}()
	}
}
