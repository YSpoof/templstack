package ui

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render/rendertest"
)

// shardNilArgs takes an optional string and an optional int.
var shardNilArgs = NewShard2("uiShardTest.nilArgs", func(s *string, n *int) templ.Component {
	return counted(text(fmt.Sprintf("<p>%v %v</p>", s == nil, n == nil)))
})

// shardNilFlags takes an optional bool and an optional float.
var shardNilFlags = NewShard2("uiShardTest.nilFlags", func(b *bool, f *float64) templ.Component {
	return counted(text(fmt.Sprintf("<p>%v %v</p>", b == nil, f == nil)))
})

// placed renders c as a page and returns the page and its one shard
// placement: name, instance, the argument word, and the content up to the
// end comment.
func placed(t *testing.T, c templ.Component) (name, instance, word, content string) {
	t.Helper()
	withTokens(t, false)
	rw := httptest.NewRecorder()
	Page(func(*http.Request) templ.Component { return c }).ServeHTTP(rw, httptest.NewRequest(http.MethodGet, "/", nil))
	html := rendertest.Inline(rw.Body.String(), "")
	starts := shardStart.FindAllStringSubmatchIndex(html, -1)
	if len(starts) != 1 {
		t.Fatalf("%d shard comments in %s", len(starts), html)
	}
	m := starts[0]
	return html[m[4]:m[5]], html[m[6]:m[7]], html[m[8]:m[9]], shardContent(t, html, m[1])
}

// A shard whose parameters are optional values takes the literal nil in
// its call as it takes a typed nil pointer: the placement renders, its
// argument word is null for each nil and byte for byte the word of the same
// call with typed nil variables (a value that is set travels as its scalar),
// and the shard's request with that word answers the content the placement
// holds.
func TestShardLiteralNil(t *testing.T) {
	var noString *string
	var noInt *int
	var noBool *bool
	var noFloat *float64
	str, number, yes, half := "a", 3, true, 1.5
	for _, c := range []struct {
		name         string
		literal      templ.Component
		typed        templ.Component
		word, answer string
	}{
		{"both", shardNilArgs.Component(nil, nil), shardNilArgs.Component(noString, noInt), `[null,null]`, "<p>true true</p>"},
		{"string", shardNilArgs.Component(nil, &number), shardNilArgs.Component(noString, &number), `[null,"3"]`, "<p>true false</p>"},
		{"int", shardNilArgs.Component(&str, nil), shardNilArgs.Component(&str, noInt), `["a",null]`, "<p>false true</p>"},
		{"bool and float", shardNilFlags.Component(nil, nil), shardNilFlags.Component(noBool, noFloat), `[null,null]`, "<p>true true</p>"},
		{"bool", shardNilFlags.Component(nil, &half), shardNilFlags.Component(noBool, &half), `[null,"1.5"]`, "<p>true false</p>"},
		{"float", shardNilFlags.Component(&yes, nil), shardNilFlags.Component(&yes, noFloat), `[true,null]`, "<p>false true</p>"},
	} {
		name, instance, word, content := placed(t, c.literal)
		_, _, typedWord, typedContent := placed(t, c.typed)
		if word != c.word || word != typedWord || content != typedContent || !strings.Contains(content, c.answer) {
			t.Errorf("%s: literal word %s, typed word %s, want %s; content %q, typed %q", c.name, word, typedWord, c.word, content, typedContent)
		}
		rw := postShard(name, `{"instance":"`+instance+`","args":`+word+`,"signals":{}}`, nil)
		if got := rendertest.Inline(rw.Body.String(), ""); rw.Code != http.StatusOK || got != content {
			t.Errorf("%s: request %d %q, the placement holds %q", c.name, rw.Code, got, content)
		}
	}
}
