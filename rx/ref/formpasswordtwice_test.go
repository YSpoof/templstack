package ref_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yspoof/templstack/rx/ref"
)

// A field path written as a password input and as a control that shows
// what was sent, in either order, a row's field in another row too, is
// refused on a page that shows a failed submission: the control would echo
// the password, which the page's table leaves out.
func TestFormFieldRefusesAPasswordWrittenTwice(t *testing.T) {
	for _, c := range []struct {
		first, then [2]string // path, kind
	}{
		{[2]string{"Plan", "textarea"}, [2]string{"Plan", "password"}},
		{[2]string{"Plan", "select"}, [2]string{"Plan", "password"}},
		{[2]string{"Plan", "value"}, [2]string{"Plan", "password"}},
		{[2]string{"Plan", "hidden"}, [2]string{"Plan", "password"}},
		{[2]string{"Plan", "checked"}, [2]string{"Plan", "password"}},
		{[2]string{"Plan", "password"}, [2]string{"Plan", "textarea"}},
		{[2]string{"Plan", "password"}, [2]string{"Plan", "value"}},
		{[2]string{"Items.0.Qty", "value"}, [2]string{"Items.1.Qty", "password"}},
	} {
		ctx := failedField(t, "", refFieldInput{Plan: "hunter2", Items: []struct{ Qty int }{{1}, {2}}}, map[string]string{"Name": "x"})
		got := func() (p any) {
			defer func() { p = recover() }()
			ref.FormField(ctx, refField, c.first[0], c.first[1], "hunter2")
			ref.FormField(ctx, refField, c.then[0], c.then[1], "hunter2")
			return nil
		}()
		want := fmt.Sprintf(`ui: form "refForm.field": Field: %q is written as a password input and as a control that shows what was sent`, c.then[0])
		if !strings.Contains(fmt.Sprint(got), want) {
			t.Errorf("%v: panic %v, want %q", c, got, want)
		}
	}
	// One path written as a password input twice, or another path beside
	// it, is fine.
	ctx := failedField(t, "", refFieldInput{}, map[string]string{"Name": "x"})
	ref.FormField(ctx, refField, "Plan", "password", "")
	ref.FormField(ctx, refField, "Plan", "password", "")
	ref.FormField(ctx, refField, "Name", "value", "")
}
