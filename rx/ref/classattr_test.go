package ref_test

import (
	"context"
	"encoding/json/v2"
	"os"
	"strings"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"
)

// classItem is an item of class={ ... } in browser/testdata/classes.json:
// a string, a []string, a templ.KV(string, bool) or a templ.Classes call of
// items, by the field set.
type classItem struct {
	S       *string     `json:"s"`
	SS      []string    `json:"ss"`
	KV      []any       `json:"kv"`
	Classes []classItem `json:"classes"`
}

// value returns the item as the Go value the template's expression gives.
func (c classItem) value() any {
	switch {
	case c.S != nil:
		return *c.S
	case c.SS != nil:
		return c.SS
	case c.KV != nil:
		return templ.KV(c.KV[0].(string), c.KV[1].(bool))
	}
	items := make([]any, len(c.Classes))
	for i, item := range c.Classes {
		items[i] = item.value()
	}
	return templ.Classes(items...)
}

// The class attribute of the shared table's cases (browser/testdata/
// classes.json, which browser/test/blockRender.cls.test.mjs checks the
// browser's cls against) is what templ's generated code writes for <p
// class={ ITEMS }></p>, byte for byte.
func TestClassAttributeTwins(t *testing.T) {
	data, err := os.ReadFile("../../browser/testdata/classes.json")
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		Cases []struct {
			Name   string      `json:"name"`
			Items  []classItem `json:"items"`
			Server string      `json:"server"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, c := range table.Cases {
		// What templ generates for class={ ... } (generator.go
		// writeExpressionAttributeValueClass): the items as a []any, their
		// CSS written before the element, the names resolved and escaped.
		items := make([]any, len(c.Items))
		for i, item := range c.Items {
			items[i] = item.value()
		}
		var b, css strings.Builder
		if err := templ.RenderCSSItems(ctx, &css, items...); err != nil {
			t.Fatal(err)
		}
		v, err := templruntime.NewAttributeExpression(templ.CSSClasses(items).String()).Resolve(ctx)
		if err != nil {
			t.Fatal(err)
		}
		b.WriteString(`<p class="` + v + `"></p>`)
		if got := css.String() + b.String(); got != c.Server {
			t.Errorf("%s:\ngot  %s\nwant %s", c.Name, got, c.Server)
		}
	}
}
