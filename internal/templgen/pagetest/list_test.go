package pagetest

import (
	"context"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render/rendertest"
	"github.com/yspoof/templstack/ui"
)

// listKey is the expression table of list.templ.
const listKey = "1681c555"

func renderList(t *testing.T, n int) string {
	t.Helper()
	rows := make([]ListRow, n)
	for i := range rows {
		rows[i] = ListRow{ID: i + 1, Name: "Row name", Owner: "Owner of the row", Mail: "owner@example.com",
			Status: "active", Price: 12345, Stock: 67, Rating: 4.5}
	}
	var b strings.Builder
	if err := List(rows).Render(ui.NewContext(context.Background()), &b); err != nil {
		t.Fatal(err)
	}
	return rendertest.MaskTokens(b.String())
}

// TestListCapturesID: the markers of a row whose handler and class toggle
// read r.ID carry the id, not the row.
func TestListCapturesID(t *testing.T) {
	withTokens(t, false)
	page := renderList(t, 1)
	for _, want := range []string{
		` data-ts-` + listKey + `.0="e click [[0,&#34;i&#34;,&#34;0&#34;],&#34;1&#34;]"`,
		` data-ts-` + listKey + `.1="c on [[0,&#34;i&#34;,&#34;0&#34;],&#34;1&#34;]"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("no %s in\n%s", want, page)
		}
	}
	if strings.Contains(page, "Owner of the row") {
		t.Errorf("a marker carries the row:\n%s", page)
	}
}

// TestListSize: a page of 100 rows of eight fields is 17784 bytes.
// Capturing the row whole, as before the fields read were captured, gave
// 69984 bytes.
func TestListSize(t *testing.T) {
	withTokens(t, false)
	const most = 18000
	if n := len(renderList(t, 100)); n > most {
		t.Errorf("a page of 100 rows is %d bytes, more than %d", n, most)
	} else {
		t.Logf("a page of 100 rows is %d bytes", n)
	}
}
