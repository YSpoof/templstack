package ui

import (
	"log/slog"
	"regexp"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/render"
)

// valuesHeader is the header by which the runtime asks, with a submission
// in place, for what a failure gives back (render.FormOutcome.Member): 1,
// then the paths of the password controls of the form that its list of
// sensitive fields does not name, separated by spaces: one of raw HTML or of
// a name computed at run time, which the page of a document's submission
// shows (render.Context.WithholdPasswords) and an answer in place does not.
const valuesHeader = "X-Templstack-Values"

func init() { render.ReadsOutcome = readsOutcome }

// valuesAsked reports whether the submission in place whose header
// valuesHeader is header asks for o, and notes the password controls it
// names; a path that names no field of the form is left aside.
func valuesAsked(header string, o *render.FormOutcome) bool {
	words := strings.Fields(header)
	if len(words) == 0 || words[0] != "1" {
		return false
	}
	for _, path := range words[1:] {
		o.Withhold(path)
	}
	return true
}

// warnUnshown logs, in development and once per form, the fields whose text
// the page of a failed submission carries for the browser though page, html
// as rendered, has no control for them (render.Context.UnshownFields), as a
// secret in a block that is closed: an application may not expect it there.
func warnUnshown(rc *render.Context, page []byte) {
	if !render.Dev {
		return
	}
	name, fields := rc.UnshownFields(page)
	f := lookupForm(name)
	if f == nil || len(fields) == 0 || f.unshownWarned.Swap(true) {
		return
	}
	slog.WarnContext(rc.Request.Context(), "ui: the submitted value of "+strings.Join(fields, ", ")+" travels to the browser though the page renders no control for it: if it is a secret, name it in ui.Sensitive", formEndpoint.key, name)
}

// outcomeCall matches, in generated JavaScript, what reads the failed
// submission a page shows: f.Values translated, and the builder's methods
// that write f.Field (browser/formRender.js, browser/blockRender.js).
var outcomeCall = regexp.MustCompile(`\$\.formValues\(|\bb\.form(?:Field|Bound)\(`)

// componentCall matches, in generated JavaScript, the call of a component
// of a table, by the table's key.
var componentCall = regexp.MustCompile(`\bb\.component\("([0-9a-f]+)\.`)

// readsOutcome is render.ReadsOutcome: the table of ref, one of the tables
// its components are from, or one of theirs reads it. It goes by the table,
// not by the expression: a table that reads it notes the forms of all its
// expressions.
func readsOutcome(ref string) bool {
	key, _, _ := strings.Cut(ref, ".")
	return slices.ContainsFunc(append([]string{key}, scriptUses(ref)...), tableReadsOutcome)
}

// tableReadsOutcome reports whether the table key, or one of those its
// components are from, reads the failed submission a page shows.
func tableReadsOutcome(key string) bool {
	registry.Lock()
	defer registry.Unlock()
	reads, known := registry.outcomes[key]
	if known {
		return reads
	}
	seen := []string{key}
	for i := 0; i < len(seen) && !reads; i++ {
		source := registry.sources[seen[i]]
		reads = outcomeCall.MatchString(source)
		for _, m := range componentCall.FindAllStringSubmatch(source, -1) {
			if !slices.Contains(seen, m[1]) {
				seen = append(seen, m[1])
			}
		}
	}
	if registry.outcomes == nil {
		registry.outcomes = map[string]bool{}
	}
	registry.outcomes[key] = reads
	return reads
}
