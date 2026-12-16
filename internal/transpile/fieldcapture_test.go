package transpile_test

import (
	"slices"
	"strings"
	"testing"
)

// TestFieldCaptures: an expression that reads a captured struct only
// through chains of field selections captures the fields it reads, not the
// struct; a struct used as a value anywhere in the expression is captured
// whole, once.
func TestFieldCaptures(t *testing.T) {
	for key, want := range map[string]struct {
		exprs []string
		types []string
	}{
		"fieldOne":       {[]string{"pick", "row.ID"}, []string{"si", "i"}},
		"fieldTwo":       {[]string{"row.ID", "row.Name"}, []string{"i", "t"}},
		"fieldNested":    {[]string{"row.Owner.Name"}, []string{"t"}},
		"fieldTwice":     {[]string{"row.ID"}, []string{"i"}},
		"fieldSubStruct": {[]string{"row.Owner", "rowB.Owner"}, []string{"{Name:t,Mail:t}", "{Name:t,Mail:t}"}},
		"fieldWhole":     {[]string{"row", "rowB"}, []string{rowType, rowType}},
		"fieldMixed":     {[]string{"row", "rowB"}, []string{rowType, rowType}},
		"fieldEmbedded":  {[]string{"er.ID"}, []string{"i"}},
		"fieldAfter":     {[]string{"pick", "row.ID"}, []string{"si", "i"}},
		"fieldArgument":  {[]string{"row.Price"}, []string{"i"}},
		"fieldSibling":   {[]string{"stamped.ID"}, []string{"i"}},
		"fieldSignal":    {[]string{"pickRow", "row.ID"}, []string{"s" + rowType, "i"}},
		"fieldParam":     {[]string{"picked", "card.Owner.Name"}, []string{"st", "t"}},
		"fieldLoop":      {[]string{"pick", "r.ID"}, []string{"si", "i"}},
		"fieldByHand":    {[]string{"pick", "id"}, []string{"si", "i"}},
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if !slices.Equal(js.CaptureExprs, want.exprs) || !slices.Equal(js.Types, want.types) {
			t.Errorf("%s: got %q %q, want %q %q", key, js.CaptureExprs, js.Types, want.exprs, want.types)
		}
	}
}

const rowType = "{ID:i,Name:t,Price:i,Owner:{Name:t,Mail:t}}"

// TestFieldCaptureSource: the field's value is the parameter.
func TestFieldCaptureSource(t *testing.T) {
	for key, want := range map[string]string{
		"fieldOne":   "(pick, row_ID) => (pick.get() === row_ID)",
		"fieldTwice": "(row_ID) => $.add(row_ID, row_ID)",
		"fieldLoop":  "(pick, r_ID) => () => { pick.set(r_ID); }",
	} {
		js, err := apiCase(t, key)
		if err != nil || js.Source != want {
			t.Errorf("%s: got %s (%v), want %s", key, js.Source, err, want)
		}
	}
}

// TestFieldCaptureRejected: a chain through a pointer is still rejected;
// the pointer is no value, so neither the variable nor its fields travel.
// A field read as a value still has to travel, and so does a struct used
// whole. A method of a field's type, as stamped.At.IsZero, is no call the
// translator knows.
func TestFieldCaptureRejected(t *testing.T) {
	for key, want := range map[string]string{
		"fieldPointer":   "reading rowPtr.ID through a pointer",
		"fieldEmbedPtr":  "reading pr.ID through a pointer",
		"fieldStampedAt": "calling stamped.At.IsZero",
		"fieldStampedAs": "capturing stamped.At of type time.Time",
		"fieldStamped":   "capturing stamped of type api.Stamped",
	} {
		if _, err := apiCase(t, key); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", key, err, want)
		}
	}
}

// TestFieldCaptureShared: a shared function's field reads are the
// handler's captures, as a hand-written local of the field is; a root in
// parentheses, (r).ID, too.
func TestFieldCaptureShared(t *testing.T) {
	for _, key := range []string{"fieldShared", "fieldSharedParen"} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if !slices.Equal(js.CaptureExprs, []string{"pick", "r.ID"}) || !slices.Equal(js.Types, []string{"si", "i"}) {
			t.Errorf("%s: got %q %q", key, js.CaptureExprs, js.Types)
		}
	}
}
