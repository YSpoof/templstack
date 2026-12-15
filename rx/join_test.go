package rx_test

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"github.com/a-h/templ"

	. "github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// Join keeps the attributes of every part in order, and a nil part adds
// nothing.
func TestJoinOrder(t *testing.T) {
	got := Join(templ.OrderedAttributes{{Key: "a", Value: "1"}, {Key: "b", Value: "2"}}, nil, templ.OrderedAttributes{{Key: "c", Value: true}}).Items()
	want := []templ.KeyValue[string, any]{{Key: "a", Value: "1"}, {Key: "b", Value: "2"}, {Key: "c", Value: true}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if items := Join().Items(); len(items) != 0 {
		t.Errorf("Join() holds %v", items)
	}
}

// Two refs among the parts fail the render, naming both by identity and
// not showing the render's token; one ref passes.
func TestJoinTwoRefs(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	own, forwarded := Ref(ctx).Attr(), Ref(ctx).Attr()
	if items := Join(own, templ.OrderedAttributes{{Key: "title", Value: "x"}}).Items(); len(items) != 2 {
		t.Errorf("one ref: %v", items)
	}
	token, _, _ := strings.Cut(own.Items()[0].Value.(string), " ")
	defer func() {
		if msg, _ := recover().(string); !strings.Contains(msg, "refs 0 and 1 on one element") || strings.Contains(msg, token) {
			t.Errorf("panic %q, token %q", msg, token)
		}
	}()
	Join(own, forwarded).Items()
}
