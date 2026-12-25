//go:build e2e

package e2e_test

import (
	_ "embed"
	"encoding/json/v2"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

//go:embed optionMorphE2e.js
var optionMorphDriver string

// optionMorphKey is the script key of this test's expression table: 0 counts
// the shard's version up.
const optionMorphKey = "e2e0b71e"

const optionMorphExpressions = `[[(v) => () => { v.set($.add(v.get(), 1n)); }, "s"]]`

// optionMorphToken is the page's token.
const optionMorphToken = "OPTIONTOKENOPTIONTOKENOPT2"

// optionCase is one select of the shard. renders are its options in the
// page and in each answer, written as optionList reads them; the last one
// stands for the answers after it. chosen is what the visitor chooses before
// the first answer ("" for nothing): the options of a multiple select, else
// one option after the other. want is what the select shows once every
// answer arrived.
type optionCase struct {
	id, attributes string
	unkeyed        bool
	quiet          bool // the answers write no attribute in the select
	renders        []string
	chosen, want   string
}

var optionCases = []optionCase{
	// An option the answer adds leaves the choice alone, wherever it stands.
	{id: "only", renders: []string{"dory", "qwen dory"}, chosen: "dory", want: "dory"},
	{id: "before", renders: []string{"a dory", "qwen a dory"}, chosen: "dory", want: "dory"},
	{id: "middle", renders: []string{"a dory", "a qwen dory"}, chosen: "dory", want: "dory"},
	{id: "after", renders: []string{"a dory", "a dory qwen"}, chosen: "dory", want: "dory"},
	{id: "several", renders: []string{"a dory", "q1 q2 dory q3"}, chosen: "dory", want: "dory"},
	{id: "listbox", attributes: ` size="4"`, renders: []string{"a dory", "qwen a dory"}, chosen: "dory", want: "dory"},
	{id: "disabledFirst", renders: []string{"a dory", "qwen# a dory"}, chosen: "dory", want: "dory"},

	// The chosen option moves, alone or with its group, or is disabled: it
	// stays chosen, where a page loaded now shows the first enabled one.
	{id: "moved", renders: []string{"a dory", "dory a"}, chosen: "dory", want: "dory"},
	{id: "movedDown", renders: []string{"dory a", "a dory"}, chosen: "dory", want: "dory"},
	{id: "movedPastMarked", renders: []string{"a! dory", "dory a!"}, chosen: "dory", want: "dory"},
	{id: "movedGroup", renders: []string{"(h a ) (g dory )", "(g dory ) (h a )"}, chosen: "dory", want: "dory"},
	{id: "disabledChoice", renders: []string{"a dory", "a dory#"}, chosen: "dory", want: "dory"},

	// Nothing chosen: what a page loaded now shows.
	{id: "untouched", renders: []string{"a dory", "qwen a dory"}, want: "qwen"},
	{id: "untouchedGroup", renders: []string{"(g a dory )", "(g qwen a dory )"}, want: "qwen"},
	{id: "untouchedReordered", renders: []string{"a dory", "dory a"}, want: "dory"},
	{id: "untouchedDisabledFirst", renders: []string{"a dory", "qwen# x a dory"}, want: "x"},
	{id: "untouchedDisabled", renders: []string{"a dory", "a# dory"}, want: "dory"},
	{id: "untouchedPlaceholder", renders: []string{"p!# a", "p!# qwen a"}, want: "p"},
	{id: "untouchedMarked", renders: []string{"a b!", "qwen a b!"}, want: "b"},
	{id: "untouchedMarkMoved", renders: []string{"a b!", "a! b"}, want: "a"},
	{id: "untouchedMarkGone", renders: []string{"a b!", "qwen a b"}, want: "qwen"},
	{id: "untouchedShownMarkGone", renders: []string{"p!# a b!", "p!# a b"}, want: "p"},
	{id: "untouchedMarkAbove", renders: []string{"a b!", "a! b!"}, want: "b"},
	{id: "untouchedMarkAboveSecond", renders: []string{"x a b!", "x a! b!"}, want: "b"},
	{id: "untouchedMarkAboveInGroup", renders: []string{"(g a ) (h b! )", "(g a! ) (h b! )"}, want: "b"},
	{id: "untouchedTwoMarks", quiet: true, renders: []string{"a! b!", "a! b!"}, want: "b"},
	{id: "untouchedMark", quiet: true, renders: []string{"a b!", "qwen a b!"}, want: "b"},
	{id: "untouchedListboxShownMarkGone", attributes: ` size="4"`, renders: []string{"a! b!", "a! b"}, want: "a"},
	{id: "untouchedListbox", attributes: ` size="4"`, renders: []string{"a dory", "qwen a dory"}, want: ""},
	{id: "untouchedListboxMarkGone", attributes: ` size="4"`, renders: []string{"a b!", "qwen a b"}, want: ""},
	{id: "untouchedMultiple", attributes: " multiple", renders: []string{"a b", "qwen a b"}, want: ""},
	{id: "untouchedMultipleMarks", attributes: " multiple", renders: []string{"a! b! c", "qwen a b! c!"}, want: "b c"},
	{id: "untouchedUnkeyed", unkeyed: true, renders: []string{"a dory", "qwen a dory"}, want: "qwen"},

	// The chosen option left: what a page loaded now shows.
	{id: "removed", renders: []string{"a dory", "a qwen"}, chosen: "dory", want: "a"},
	{id: "removedNewFirst", renders: []string{"a dory", "qwen a"}, chosen: "dory", want: "qwen"},
	{id: "removedAll", renders: []string{"a dory", "x y"}, chosen: "dory", want: "x"},
	{id: "removedReordered", renders: []string{"a b dory", "b a"}, chosen: "dory", want: "b"},
	{id: "removedDefault", renders: []string{"a b! dory", "a b!"}, chosen: "dory", want: "b"},
	{id: "removedDefaultChosenBefore", renders: []string{"a b! dory", "a b!"}, chosen: "dory b dory", want: "b"},
	{id: "removedUnmarkedInLaterGroup", renders: []string{"(g a dory ) (h b! )", "(g a ) (h b )"}, chosen: "dory b dory", want: "a"},
	{id: "removedTwice", renders: []string{"a dory", "a b", "qwen a b"}, chosen: "dory", want: "qwen"},
	{id: "removedFirstChosenBefore", renders: []string{"a dory", "qwen a"}, chosen: "dory a dory", want: "qwen"},
	{id: "removedListbox", attributes: ` size="4"`, renders: []string{"a dory", "qwen a"}, chosen: "dory", want: ""},
	{id: "removedInGroup", renders: []string{"(g a dory )", "(g qwen a )"}, chosen: "dory", want: "qwen"},
	{id: "removedGroup", renders: []string{"(g a ) (h dory )", "qwen (g a )"}, chosen: "dory", want: "qwen"},

	// An option the answer marks selected, new or already there, leaves the
	// choice alone.
	{id: "newSelected", renders: []string{"a dory", "qwen! a dory"}, chosen: "dory", want: "dory"},
	{id: "oldSelected", renders: []string{"a b dory", "a b! dory"}, chosen: "dory", want: "dory"},
	{id: "oldSelectedChosenBefore", renders: []string{"a b dory", "a b! dory"}, chosen: "b dory", want: "dory"},
	{id: "twoNewSelected", renders: []string{"a dory", "q1! a q2! dory"}, chosen: "dory", want: "dory"},
	{id: "twoOldSelected", renders: []string{"a b dory", "a! b! dory"}, chosen: "dory", want: "dory"},
	{id: "shownMarkGone", renders: []string{"p!# a b!", "p!# a b"}, chosen: "a", want: "a"},
	{id: "shownMarkGoneChosen", renders: []string{"p!# a b!", "p!# a b"}, chosen: "a b", want: "b"},
	{id: "markAboveChosen", renders: []string{"a b!", "a! b!"}, chosen: "a", want: "a"},
	{id: "markAboveChosenBefore", renders: []string{"a b!", "a! b!"}, chosen: "a b", want: "b"},
	{id: "disabledChoiceMarkStays", renders: []string{"a! dory", "a! dory#"}, chosen: "dory", want: "dory"},
	{id: "movedSelected", renders: []string{"a! b dory", "a b! dory"}, chosen: "dory", want: "dory"},
	{id: "sameSelected", renders: []string{"a! dory", "a! qwen dory"}, chosen: "dory", want: "dory"},
	{id: "laterSelected", renders: []string{"a dory", "qwen a dory", "qwen! a dory"}, chosen: "dory", want: "dory"},

	{id: "multiple", attributes: " multiple", renders: []string{"a b dory", "qwen a b dory"}, chosen: "a dory", want: "a dory"},
	{id: "multipleMarks", attributes: " multiple", quiet: true, renders: []string{"a! b! c", "a! b! c"}, chosen: "a c", want: "a c"},
	{id: "multipleSelected", attributes: " multiple", renders: []string{"a b", "qwen! a b"}, chosen: "b", want: "qwen b"},
	{id: "multipleRemoved", attributes: " multiple", renders: []string{"a! b dory", "qwen a! b"}, chosen: "b dory", want: "b"},

	{id: "inGroup", renders: []string{"(g a dory )", "(g qwen a dory )"}, chosen: "dory", want: "dory"},
	{id: "newGroup", renders: []string{"(g dory )", "(f qwen x ) (g dory )"}, chosen: "dory", want: "dory"},

	// Options without a key match by position, as rows do.
	{id: "unkeyed", unkeyed: true, renders: []string{"a dory", "qwen a dory"}, chosen: "dory", want: "a"},
	{id: "repeatedKey", renders: []string{"a dory", "qwen a a dory"}, chosen: "dory", want: "a"},

	// A select the answer adds arrives as the parser made it.
	{id: "new", renders: []string{"", "a b"}, want: "a"},
	{id: "newDefault", renders: []string{"", "a b!"}, want: "b"},
}

// optionList writes the options list names: a word is an option of that
// value, or as "k:v" one of the value v under the key k, with "!" one that
// carries selected, with "#" a disabled one; "(g" starts the optgroup g and
// ")" ends it.
func (c optionCase) optionList(list string) string {
	key := func(name string) string {
		if c.unkeyed {
			return ""
		}
		return ` data-templstack-key="` + name + `"`
	}
	var b strings.Builder
	for word := range strings.FieldsSeq(list) {
		name := strings.TrimRight(word, "!#")
		var marks string
		if strings.Contains(word, "#") {
			marks += " disabled"
		}
		if strings.Contains(word, "!") {
			marks += " selected"
		}
		switch {
		case word == ")":
			b.WriteString(`</optgroup>`)
		case word[0] == '(':
			b.WriteString(`<optgroup label="` + word[1:] + `"` + key(word[1:]) + `>`)
		default:
			id, value, keyed := strings.Cut(name, ":")
			if !keyed {
				value = id
			}
			b.WriteString(`<option value="` + value + `"` + key(id) + marks + `>` + value + `</option>`)
		}
	}
	return b.String()
}

// normalOptions writes the options of list as innerHTML does.
func normalOptions(list string) string {
	return strings.NewReplacer(" selected", ` selected=""`, " disabled", ` disabled=""`).Replace(list)
}

// optionMorphContent renders the shard e2eOption.lists by hand: every case's
// select as render version has it, none for an empty list.
func optionMorphContent(version int) string {
	var b strings.Builder
	b.WriteString(`<p id="version">` + strconv.Itoa(version) + `</p>`)
	for _, c := range optionCases {
		if list := c.renders[min(version, len(c.renders)-1)]; list != "" {
			b.WriteString(`<div><select id="` + c.id + `"` + c.attributes + `>` + c.optionList(list) + `</select></div>`)
		}
	}
	return b.String()
}

func optionMorphPage() string {
	chosen := map[string][]string{}
	for _, c := range optionCases {
		if c.chosen != "" {
			chosen[c.id] = strings.Fields(c.chosen)
		}
	}
	choices, err := json.Marshal(chosen)
	if err != nil {
		panic(err)
	}
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Options kept</title><script src="/e2e/recorder.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + optionMorphToken + `" data-templstack-build="options2"></script></head><body>` +
		`<button id="again" data-ts-` + optionMorphKey + `.0="` + html.EscapeString(optionMorphToken+` e click [[0,"i","0"]]`) + `">again</button>` +
		`<div id="shard"><!--ts# ` + optionMorphToken + ` e2eOption.lists 1 [[0,"i","0"]]-->` + optionMorphContent(0) + `<!--/ts# ` + optionMorphToken + `--></div>` +
		`<script type="application/json" id="choices">` + string(choices) + `</script>` +
		`<script type="module" src="/e2e/optionMorph.js"></script></body></html>`
}

// TestOptionsKeepTheChoiceInTheBrowser proves in Chrome what a select shows
// after a shard's answers added, removed or marked options: the fake DOM of
// the Node tests has no selectedness rules.
func TestOptionsKeepTheChoiceInTheBrowser(t *testing.T) {
	gen.RegisterScript(optionMorphKey, optionMorphExpressions)
	mux := http.NewServeMux()
	script := func(body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", script(recorder))
	mux.Handle("/e2e/optionMorph.js", script(optionMorphDriver))
	mux.HandleFunc("POST "+ui.AssetsPath+"shard/e2eOption.lists", func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Args [1][3]any `json:"args"`
		}
		if err := json.UnmarshalRead(r.Body, &body); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		version, _ := strconv.Atoi(fmt.Sprint(body.Args[0][2]))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("X-Templstack-Token", fmt.Sprintf("ANSWER%020d", version))
		w.Write([]byte(optionMorphContent(version)))
	})
	mux.HandleFunc("/e2e/last", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(optionMorphContent(2)))
	})
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write([]byte(optionMorphPage()))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	seen := reactiveDump(t, srv.URL+"/")
	for key, want := range map[string]any{"ready": true, "failure": nil, "consoleErrors": []any{}} {
		if fmt.Sprint(seen[key]) != fmt.Sprint(want) {
			t.Errorf("%s: saw %v, want %v", key, seen[key], want)
		}
	}
	shown, _ := seen["shown"].(map[string]any)
	loaded, _ := seen["loaded"].(map[string]any)
	marked, _ := seen["marks"].(map[string]any)
	written, ok := seen["written"].(map[string]any)
	if !ok {
		t.Fatal("the driver saw no attribute records")
	}
	for _, c := range optionCases {
		if shown[c.id] != c.want {
			t.Errorf("%s: options %q, %q chosen: shows %#v, want %q", c.id, c.renders, c.chosen, shown[c.id], c.want)
		}
		// Whatever was written on the way, the attributes are the answer's.
		if want := c.optionList(c.renders[len(c.renders)-1]); marked[c.id] != normalOptions(want) {
			t.Errorf("%s: options are %v, want %s", c.id, marked[c.id], normalOptions(want))
		}
		if records, _ := written[c.id].([]any); c.quiet && len(records) > 0 {
			t.Errorf("%s: attributes written: %v", c.id, records)
		}
		// Without a choice left, a select shows what the page loaded now shows.
		if (c.chosen == "" || strings.HasPrefix(c.id, "removed")) && loaded[c.id] != c.want {
			t.Errorf("%s: a page loaded now shows %#v, want %q", c.id, loaded[c.id], c.want)
		}
	}
}
