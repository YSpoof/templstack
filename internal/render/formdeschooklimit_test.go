package render

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"testing"
)

// A form whose direct uploads declare a hook limit (ui.DirectUpload's
// HookLimit) has a marker and a descriptor of ten members: TIMELIMIT and
// ACTION, null for the default and for none, then HOOKLIMIT, 0 for no
// limit, never a negative number. Without it nothing changes, byte for
// byte.
func TestFormDescriptorHookLimit(t *testing.T) {
	marshal := func(v any) string {
		raw, err := json.Marshal(v, json.FormatNilSliceAsNull(true))
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	cover := []string{"Cover"}
	for _, c := range []struct {
		d            FormDescriptor
		key          string
		marker, wire string
	}{
		// Without a hook limit: as before.
		{FormDescriptor{Name: "f", Direct: cover}, "", `["f",0,"",["Cover"]]`, `["f",false,0,["Cover"],null,null,null]`},
		{FormDescriptor{Name: "f", Direct: cover, TimeLimit: 300, Action: "/a"}, "", `["f",0,"",["Cover"],[],[],[],300,"/a"]`, `["f",false,0,["Cover"],null,null,null,300,"/a"]`},
		// With one: ten members.
		{FormDescriptor{Name: "f", Direct: cover, HookLimit: 120000}, "", `["f",0,"",["Cover"],[],[],[],null,null,120000]`, `["f",false,0,["Cover"],null,null,null,null,null,120000]`},
		{FormDescriptor{Name: "f", Direct: cover, HookLimit: -1}, "k", `["f",0,"k",["Cover"],[],[],[],null,null,0]`, `["f",false,0,["Cover"],null,null,null,null,null,0]`},
		{FormDescriptor{Name: "f", Direct: cover, Resources: []string{"r"}, TimeLimit: -1, Action: "/a", HookLimit: 5}, "", `["f",0,"",["Cover"],[],[],["r"],0,"/a",5]`, `["f",false,0,["Cover"],null,null,["r"],0,"/a",5]`},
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
		{`["f",false,0,["Cover"],null,null,null,null,null,0]`, true},
		{`["f",false,0,["Cover"],null,null,null,300,"/a",2147483647]`, true},
		{`["f",false,0,["Cover"],null,null,null,null,null,-1]`, false},
		{`["f",false,0,["Cover"],null,null,null,null,null,2147483648]`, false},
		{`["f",false,0,["Cover"],null,null,null,null,null,1.5]`, false},
		{`["f",false,0,["Cover"],null,null,null,null,null,"5"]`, false},
		{`["f",false,0,["Cover"],null,null,null,null,null,null]`, false},
		{`["f",false,0,["Cover"],null,null,null,-1,null,5]`, false},
		{`["f",false,0,["Cover"],null,null,null,null,"a",5]`, false},
		{`["f",false,0,["Cover"],null,null,null,null,1,5]`, false},
		{`["f",false,0,["Cover"],null,null,null,null,null,5,1]`, false},
	} {
		if got := formDescriptorsOK([]jsontext.Value{jsontext.Value(c.entry)}); got != c.ok {
			t.Errorf("%s: %v, want %v", c.entry, got, c.ok)
		}
	}
}
