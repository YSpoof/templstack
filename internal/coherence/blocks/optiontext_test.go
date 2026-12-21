package blocks_test

import (
	"bytes"
	"context"
	"reflect"
	"regexp"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/coherence/blocks/view"
	"github.com/yspoof/templstack/ui"
)

// optionTextWant is, for the value the signal of the OptionTexts case
// holds, the texts of the options marked selected: the first option whose
// text is the value.
var optionTextWant = map[string][]string{
	"p-ann":  {"p-ann"},
	"p-bob":  {"p-bob"},
	"ann":    {"ann"},
	"p--bob": {"p--bob"},
	"star":   {"star"},
	"warm":   {"warm"},
	"zz":     nil,
	"":       nil,
}

// optionTextCases adds the cases of options whose text is an expression
// without a call (cases_optiontext.templ) to c: every value of
// optionTextWant, so that the browser's builder renders each, and
// TestOptionTextMarks sees the mark.
func optionTextCases(c map[string][]templ.Component) {
	for v := range optionTextWant {
		c["OptionTexts"] = append(c["OptionTexts"], optionTexts(v))
	}
}

// optionTexts is the OptionTexts case for the value v.
func optionTexts(v string) templ.Component {
	star := "star"
	return view.OptionTexts(v, "p-", []view.Cat{{Name: "ann", Kind: "warm"}, {Name: "bob", Kind: "cool"}}, &star)
}

// selectedOption is an option marked selected, with its text.
var selectedOption = regexp.MustCompile(`<option[^>]* selected[^>]*>([^<]*)</option>`)

// TestOptionTextMarks renders OptionTexts on the server: the option of
// the signal's value is the one marked, whichever expression writes its
// text; TestBlocksCoherence compares the browser's markup with it.
func TestOptionTextMarks(t *testing.T) {
	for v, want := range optionTextWant {
		var b bytes.Buffer
		if err := optionTexts(v).Render(ui.NewContext(context.Background()), &b); err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, m := range selectedOption.FindAllStringSubmatch(b.String(), -1) {
			got = append(got, m[1])
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("value %q: marked %q, want %q in %s", v, got, want, b.String())
		}
	}
}
