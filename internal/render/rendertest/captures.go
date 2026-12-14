package rendertest

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"html"
	"regexp"
	"strings"

	"github.com/yspoof/templstack/internal/render"
)

// Capture is the expected capture of a signal, derived value or form by a
// marker of a ui.Page page or a shard answer: Marker is what the marker
// holds, Entry the entry the render writes once for it.
type Capture struct {
	marker, entry string
}

// Signal returns the capture of the signal of identity id (an int outside
// shards, "INSTANCE:n" inside), type descriptor typ and encoded value, with
// binding, when given, as URL state's or a snapshot's fourth member.
func Signal(id any, typ string, value any, binding ...any) Capture {
	entry := []any{id, typ, value}
	if len(binding) > 0 {
		entry = append(entry, binding[0])
	}
	return capture(id, entry)
}

// Derived returns the capture of the derived value of identity id, whose
// expression ref reads captures.
func Derived(id any, ref string, captures ...Capture) Capture {
	payload := make([]jsontext.Value, len(captures))
	for i, c := range captures {
		payload[i] = jsontext.Value(c.marker)
	}
	return capture(id, []any{id, "=", ref, payload})
}

// Form returns the capture of form name with the errors it starts from.
func Form(name string, errs map[string]string) Capture {
	if errs == nil {
		errs = map[string]string{}
	}
	return Capture{marker: mustJSON(name), entry: mustJSON([]any{name, errs})}
}

func capture(id any, entry []any) Capture {
	return Capture{marker: mustJSON([]any{id}), entry: mustJSON(entry)}
}

func mustJSON(v any) string {
	out, err := json.Marshal(v, json.Deterministic(true))
	if err != nil {
		panic(err)
	}
	return string(out)
}

// Marker returns the capture as a marker comment holds it, escaped as the
// render escapes a comment's payload.
func (c Capture) Marker() string { return render.CommentEscaper.Replace(c.marker) }

// Attr returns the capture as a marker attribute holds it, escaped as
// templ escapes an attribute value.
func (c Capture) Attr() string { return html.EscapeString(c.marker) }

// Raw returns the capture as the marker holds it, unescaped.
func (c Capture) Raw() string { return c.marker }

// Entry returns the capture's entry, unescaped: inline in each marker of a
// render without a table, once in the table of a page or shard answer.
func (c Capture) Entry() string { return c.entry }

// Table returns the signal table a page or shard answer whose markers
// capture captures, in order of first capture, ends with: the comment
// <!--ts= TOKEN {"s":[...],"f":[...]}-->, without the token for token "";
// "" for no captures.
func Table(token string, captures ...Capture) string {
	var signals, forms []string
	for _, c := range captures {
		if strings.HasPrefix(c.marker, `"`) {
			forms = append(forms, c.entry)
		} else {
			signals = append(signals, c.entry)
		}
	}
	var members []string
	if len(signals) > 0 {
		members = append(members, `"s":[`+strings.Join(signals, ",")+`]`)
	}
	if len(forms) > 0 {
		members = append(members, `"f":[`+strings.Join(forms, ",")+`]`)
	}
	if len(members) == 0 {
		return ""
	}
	return "<!--ts= " + tokenLead(token) + render.CommentEscaper.Replace("{"+strings.Join(members, ",")+"}") + "-->"
}

// Captures returns the captures of payload, the JSON array of a marker of
// html as written in a comment (unescaped JSON), each as its full entry: an
// inline entry as written, a reference [id] as the entry of the signal
// table of html with token (with token "": one written without a token),
// or as written when the table lacks it.
func Captures(html, token, payload string) []string {
	entries := render.TableEntries(html, token)
	var captures []jsontext.Value
	if err := json.Unmarshal([]byte(payload), &captures); err != nil {
		return nil
	}
	out := make([]string, len(captures))
	for i, c := range captures {
		out[i] = string(c)
		var ref []jsontext.Value
		if c.Kind() == '[' && json.Unmarshal(c, &ref) == nil && len(ref) == 1 {
			key, _ := render.IdentityKey(ref[0])
			if e, ok := entries[key]; ok {
				out[i] = string(e)
			}
		}
	}
	return out
}

// commentMarker matches a marker comment of a text, an effect or a shard:
// its payload holds no ">", which the render escapes.
var commentMarker = regexp.MustCompile(`<!--ts[$!#] [^>]*-->`)

// tableReference matches a reference [id] inside a JSON array.
var tableReference = regexp.MustCompile(`([\[,])\[(\d+|"[0-9.]+:\d+")\]`)

// Inline returns html as a render without a signal table writes it: the
// table of token (with token "": one written without a token) removed, and
// each reference [id] in a marker comment replaced by its entry, derived
// entries' references too. For comparing renders in tests: an array of one
// identity-like value that a marker captures by value is replaced as well.
func Inline(html, token string) string {
	entries := render.TableEntries(html, token)
	if entries == nil {
		return html
	}
	start := strings.LastIndex(html, "<!--ts= "+tokenLead(token)+"{")
	end := strings.Index(html[start:], "-->")
	html = html[:start] + html[start+end+len("-->"):]
	return commentMarker.ReplaceAllStringFunc(html, func(marker string) string {
		for range 16 { // derived entries refer to others; their chains are short
			next := tableReference.ReplaceAllStringFunc(marker, func(ref string) string {
				m := tableReference.FindStringSubmatch(ref)
				if e, ok := entries[m[2]]; ok {
					return m[1] + string(e)
				}
				return ref
			})
			if next == marker {
				break
			}
			marker = next
		}
		return marker
	})
}

// tokenLead returns token and the space after it, "" for no token.
func tokenLead(token string) string {
	if token == "" {
		return ""
	}
	return token + " "
}
