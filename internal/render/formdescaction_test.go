package render

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"strings"
	"testing"
)

// A form declared with ui.Action has a marker of nine members and a
// descriptor of nine: the time limit, null for the default and 0 for none,
// then the action as declared. A form without one keeps its marker and descriptor as they were,
// byte for byte.
func TestFormDescriptorAction(t *testing.T) {
	marshal := func(v any) string {
		raw, err := json.Marshal(v, json.FormatNilSliceAsNull(true))
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	for _, c := range []struct {
		d            FormDescriptor
		key          string
		marker, wire string
	}{
		// Without an action: as before.
		{FormDescriptor{Name: "f"}, "", `["f"]`, `["f",false,0,null,null,null,null]`},
		{FormDescriptor{Name: "f", Shards: []string{"s"}, TimeLimit: 300}, "k", `["f",0,"k",[],[],["s"],[],300]`, `["f",false,0,null,null,["s"],null,300]`},
		// With one: nine members, the default limit written as null, no
		// limit as 0, never a negative number.
		{FormDescriptor{Name: "f", Action: "/"}, "", `["f",0,"",[],[],[],[],null,"/"]`, `["f",false,0,null,null,null,null,null,"/"]`},
		{FormDescriptor{Name: "f", Action: "/?save", TimeLimit: -1, Multipart: true, Limit: 9}, "k", `["f",9,"k",[],[],[],[],0,"/?save"]`, `["f",true,9,null,null,null,null,0,"/?save"]`},
		{FormDescriptor{Name: "f", Action: "/a", TimeLimit: 300}, "", `["f",0,"",[],[],[],[],300,"/a"]`, `["f",false,0,null,null,null,null,300,"/a"]`},
	} {
		if got := marshal(c.d.Marker(c.key)); got != c.marker {
			t.Errorf("%+v: marker %s, want %s", c.d, got, c.marker)
		}
		if got := marshal(c.d.Wire()); got != c.wire {
			t.Errorf("%+v: descriptor %s, want %s", c.d, got, c.wire)
		}
		if !formDescriptorsOK([]jsontext.Value{jsontext.Value(c.wire)}) {
			t.Errorf("%s refused", c.wire)
		}
	}
	for _, c := range []struct {
		entry string
		ok    bool
	}{
		{`["f",false,0,null,null,null,null,null,"/"]`, true},
		{`["f",false,0,null,null,null,null,0,"/"]`, true},
		{`["f",false,0,null,null,null,null,300,"/a/b?x=1"]`, true},
		{`["f",false,0,null,null,null,null,-1,"/"]`, false},
		{`["f",false,0,null,null,null,null,null]`, false},
		{`["f",false,0,null,null,null,null,"/"]`, false},
		{`["f",false,0,null,null,null,null,-2,"/"]`, false},
		{`["f",false,0,null,null,null,null,0,""]`, false},
		{`["f",false,0,null,null,null,null,0,"a"]`, false},
		{`["f",false,0,null,null,null,null,0,"//evil.example/"]`, false},
		{`["f",false,0,null,null,null,null,0,"/\\evil.example/"]`, false},
		{`["f",false,0,null,null,null,null,0,"https://evil.example/"]`, false},
		{`["f",false,0,null,null,null,null,0,"/a#b"]`, false},
		{`["f",false,0,null,null,null,null,0,"/a b"]`, false},
		{`["f",false,0,null,null,null,null,0,1]`, false},
		{`["f",false,0,null,null,null,null,0,"/",1,2]`, false},
		// The browser's timer holds 2^31-1 ms at most, as for TIMELIMIT
		// alone.
		{`["f",false,0,null,null,null,null,2147483647,"/"]`, true},
		{`["f",false,0,null,null,null,null,2147483648,"/"]`, false},
		{`["f",false,0,null,null,null,null,2147483647]`, true},
		{`["f",false,0,null,null,null,null,2147483648]`, false},
	} {
		if got := formDescriptorsOK([]jsontext.Value{jsontext.Value(c.entry)}); got != c.ok {
			t.Errorf("%s: %v, want %v", c.entry, got, c.ok)
		}
	}
}

// A fixed action as a marker or a descriptor carries it is at most
// MaxDestination bytes of printable ASCII.
func TestValidFixedActionBounds(t *testing.T) {
	for _, c := range []struct {
		action string
		ok     bool
	}{
		{"/" + strings.Repeat("a", MaxDestination-1), true},
		{"/" + strings.Repeat("a", MaxDestination), false},
		{"/~", true},
		{"/é", false},
		{"/caf\xc3\xa9", false},
		{"/a\x7f", false},
		{"/a\x00", false},
		{"/a\x80", false},
	} {
		if got := ValidFixedAction(c.action); got != c.ok {
			t.Errorf("ValidFixedAction(%q) = %v, want %v", c.action, got, c.ok)
		}
	}
}
