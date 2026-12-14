package ref_test

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"html"
	"os"
	"regexp"
	"strings"
	"testing"

	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// markerForm is how the browser splits a marker: kind, name, payload.
var markerForm = regexp.MustCompile(`^([a-z]) (\S+) ([\s\S]*)$`)

// Every valid class name of the shared table survives the round trip: the
// class attribute and the data-ts-* marker, written with attribute
// escaping and decoded as the browser does, give the name back, in the
// class list and as the marker's name field. Every invalid one panics.
func TestClassNameRoundTrip(t *testing.T) {
	data, err := os.ReadFile("../../browser/testdata/names.json")
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		ClassNames []struct {
			Value string `json:"value"`
			Valid bool   `json:"valid"`
		} `json:"classNames"`
	}
	if err := json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	ctx := ui.NewContext(context.Background())
	attr := func(html, name string) (string, bool) {
		m := regexp.MustCompile(` ` + regexp.QuoteMeta(name) + `="([^"]*)"`).FindStringSubmatch(html)
		if m == nil {
			return "", false
		}
		return m[1], true
	}
	var valid strings.Builder
	for _, c := range table.ClassNames {
		if !c.Valid {
			func() {
				defer func() {
					if recover() == nil {
						t.Errorf("%q: no panic for an invalid name", c.Value)
					}
				}()
				ref.ClassRef(ctx, "", ref.Toggle(c.Value, "0000000a.0", true))
			}()
			continue
		}
		valid.WriteString(c.Value)
		var buf, scripts bytes.Buffer
		if err := templruntime.RenderAttributes(ctx, &buf, &scripts, "p", ref.ClassRef(ctx, "static0", ref.Toggle(c.Value, "0000000a.0", true))); err != nil {
			t.Fatal(err)
		}
		class, ok := attr(buf.String(), "class")
		if got := html.UnescapeString(class); !ok || got != "static0 "+c.Value {
			t.Errorf("%q: class %q, want %q", c.Value, got, "static0 "+c.Value)
		}
		value, ok := attr(buf.String(), "data-ts-0000000a.0")
		marker := html.UnescapeString(value)
		if render.MarkerTokens {
			_, marker, _ = strings.Cut(marker, " ")
		}
		m := markerForm.FindStringSubmatch(marker)
		if !ok || m == nil || m[1] != "c" || m[2] != c.Value {
			t.Errorf("%q: marker %q (in %s), want kind c and the name", c.Value, marker, buf.String())
		}
	}
	// The table covers every character the widened rule added.
	for _, r := range "!#$&()*+,;=>?@^{|}~" {
		if !strings.ContainsRune(valid.String(), r) {
			t.Errorf("no valid name of the table holds %q", r)
		}
	}
	for _, name := range []string{"2xl:flex", "data-[state=open]:block", "bg-[#fff]", "w-[calc(100%-1rem)]", "!p-4", "*:p-2", "@md:flex", "[&>p]:mt-2", "md:hover:bg-red-500/50"} {
		if !strings.Contains(valid.String(), name) {
			t.Errorf("the table lacks %q", name)
		}
	}
}
