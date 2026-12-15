package pagetest

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/templgen/stocktest"
	"github.com/yspoof/templstack/ui"
)

// rows are the <p> rows of TextSpaces, by id.
var rows = regexp.MustCompile(`(?s)<p id="(\w+)">(.*?)</p>`)

// TestTextSpacesAsStock renders the templates of textspace.templ as
// templstack generate writes them and as templ's own generator does, for
// each value of their arguments, and requires the same text in each row:
// the reactive texts write the spaces templ writes around a plain
// expression.
func TestTextSpacesAsStock(t *testing.T) {
	render := func(c templ.Component) string {
		var b strings.Builder
		if err := c.Render(ui.NewContext(context.Background()), &b); err != nil {
			t.Fatal(err)
		}
		return comments.ReplaceAllString(b.String(), "")
	}
	for _, ok := range []bool{true, false} {
		for _, k := range []int{1, 2, 3} {
			args := fmt.Sprintf("ok %v, k %d", ok, k)
			got := rows.FindAllStringSubmatch(render(TextSpaces(ok, k, "l")), -1)
			want := rows.FindAllStringSubmatch(render(stocktest.TextSpaces(ok, k, "l")), -1)
			if len(got) != len(want) || len(got) < 20 {
				t.Fatalf("%s: %d rows, templ %d", args, len(got), len(want))
			}
			for i := range got {
				if got[i][0] != want[i][0] {
					t.Errorf("%s, %s: %q, templ %q", args, want[i][1], got[i][2], want[i][2])
				}
			}
		}
		if got, want := render(TextTop(ok, "l")), render(stocktest.TextTop(ok, "l")); got != want {
			t.Errorf("ok %v, top: %q, templ %q", ok, got, want)
		}
	}
}
