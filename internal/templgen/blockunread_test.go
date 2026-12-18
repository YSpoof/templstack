package templgen

import (
	"fmt"
	"strings"
	"testing"
)

// unreadStops are blocks whose capture holds a field they never read, Email,
// which would travel in the block's comment: each stops (blockpublic.go),
// wherever the capture is read from: a row, a handler in a row, a nested
// struct, a function given to a component, a component
// that reads another field. (A pointer or a map of structs stops in the
// translator.)
var unreadStops = []string{
	// A row shows one field.
	"<ul>\n\t\t\tfor _, m := range members {\n\t\t\t\t<li>{ m.Name }</li>\n\t\t\t}\n\t\t</ul>",
	// A handler in a row reads one field, and hands only that field.
	"<ul>\n\t\t\tfor _, m := range members {\n\t\t\t\t<li { on.Click(func() { picked.Set(m.Name) })... }>{ m.Name }</li>\n\t\t\t}\n\t\t</ul>",
	// A handler hands a builtin's result and a conversion: neither hands the
	// struct.
	"<ul>\n\t\t\tfor _, m := range members {\n\t\t\t\t<li { on.Click(func() { picked.Set(m.Name + string(rune(len(members)))) })... }>x</li>\n\t\t\t}\n\t\t</ul>",
	// A function of the package reads one field.
	"<ul>\n\t\t\tfor _, m := range members {\n\t\t\t\t<li>{ label(m) }</li>\n\t\t\t}\n\t\t</ul>",
	// A component of the package reads one field.
	"<ul>\n\t\t\tfor _, m := range members {\n\t\t\t\t@card(m)\n\t\t\t}\n\t\t</ul>",
	// A struct inside a struct, used whole by a function that reads one
	// field of each.
	"<p>{ lead(team) }</p>",
	// A function literal given to a component reads one field.
	"<ul>\n\t\t\tfor _, m := range members {\n\t\t\t\t@shown(m, func(m Member) string { return m.Name })\n\t\t\t}\n\t\t</ul>",
	// Only the count of the list is shown.
	"<p>{ len(members) }</p>",
}

const unreadHead = `package p

import (
	"github.com/yspoof/templstack/on"
	. "github.com/yspoof/templstack/rx"
)

type Member struct {
	Name  string
	Email string
}

type Team struct {
	Name string
	Lead Member
}

func label(m Member) string { return m.Name }

func lead(t Team) string { return t.Name + t.Lead.Name }

templ card(m Member) {
	<li>{ m.Name }</li>
}

templ shown(m Member, text func(Member) string) {
	<li>{ text(m) }</li>
}
`

// Every block of unreadStops stops, naming the field: no block is built, so
// no comment of the page holds an email.
func TestBlockUnreadStops(t *testing.T) {
	var b strings.Builder
	b.WriteString(unreadHead)
	lines := make([]int, len(unreadStops))
	for i, body := range unreadStops {
		fmt.Fprintf(&b, "\ntempl T%d(members []Member, team Team) {\n\t{{ show := State(ctx, true) }}\n\t{{ picked := State(ctx, \"\") }}\n", i)
		lines[i] = strings.Count(b.String(), "\n") + 1
		fmt.Fprintf(&b, "\tif show.Get() || picked.Get() == \"\" {\n\t\t%s\n\t}\n}\n", body)
	}
	_, files, warnings := generateSource(t, "unread.templ", b.String())
	for i, body := range unreadStops {
		at := fmt.Sprintf("unread.templ:%d:", lines[i])
		found := ""
		for _, w := range warnings {
			if text := w.Error(); strings.Contains(text, at) && strings.Contains(text, "the browser cannot render it again because its body ") {
				found = text
			}
		}
		switch {
		case found == "":
			t.Errorf("T%d: %s builds; its capture's emails would be in the page", i, body)
		case !strings.Contains(found, "Email"):
			t.Errorf("T%d: %s stops, but not for the unread field:\n%s", i, body, found)
		}
	}
	if out := string(files["unread_templ.go"]); strings.Contains(out, "BlockOpen") {
		t.Errorf("a block with an unread field is built:\n%s", out[strings.Index(out, "RegisterScript"):])
	}
}

// A block that reads a struct only by its fields captures those fields, not
// the struct: the page holds what the block shows.
func TestBlockCapturesFieldsRead(t *testing.T) {
	_, files, warnings := generateSource(t, "fields.templ", unreadHead+`
templ Page(team Team) {
	{{ show := State(ctx, true) }}
	if show.Get() {
		<p { on.Click(func() { show.Set(false) })... }>{ team.Name } { team.Lead.Name }</p>
	}
}
`)
	if len(warnings) > 0 {
		t.Fatal(warnings)
	}
	out := string(files["fields_templ.go"])
	if !strings.Contains(out, "BlockOpen(ctx, templ_7745c5c3_Buffer, ") || !strings.Contains(out, ", show, team.Name, team.Lead.Name)") {
		t.Errorf("the block does not capture team.Name and team.Lead.Name alone:\n%s", out)
	}
	if strings.Contains(out[strings.Index(out, "RegisterScript"):], "Email") {
		t.Errorf("the block's table names Email:\n%s", out[strings.Index(out, "RegisterScript"):])
	}
}
