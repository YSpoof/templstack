package render

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// hostileTexts are texts that would end a comment, start markup or a
// script's end, or break a line of JavaScript, were one written as it is.
var hostileTexts = []string{
	"-->", "--!>", "<!--", "<!-->", "<!--->", "--", "-", ">", "->", "</script>", "<script>", "<!--<script>", "]]>",
	"&lt;", "&#45;&#45;&gt;", `"`, `\`, `\"`, `\u002d`, "\u2028", "\u2029", "\x00", "\r\n", "\ufeff", "\U0001F600", "a\xffb",
}

// TestTableMembersHoldHostileTexts: whatever a visitor's text is, in a
// signal's value or binding, a form instance's key and errors, a resource's
// arguments and result, and the texts and input of a failed submission, the
// table is one comment (no "-", "<", ">" or "&" between its delimiters),
// the reader reads it, and each text reads back as written (invalid UTF-8
// as U+FFFD).
func TestTableMembersHoldHostileTexts(t *testing.T) {
	type input struct {
		Title string
		Tags  []string
	}
	values := map[int]any{}
	withFakes(t, values)
	withFakeResources(t)
	withOutcomeSpec[input](t)
	withFormsInBrowser(t, true, nil)
	for _, text := range hostileTexts {
		valid := ValidUTF8(text)
		rc := tableRender(t)
		values[0] = []string{text}
		payloadOf(t, rc, &fakeSignal{id: ID{Key: 0, N: 0}, binding: []any{"q", "k", valid}})
		payloadOf(t, rc, FormCapture{Name: "f", Key: valid, Errors: map[string]string{"Title": valid, "": valid}})
		args, err := EncodeArgs([]any{valid})
		if err != nil {
			t.Fatalf("%q: %v", text, err)
		}
		rc.KeepResource(ResourceRead{Name: "posts.list", Args: args, Value: []resourcePoint{{1, text}}})
		rc.ConsumeResource("posts.list", args)
		o := &FormOutcome{Name: "f", Key: valid, Input: reflect.ValueOf(input{Title: text, Tags: []string{text}}),
			Errors: map[string]string{"Title": valid}, Texts: map[string][]string{"Title": {valid}, "Tags": {valid, valid}}}
		r := httptest.NewRequest("POST", "/p", nil)
		rc.Request = r.WithContext(WithFormOutcome(r.Context(), o))

		table := rc.SignalTable()
		body, ok := strings.CutPrefix(table, "<!--ts= ")
		body, closed := strings.CutSuffix(body, "-->")
		if !ok || !closed || strings.ContainsAny(body, "-<>&") {
			t.Errorf("%q: the table is not one comment: %s", text, table)
			continue
		}
		for _, member := range []string{`"s":[`, `"f":[`, `"r":[`, `"o":[`} {
			if !strings.Contains(body, member) {
				t.Errorf("%q: no member %s in %s", text, member, body)
			}
		}
		if _, ok := parseTable(body); !ok {
			t.Errorf("%q: the reader refuses %s", text, body)
			continue
		}
		// Each text reads back, as JSON.parse reads it.
		var members map[string][]jsontext.Value
		if err := json.Unmarshal([]byte(body), &members); err != nil {
			t.Errorf("%q: %v", text, err)
			continue
		}
		// entry reads the one entry of a member, an array.
		entry := func(member string) []any {
			var e []any
			if len(members[member]) != 1 {
				t.Errorf("%q: member %s holds %d entries", text, member, len(members[member]))
			} else if err := json.Unmarshal(members[member][0], &e); err != nil {
				t.Errorf("%q: member %s: %v in %s", text, member, err, members[member][0])
			}
			return e
		}
		// at follows path through arrays (an index) and objects (a name).
		at := func(v any, path ...any) any {
			for _, step := range path {
				switch step := step.(type) {
				case int:
					list, _ := v.([]any)
					if step >= len(list) {
						return nil
					}
					v = list[step]
				case string:
					object, _ := v.(map[string]any)
					v = object[step]
				}
			}
			return v
		}
		signal, form, resource, outcome := entry("s"), entry("f"), entry("r"), entry("o")
		for where, got := range map[string]any{
			"signal value": at(signal, 2, 0), "signal binding": at(signal, 3, 2), "form key": at(form, 1), "form error": at(form, 2, "Title"),
			"form-level error": at(form, 2, ""), "resource argument": at(resource, 1, 0), "resource result": at(resource, 3, 0, "Y"), "outcome key": at(outcome, 1),
			"outcome text": at(outcome, 2, "Title", 0), "outcome texts": at(outcome, 2, "Tags", 1), "outcome input": at(outcome, 3, "Title"), "outcome input slice": at(outcome, 3, "Tags", 0),
		} {
			if got != valid {
				t.Errorf("%q: the %s reads back %q", text, where, got)
			}
		}
	}
}
