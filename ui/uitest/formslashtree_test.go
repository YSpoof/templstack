package uitest

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yspoof/templstack/browser/e2e/formslash/plain"
	"github.com/yspoof/templstack/browser/e2e/formslash/slash"
	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// A form's fixed action beside the spelling of its page's address in the
// route trees the generator wrote (browser/e2e/formslash): plain, whose
// addresses end without a slash, and slash, whose addresses end in one.

// slashTree is one of the two trees: its handler, the form whose action is
// the page's address as the tree spells it (same) and the one whose action
// differs by the final slash (other), their counters and addresses.
type slashTree struct {
	name         string
	handler      http.Handler
	same, other  any
	sameRan      *atomic.Int64
	otherRan     *atomic.Int64
	address      string // the page's address in the tree
	otherAddress string // the spelling the tree redirects to its own
}

func slashTrees() []slashTree {
	return []slashTree{
		{"plain", plain.Handler(), plain.Same, plain.Other, &plain.Ran.Same, &plain.Ran.Other, "/note", "/note/"},
		{"slash", slash.Handler(), slash.Same, slash.Other, &slash.Ran.Same, &slash.Ran.Other, "/note/", "/note"},
	}
}

// answerText returns the status, every header but Date and the body of a,
// as one text to compare.
func answerText(a *Answer) string {
	h := a.Header.Clone()
	h.Del("Date")
	return fmt.Sprintf("%d %v %q", a.Status, h, a.Body)
}

// slashLog sends slog output to a buffer for the rest of the test.
func slashLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	return &buf
}

// postTo posts the form name at target as a document submission, or in
// place as the runtime does, with the headers uitest sends for each.
func postTo(c *Client, target string, inPlace bool) *Answer {
	kind := link.Submission
	if inPlace {
		kind = link.SubmissionInPlace
	}
	return c.send(http.MethodPost, target, kind, "application/x-www-form-urlencoded", []byte("Text=1"))
}

// The form whose action is the page's address as the tree spells it is
// served there, in a document and in place; the page renders its action.
// Nothing warns about it, in development either.
func TestFormActionAtTheTreesAddress(t *testing.T) {
	log := slashLog(t)
	for _, tree := range slashTrees() {
		t.Run(tree.name, func(t *testing.T) {
			t.Cleanup(render.SwitchDev(true))
			c := New(t, tree.handler)
			ran := tree.sameRan.Load()
			a := c.Submit("/", tree.same, url.Values{"Text": {"1"}})
			if a.Status != http.StatusSeeOther || a.Redirect() != tree.address || tree.sameRan.Load() != ran+1 {
				t.Errorf("document: %d to %q, ran %d", a.Status, a.Redirect(), tree.sameRan.Load())
			}
			a = c.Submit("/", tree.same, url.Values{"Text": {"1"}}, InPlace())
			if a.Status != http.StatusNoContent || a.Redirect() != tree.address || tree.sameRan.Load() != ran+2 {
				t.Errorf("in place: %d to %q, ran %d", a.Status, a.Redirect(), tree.sameRan.Load())
			}
			get := c.Get(tree.address)
			want := fmt.Sprintf(`action="%s?_form=formslash.%sSame"`, tree.address, tree.name)
			if get.Status != http.StatusOK || !strings.Contains(get.Body, want) {
				t.Errorf("page: %d, no %s in\n%s", get.Status, want, get.Body)
			}
			if strings.Contains(log.String(), slashWarning) {
				t.Errorf("warned:\n%s", log)
			}
		})
	}
}

// slashWarning starts the warning of a form whose action is beside the
// tree's spelling of its page's address.
const slashWarning = "ui: the action of a form is not its page's address as the tree spells it"

// The form whose action differs from the tree's address by the final slash
// alone: the tree answers its post at the action's path with the 308 to its
// own spelling, the function not run; at the tree's spelling the post gets
// the 404 of a name nothing declares, byte for byte. The page renders the
// action as declared. In development one warning names the form, its
// action and the tree's spelling, however many posts; in production none.
// slashWarned holds the trees whose form has logged its one warning.
var slashWarned = map[string]bool{}

func TestFormActionBesideTheTreesSlash(t *testing.T) {
	log := slashLog(t)
	for _, dev := range []bool{false, true} { // production first: a form warns once per process
		for _, tree := range slashTrees() {
			t.Run(fmt.Sprintf("%s dev %t", tree.name, dev), func(t *testing.T) {
				t.Cleanup(render.SwitchDev(dev))
				log.Reset()
				c := New(t, tree.handler)
				form := "formslash." + tree.name + "Other"
				at := func(address, name string) string { return address + "?_form=" + name }
				for _, inPlace := range []bool{false, true} {
					a := c.Submit("/", tree.other, url.Values{"Text": {"1"}}, boolOption(inPlace))
					if a.Status != http.StatusPermanentRedirect || a.Header.Get("Location") != at(tree.address, form) {
						t.Errorf("in place %t, at the action: %d to %q", inPlace, a.Status, a.Header.Get("Location"))
					}
					unknown := postTo(c, at(tree.address, "formslash.nothing"), inPlace)
					known := postTo(c, at(tree.address, form), inPlace)
					if known.Status != http.StatusNotFound || answerText(known) != answerText(unknown) {
						t.Errorf("in place %t, at the tree's spelling:\n%s\nunknown name:\n%s", inPlace, answerText(known), answerText(unknown))
					}
				}
				if tree.otherRan.Load() != 0 {
					t.Errorf("the function ran %d times", tree.otherRan.Load())
				}
				n := strings.Count(log.String(), slashWarning)
				address := regexp.MustCompile(`(?m)address=` + regexp.QuoteMeta(tree.address) + `( |$)`)
				named := strings.Contains(log.String(), "form="+form) && strings.Contains(log.String(), "action="+tree.otherAddress) && address.MatchString(log.String())
				first := dev && !slashWarned[tree.name] // a form warns once per process: -count=2 runs this twice
				slashWarned[tree.name] = slashWarned[tree.name] || dev
				if first && (n != 1 || !named) || !first && n != 0 {
					t.Errorf("%d warnings:\n%s", n, log)
				}
			})
		}
	}
	for _, tree := range slashTrees() {
		get := New(t, tree.handler).Get(tree.address)
		want := fmt.Sprintf(`action="%s?_form=formslash.%sOther"`, tree.otherAddress, tree.name)
		if get.Status != http.StatusOK || !strings.Contains(get.Body, want) {
			t.Errorf("%s page: %d, no %s in\n%s", tree.name, get.Status, want, get.Body)
		}
	}
}

// boolOption is InPlace for true, an option that changes nothing for false.
func boolOption(inPlace bool) SubmitOption {
	if inPlace {
		return InPlace()
	}
	return SubmitOption{func(*submission) {}}
}
