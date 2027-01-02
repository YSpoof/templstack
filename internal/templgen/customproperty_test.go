package templgen

import (
	"strconv"
	"strings"
	"testing"
)

// A custom property name that holds a character a style declaration could
// end on, a space, a colon or a quote is refused at generation, with the
// rule of a property name: the generator never writes it into a style.
func TestCustomPropertyNameRefused(t *testing.T) {
	for _, name := range []string{"--a;b", "--a b", "--a:b", `--a"b`, "--a'b"} {
		t.Run(name, func(t *testing.T) {
			dir := tempModule(t, map[string]string{
				"page/page.templ": "package page\n\nimport . \"github.com/yspoof/templstack/rx\"\n\n" +
					"templ Page() {\n\t{{ on := State(ctx, true) }}\n\t<p { Style(\"\", " + strconv.Quote(name) + ", If(on.Get(), \"red\", \"\"))... }></p>\n}\n",
			})
			_, _, err := sharedRun().Package(dir + "/page")
			if err == nil {
				t.Fatal("generated, want an error")
			}
			want := strconv.Quote(name) + " is not a valid property name: " + styleToggles.rule
			if !strings.Contains(err.Error(), want) {
				t.Errorf("error %q, want it to hold %q", err, want)
			}
		})
	}
}
