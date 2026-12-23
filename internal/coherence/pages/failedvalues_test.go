package pages_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"html"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/coherence/pages/view"
	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui"
)

// valuesPart is a block or a reactive text of a page region: what the
// browser renders it from, and its content.
type valuesPart struct {
	Block   bool           `json:"block"`
	Ref     string         `json:"ref"`
	Payload jsontext.Value `json:"payload"`
	// content is a block's markup, a text's characters.
	content string
}

// valuesAnswer is the server's answer to a submission in place.
type valuesAnswer struct {
	Status int    `json:"status"`
	Type   string `json:"type"`
	Body   string `json:"body"`
}

// valuesPage is a page of the failedvalues case as the values driver takes
// it: the parts of its region, the answer to a submission in place, nil for
// none, and the values its states then get, by type (t, the text's; b, the
// block's).
type valuesPage struct {
	Token  string         `json:"token"`
	Table  string         `json:"table"`
	Marker string         `json:"marker"`
	Parts  []valuesPart   `json:"parts"`
	Answer *valuesAnswer  `json:"answer"`
	Set    map[string]any `json:"set"`
}

var (
	partStart  = regexp.MustCompile(`<!--ts([%$]) (\w+) (\S+) (.*?)-->`)
	formMarker = regexp.MustCompile(`data-ts-form="\w+ ([^"]*)"`)
)

// failedValuesPage reads the page doc, the page of the failedvalues case.
func failedValuesPage(t *testing.T, doc string) valuesPage {
	t.Helper()
	region, table, marker := regionRe.FindStringSubmatch(doc), tableRe.FindStringSubmatch(doc), formMarker.FindStringSubmatch(doc)
	if region == nil || table == nil || marker == nil {
		t.Fatalf("no page region, table or form: %s", doc)
	}
	p := valuesPage{Token: region[1], Table: table[2], Marker: html.UnescapeString(marker[1]), Set: map[string]any{}}
	for rest := region[2]; ; {
		m := partStart.FindStringSubmatchIndex(rest)
		if m == nil {
			return p
		}
		kind := rest[m[2]:m[3]]
		content, after, ok := strings.Cut(rest[m[1]:], "<!--/ts"+kind+" "+p.Token)
		if !ok {
			t.Fatalf("a part without its end: %s", rest)
		}
		content = strings.ReplaceAll(content, p.Token, "T")
		if kind == "$" {
			content = html.UnescapeString(content)
		}
		p.Parts = append(p.Parts, valuesPart{Block: kind == "%", Ref: rest[m[6]:m[7]], Payload: jsontext.Value(rest[m[8]:m[9]]), content: content})
		rest = after
	}
}

// postInPlace submits body to target as the runtime does and returns the
// answer, which never holds the password hunter2.
func postInPlace(t *testing.T, h http.Handler, target, body string) *valuesAnswer {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
	for name, value := range map[string]string{"Content-Type": "application/x-www-form-urlencoded", "X-Templstack-Request": "1", "X-Templstack-Values": "1", "Sec-Fetch-Site": "same-origin"} {
		r.Header.Set(name, value)
	}
	r.Host = "localhost"
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if strings.Contains(w.Body.String(), "hunter2") {
		t.Errorf("the answer gives a secret back: %s", w.Body)
	}
	return &valuesAnswer{w.Code, w.Header().Get("Content-Type"), w.Body.String()}
}

