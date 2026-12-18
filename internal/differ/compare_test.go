package differ

import (
	"regexp"
	"strings"
	"testing"
)

// The comparison finds what it is for: a changed text, a shifted block or
// marker reference, shifted state identities, another element kept as the
// same node, another title; payloads that differ by design are equal.
func TestDifferCompare(t *testing.T) {
	server := &snap{
		Raw:    `<!--ts% T 1a2b.0 [[0]]--><p data-ts-1a2b.1="T e click [[0]]">1</p><!--/ts% T ["0:1","0:2"]-->`,
		Markup: text(`<p>1</p>`), Title: "Page", Path: "/p",
	}
	for _, c := range []struct {
		name, want string
		browser    snap
	}{
		{"payloads only", "", snap{Raw: `<!--ts% T 1a2b.0 @0--><p data-ts-1a2b.1="T e click @1">1</p><!--/ts% T ["0:1","0:2"]-->`, Markup: text(`<p>1</p>`), Title: "Page", Path: "/p"}},
		{"text", "markup at byte 3", snap{Raw: server.Raw, Markup: text(`<p>2</p>`), Title: "Page", Path: "/p"}},
		{"block reference", "ids structure", snap{Raw: `<!--ts% T 1a2b.9 @0--><p data-ts-1a2b.1="T e click @1">1</p><!--/ts% T ["0:1","0:2"]-->`, Markup: text(`<p>1</p>`), Title: "Page", Path: "/p"}},
		{"marker kind", "ids structure", snap{Raw: `<!--ts% T 1a2b.0 @0--><p data-ts-1a2b.1="T e input @1">1</p><!--/ts% T ["0:1","0:2"]-->`, Markup: text(`<p>1</p>`), Title: "Page", Path: "/p"}},
		{"state identities", "ids state identities", snap{Raw: `<!--ts% T 1a2b.0 @0--><p data-ts-1a2b.1="T e click @1">1</p><!--/ts% T ["0:2","0:3"]-->`, Markup: text(`<p>1</p>`), Title: "Page", Path: "/p"}},
		{"kept nodes", "ids kept nodes", snap{Raw: server.Raw, Markup: server.Markup, Title: "Page", Path: "/p", Kept: []string{"panel"}}},
		{"title", "title server", snap{Raw: server.Raw, Markup: server.Markup, Title: "Other", Path: "/p"}},
	} {
		got := differs(server, &c.browser)
		if c.want == "" && got != "" || c.want != "" && !strings.HasPrefix(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	// A field marker's capture: the table's reference on the server, inline
	// in the browser; its path and id still count.
	field := func(capture, path string) *snap {
		return &snap{Raw: `<input name="A" data-ts-field="T [` + capture + `,&quot;` + path + `&quot;,&quot;ts:f:A&quot;]">`, Markup: text(`<input name="A">`)}
	}
	for _, c := range []struct {
		name, want string
		browser    *snap
	}{
		{"field capture", "", field(`[&quot;f&quot;,{&quot;A&quot;:&quot;x, &quot;}]`, "A")},
		{"field path", "ids structure", field(`[&quot;f&quot;,{}]`, "B")},
	} {
		got := differs(field(`&quot;f&quot;`, "A"), c.browser)
		if c.want == "" && got != "" || c.want != "" && !strings.HasPrefix(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

// A kept element holds the token of the render it came with, on either
// side: the comparison does not tell the tokens apart.
func TestDifferKeptToken(t *testing.T) {
	server := &snap{Raw: `<aside id="panel" data-templstack-keep="ABCDEFGHIJKLMNOPQRSTUVWXYZ"></aside>`, Markup: text(`<aside id="panel"></aside>`), Kept: []string{"panel"}}
	browser := &snap{Raw: `<aside id="panel" data-templstack-keep="234567ABCDEFGHIJKLMNOPQRST"></aside>`, Markup: server.Markup, Kept: []string{"panel"}}
	if markup, ids, title := compareSnaps(server, browser); markup+ids+title != "" {
		t.Errorf("kept token: %q %q %q, want equal", markup, ids, title)
	}
}

// prefixed returns name and difference, or "" for no difference.
func prefixed(name, difference string) string {
	if difference == "" {
		return ""
	}
	return name + " " + difference
}

// The attributes of an element compare as a set: the same ones in another
// order are equal, in the markup and in the structure; another value, a
// missing attribute or an extra one still differ.
func TestDifferAttributeOrder(t *testing.T) {
	snapOf := func(attrs string) *snap {
		markup := regexp.MustCompile(` data-ts-[^ ]+="[^"]*"`).ReplaceAllString(attrs, "") // the development check's markup has no markers
		return &snap{Raw: `<!--ts# T s 1 P--><p` + attrs + `>x</p>`, Markup: text(`<p` + markup + `>x</p>`)}
	}
	server := snapOf(` hidden="" data-ts-1a2b.1="T e click [[0]]" class="a"`)
	for _, c := range []struct {
		name, attrs string
		equal       bool
	}{
		{"another order", ` class="a" data-ts-1a2b.1="T e click @1" hidden=""`, true},
		{"another value", ` data-ts-1a2b.1="T e click @1" hidden="" class="b"`, false},
		{"missing", ` data-ts-1a2b.1="T e click @1" class="a"`, false},
		{"extra", ` data-ts-1a2b.1="T e click @1" hidden="" class="a" id="p"`, false},
	} {
		markup, ids, title := compareSnaps(server, snapOf(c.attrs))
		if got := markup+ids+title == ""; got != c.equal {
			t.Errorf("%s: equal %v, want %v (%q %q)", c.name, got, c.equal, markup, ids)
		}
	}
	for in, want := range map[string]string{
		`<a b="1" a="2"><!-- <z y x> --><br c a/></a>`:   `<a a="2" b="1"><!-- <z y x> --><br a c/></a>`,
		`<script b a>if (a<b) x = "<p z a>"</script>`:    `<script a b>if (a<b) x = "<p z a>"</script>`,
		`<i title="a > b" data-x="<q b a>" lang=""></i>`: `<i data-x="<q b a>" lang="" title="a > b"></i>`,
	} {
		if got := sortedAttributes(in); got != want {
			t.Errorf("sortedAttributes(%q) = %q, want %q", in, got, want)
		}
	}
}
