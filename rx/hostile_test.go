package rx_test

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"html"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// hostileText is a captured value, as a visitor wrote it, that would end a
// comment, an attribute, an element or a script if it were written as it
// is.
const hostileText = `--></script><!--<img src=x onerror=alert(1)>"'&` + "`${x}  \x00\r\n"

// A captured value travels in a marker's payload: inside a comment for a
// reactive text, inside an attribute's value for a binding. Whatever it
// holds, the comment ends where the framework ends it, the attribute's
// value where its quote ends it, nothing reads as a tag, and the browser
// decodes the value it was.
func TestHostilePayloads(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	decoded := func(payload string) string {
		t.Helper()
		var captures []string
		if err := json.Unmarshal([]byte(payload), &captures); err != nil || len(captures) != 1 {
			t.Fatalf("the payload %q does not decode: %v", payload, err)
		}
		return captures[0]
	}

	// The comment marker: its payload, then the text shown.
	text := render(t, ctx, ref.TextRef("0000000a.1", hostileText, hostileText))
	parts := regexp.MustCompile(`(?s)^<!--ts\$ \S+ 0000000a\.1 (.*?)-->(.*)<!--/ts\$ \S+-->$`).FindStringSubmatch(text)
	if parts == nil {
		t.Fatalf("no reactive text: %q", text)
	}
	if payload := parts[1]; strings.ContainsAny(payload, "<>-&") || decoded(payload) != hostileText {
		t.Errorf("comment payload %q", payload)
	}
	if shown := parts[2]; strings.ContainsAny(shown, "<>") || html.UnescapeString(shown) != hostileText {
		t.Errorf("text shown %q", shown)
	}
	if strings.Count(text, "<") != 2 || strings.Count(text, "-->") != 2 {
		t.Errorf("the comments do not end where the framework ends them: %q", text)
	}

	// The attribute marker, beside the attribute's own value.
	attrs := attrsIn(t, ctx, ref.AttrRef(ctx, "title", "0000000a.2", hostileText, hostileText))
	parts = regexp.MustCompile(`(?s)^ title="([^"]*)" data-ts-0000000a\.2="\S+ b title ([^"]*)"$`).FindStringSubmatch(attrs)
	if parts == nil {
		t.Fatalf("the attributes do not end at their quotes: %q", attrs)
	}
	if strings.ContainsAny(attrs, "<>") || html.UnescapeString(parts[1]) != hostileText || decoded(html.UnescapeString(parts[2])) != hostileText {
		t.Errorf("attributes %q", attrs)
	}
}

// Invalid UTF-8 in a captured value never reaches the page as it is: the
// render fails, or writes the replacement character.
func TestInvalidUTF8Payload(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	var buf bytes.Buffer
	err := ref.TextRef("0000000a.1", "x", "a\xffb\xc0").Render(ctx, &buf)
	if err == nil && (!utf8.Valid(buf.Bytes()) || !bytes.Contains(buf.Bytes(), []byte("[\"a�b�\"]"))) {
		t.Errorf("invalid UTF-8 written: %q", buf.String())
	}
}
