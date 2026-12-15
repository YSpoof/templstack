package ref

import (
	"fmt"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// Beside passes on the attributes of its value and panics, when templ reads
// them, on one named as a managed attribute in any case.
func TestBeside(t *testing.T) {
	for _, c := range []struct {
		attrs   templ.Attributer
		managed []string
		panic   string // a part of the message, or "" for none
	}{
		{templ.Attributes{"title": "t"}, []string{"class", "style"}, ""},
		{templ.OrderedAttributes{}, []string{"class"}, ""},
		{templ.Attributes{"class": "x"}, []string{"class"}, "rx.Class: the attributes spread on <button> carry class, which Class manages here: pass classes as a component parameter and give them to Class, or set them on an element around it"},
		{templ.Attributes{"CLASS": "x"}, []string{"class"}, "carry class, which Class manages"},
		{templ.Attributes{"Style": "color: red"}, []string{"class", "style"}, "rx.Style: the attributes spread on <button> carry style, which Style manages here: pass styles as a component parameter and give them to Style"},
		{templ.Attributes{"style": "color: red"}, []string{"class"}, ""},
	} {
		got := func() (msg string) {
			defer func() {
				if r := recover(); r != nil {
					msg = fmt.Sprint(r)
				}
			}()
			if items := Beside("button", c.attrs, c.managed...).Items(); len(items) != len(c.attrs.Items()) {
				return fmt.Sprintf("items %v", items)
			}
			return ""
		}()
		if c.panic == "" && got != "" || !strings.Contains(got, c.panic) {
			t.Errorf("%v beside %v: %q, want %q", c.attrs, c.managed, got, c.panic)
		}
	}
}

// Beside reads a deferred value only when templ asks for its attributes.
func TestBesideDeferred(t *testing.T) {
	builds := 0
	d := &deferred{build: func() templ.OrderedAttributes {
		builds++
		return templ.OrderedAttributes{{Key: "data-ts-k.0", Value: "e click x"}}
	}}
	b := Beside("button", d, "class")
	if builds != 0 {
		t.Fatal("built before the spread")
	}
	if items := b.Items(); len(items) != 1 || builds != 1 {
		t.Errorf("items %v after %d builds", items, builds)
	}
}
