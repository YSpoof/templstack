package ref_test

import (
	"context"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// The guard's marker carries the token, the kind g, the name leave and the
// payload with the condition's captures and the message last, as a JSON
// string; templ escapes the attribute when it writes it.
func TestConfirmLeaveMarker(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	for _, c := range []struct {
		message  string
		captures []any
		want     string
	}{
		{"Discard your changes?", nil, `g leave ["Discard your changes?"]`},
		{`Say "no" <b>`, []any{5}, `g leave ["5","Say \"no\" <b>"]`},
		{"", []any{"a", true}, `g leave ["a",true,""]`},
	} {
		items := ref.ConfirmLeaveRef(ctx, "0000000b.0", true, c.message, c.captures...).Items()
		if len(items) != 1 || items[0].Key != "data-ts-0000000b.0" || items[0].Value != render.Marker(ctx, c.want) {
			t.Errorf("%q: got %v, want data-ts-0000000b.0=%q", c.message, items, render.Marker(ctx, c.want))
		}
	}
}

func TestConfirmLeaveRefusesAMalformedReference(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("no panic")
		}
	}()
	ref.ConfirmLeaveRef(ui.NewContext(context.Background()), "0000000B.0", true, "x")
}

// A message built from stored data may hold invalid UTF-8: it is written
// with the replacement character instead of failing the render.
func TestConfirmLeaveMessageWithInvalidUTF8(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	items := ref.ConfirmLeaveRef(ctx, "0000000b.1", true, "bad \xff byte").Items()
	if want := render.Marker(ctx, `g leave ["bad `+"�"+` byte"]`); len(items) != 1 || items[0].Value != want {
		t.Errorf("got %v, want %q", items, want)
	}
}