// TestFailedValues renders the parts of the failedvalues page again in the
// browser after a failed submission, of the document or in place, once a
// state changed or the block was inserted: their content is the
// server's 422 page's with those states, in the default setup, where the
// browser renders no view, as with views on and in development.
func TestFailedValues(t *testing.T) {
	const form = "_form=pages.entry"
	bodies := []string{
		"Name=ann&Seats=042&Secret=hunter2&Lines.0.Title=%3Cb%3E&Lines.0.Pin=hunter2&Lines.1.Title=two&Lines.1.Pin=hunter2",
		"Name=%22a%22%0D%0Ab&Seats=x&Lines.0.Pin=hunter2",
		"Name=",
	}
	for name, setup := range map[string]func(t *testing.T){
		"default":     func(*testing.T) {},
		"views on":    func(t *testing.T) { ui.ServerNavigation(false); t.Cleanup(func() { ui.ServerNavigation(true) }) },
		"development": func(t *testing.T) { t.Cleanup(render.SwitchDev(true)) },
	} {
		t.Run(name, func(t *testing.T) {
			setup(t)
			h := view.Handler()
			var plan []valuesPage
			var want []valuesPage
			for _, body := range bodies {
				shown := func(query string) valuesPage {
					return failedValuesPage(t, get(t, h, "POST /failedvalues?"+query+form+" "+body))
				}
				fresh := func(query string) valuesPage {
					p := failedValuesPage(t, get(t, h, "/failedvalues"+query))
					if strings.Contains(p.Table, `"o":`) {
						t.Errorf("a fresh page's table carries member o: %s", p.Table)
					}
					p.Answer = postInPlace(t, h, "/failedvalues?"+form, body)
					return p
				}
				for _, step := range []struct {
					from string
					set  map[string]any
					to   string
				}{
					{"", map[string]any{}, ""},
					{"", map[string]any{"t": "!"}, "s=!&"},
					{"open=false", map[string]any{"b": true, "t": "!"}, "s=!&"},
				} {
					from := ""
					document := step.from
					if step.from != "" {
						from, document = "?"+step.from, step.from+"&"
					}
					for _, p := range []valuesPage{shown(document), fresh(from)} {
						p.Set = step.set
						plan, want = append(plan, p), append(want, shown(step.to))
					}
				}
			}
			lines := runValues(t, plan, moduleValue(t, get(t, h, "/_templstack/exprs.js")))
			if len(lines) != len(plan) {
				t.Fatalf("%d renders for %d pages: %q", len(lines), len(plan), lines)
			}
			for i, line := range lines {
				how := "document"
				if plan[i].Answer != nil {
					how = "in place"
				}
				var got struct {
					HTML  []string `json:"html"`
					Error string   `json:"error"`
				}
				if err := json.Unmarshal([]byte(line), &got); err != nil || got.Error != "" || len(got.HTML) != len(want[i].Parts) || len(got.HTML) != 4 {
					t.Fatalf("%s, %v: %v %s", how, plan[i].Set, err, line)
				}
				for k, part := range want[i].Parts {
					if browser := strings.ReplaceAll(got.HTML[k], plan[i].Token, "T"); normalized(browser) != normalized(part.content) {
						t.Errorf("%s, %v, part %d:\nserver  %q\nbrowser %q", how, plan[i].Set, k, normalized(part.content), normalized(browser))
					}
				}
			}
		})
	}
}

// TestDerivedValues is TestFailedValues for a page whose one reader of the
// form's values is a derived value: its text, made again after its state
// changed, is the server's 422 page's in the default setup too.
func TestDerivedValues(t *testing.T) {
	const form, body = "_form=pages.entry", "Name=ann&Secret=hunter2"
	h := view.Handler()
	document := failedValuesPage(t, get(t, h, "POST /derivedvalues?"+form+" "+body))
	inPlace := failedValuesPage(t, get(t, h, "/derivedvalues"))
	if strings.Contains(inPlace.Table, `"o":`) {
		t.Errorf("a fresh page's table carries member o: %s", inPlace.Table)
	}
	inPlace.Answer = postInPlace(t, h, "/derivedvalues?"+form, body)
	document.Set, inPlace.Set = map[string]any{"t": "!"}, map[string]any{"t": "!"}
	want := failedValuesPage(t, get(t, h, "POST /derivedvalues?s=!&"+form+" "+body)).Parts[0].content
	for i, line := range runValues(t, []valuesPage{document, inPlace}, moduleValue(t, get(t, h, "/_templstack/exprs.js"))) {
		var got struct {
			HTML  []string `json:"html"`
			Error string   `json:"error"`
		}
		if err := json.Unmarshal([]byte(line), &got); err != nil || len(got.HTML) != 1 || got.HTML[0] != want || want != "ann!" {
			t.Errorf("page %d: %v, want %q: %s", i, err, want, line)
		}
	}
}
