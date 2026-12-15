//go:build e2e

package e2e_test

import (
	"context"
	_ "embed"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed bindFieldE2e.js
var bindFieldDriver string

// bindFieldKey is the script key of this test's expression table.
const bindFieldKey = "e2eb1f00"

const bindFieldExpressions = `[` +
	`[(car) => car.get().Model + " " + String(car.get().Year), ["s{Model:t,Year:i}"]]` + // 0: a text of the struct
	`]`

// bindFieldCar is the struct the page's signal holds.
type bindFieldCar struct {
	Model string
	Year  int
}

// bindFieldRenders counts the renders of the shard.
var bindFieldRenders atomic.Int32

// bindFieldEcho is a shard that takes the struct as its argument: each
// change of the signal renders it again.
var bindFieldEcho = ui.NewShard1("e2eBindField.echo", func(car rx.Signal[bindFieldCar]) templ.Component {
	return rawHTML(func(ctx context.Context) string {
		n := bindFieldRenders.Add(1)
		c := car.Get()
		return `<p id="echo">` + c.Model + " " + strconv.Itoa(c.Year) + " #" + strconv.Itoa(int(n)) + `</p>`
	})
})

// bindFieldPage binds two inputs to two fields of one struct signal, with a
// text of the struct and the shard.
func bindFieldPage() templ.Component {
	var car rx.Signal[bindFieldCar]
	body := rawHTML(func(ctx context.Context) string {
		car = rx.State(ctx, bindFieldCar{Model: "Golf", Year: 2020})
		var text strings.Builder
		_ = ref.TextRef(bindFieldKey+".0", "Golf 2020", car).Render(ctx, &text)
		return `<input id="model" type="text"` + attributes(ref.BindFieldRef(ctx, car, "Model")) + `>` +
			`<input id="year" type="number"` + attributes(ref.BindFieldRef(ctx, car, "Year")) + `>` +
			`<p id="text">` + text.String() + `</p>`
	})
	shard := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error { return bindFieldEcho.Component(car).Render(ctx, w) })
	head := rawHTML(func(context.Context) string {
		return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>BindField</title><script src="/e2e/recorder.js"></script>`
	})
	open := rawHTML(func(context.Context) string { return `</head><body>` })
	end := rawHTML(func(context.Context) string {
		return `<script type="module" src="/e2e/bindField.js"></script></body></html>`
	})
	return inOrder(head, ui.Scripts(), open, body, shard, end)
}

// TestBindFieldInTheBrowser types into two inputs bound to two fields of one
// struct signal in Chrome: the signal keeps both values, a text of the
// struct follows, and a shard that takes the struct is rendered again once
// per change.
func TestBindFieldInTheBrowser(t *testing.T) {
	gen.RegisterScript(bindFieldKey, bindFieldExpressions)
	bindFieldRenders.Store(0)
	mux := http.NewServeMux()
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", jsScript(recorder))
	mux.Handle("/e2e/bindField.js", jsScript(bindFieldDriver))
	mux.Handle("GET /{$}", ui.Page(func(*http.Request) templ.Component { return bindFieldPage() }))
	srv := httptest.NewServer(mux)
	defer srv.Close()

	seen := reactiveDump(t, srv.URL+"/")
	want := map[string]any{
		"ready": true, "start": []any{"Golf", "2020", "Golf 2020", "Golf 2020 #1"},
		"model":  []any{"Polo 2020", "Polo 2020 #2"},
		"year":   []any{"Polo 2021", "Polo 2021 #3"},
		"later":  "Polo 2021 #3",
		"errors": []any{},
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("saw %v, want %v", seen, want)
	}
}
