package render

import (
	"encoding/json/jsontext"
	"testing"
)

// A descriptor of eight members holds a time limit last: whole
// milliseconds from 1 to 2^31-1, or 0 for none; never a negative number.
func TestFormDescriptorTimeLimit(t *testing.T) {
	for _, c := range []struct {
		entry string
		ok    bool
	}{
		{`["f",false,0,null,null,null,null]`, true},
		{`["f",false,0,null,null,null,null,300]`, true},
		{`["f",true,5,null,null,["s"],null,0]`, true},
		{`["f",false,0,null,null,null,null,2147483647]`, true},
		{`["f",false,0,null,null,null,null,-1]`, false},
		{`["f",false,0,null,null,null,null,2147483648]`, false},
		{`["f",false,0,null,null,null,null,-2]`, false},
		{`["f",false,0,null,null,null,null,1.5]`, false},
		{`["f",false,0,null,null,null,null,"300"]`, false},
		{`["f",false,0,null,null,null,null,300,1]`, false},
	} {
		if got := formDescriptorsOK([]jsontext.Value{jsontext.Value(c.entry)}); got != c.ok {
			t.Errorf("%s: %v, want %v", c.entry, got, c.ok)
		}
	}
	d := FormDescriptor{Name: "f", Resources: []string{"r"}, TimeLimit: 300}
	if got := d.Marker("k"); len(got) != 8 || got[7] != int64(300) {
		t.Errorf("marker %v", got)
	}
}
