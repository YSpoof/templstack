package transpile_test

import (
	"slices"
	"testing"
)

// TestPaths: a field path of a variable whose struct cannot be captured as
// a whole is captured on its own, once per expression; a struct that can be
// captured whole still is.
func TestPaths(t *testing.T) {
	for key, want := range map[string]struct {
		source string
		exprs  []string
		types  []string
	}{
		"pathForm":      {`(opts_Form, opts_Name) => (opts_Form.error(opts_Name) !== "")`, []string{"opts.Form", "opts.Name"}, []string{"F", "t"}},
		"pathSignal":    {"(opts_Value, opts_Name) => (opts_Value.get() + opts_Name)", []string{"opts.Value", "opts.Name"}, []string{"st", "t"}},
		"pathSame":      {"(opts_Name) => (opts_Name + opts_Name)", []string{"opts.Name"}, []string{"t"}},
		"pathNested":    {`(opts_Inner_Form, opts_Inner_Size_Width) => (opts_Inner_Form.error("Email") + $.text(opts_Inner_Size_Width))`, []string{"opts.Inner.Form", "opts.Inner.Size.Width"}, []string{"F", "i"}},
		"pathTwo":       {"(opts_Form, opts_Name, other_Form, other_Name) => (opts_Form.error(opts_Name) + other_Form.error(other_Name))", []string{"opts.Form", "opts.Name", "other.Form", "other.Name"}, []string{"F", "t", "F", "t"}},
		"pathStruct":    {"(opts_Inner_Size_Width, opts_Inner_Size_Height) => $.add(opts_Inner_Size_Width, opts_Inner_Size_Height)", []string{"opts.Inner.Size.Width", "opts.Inner.Size.Height"}, []string{"i", "i"}},
		"pathValue":     {"(opts_Inner_Size) => opts_Inner_Size", []string{"opts.Inner.Size"}, []string{"{Width:i,Height:i}"}},
		"pathHandler":   {"(opts_Value, opts_Name) => () => { opts_Value.set(opts_Name); }", []string{"opts.Value", "opts.Name"}, []string{"st", "t"}},
		"pathWholeSize": {`(size) => $.add(size.Width, size.Height)`, []string{"size"}, []string{"{Width:i,Height:i}"}},
		"pathPromoted":  {"(wb_Label, wb_Base_Label) => (wb_Label + wb_Base_Label)", []string{"wb.Label", "wb.Base.Label"}, []string{"t", "t"}},
		"pathHidden":    {"(hidden_Name) => hidden_Name", []string{"hidden.Name"}, []string{"t"}},
		"pathFormState": {`(opts_Form) => $.cond(opts_Form.pending(), "sending", opts_Form.failed())`, []string{"opts.Form"}, []string{"F"}},
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Source != want.source || !slices.Equal(js.CaptureExprs, want.exprs) || !slices.Equal(js.Types, want.types) {
			t.Errorf("%s:\n got %s %q %q\nwant %s %q %q", key, js.Source, js.CaptureExprs, js.Types, want.source, want.exprs, want.types)
		}
	}
}
