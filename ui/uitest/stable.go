package uitest

import (
	"compress/gzip"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// Stable returns the whole answer as one text, which a test compares with
// == or keeps as a map key: the status, a line "Name: value" per header
// value, the headers sorted by name and each name's values in the order
// sent, a blank line, and the body. A header's name and value are written
// with \ as \\, CR as \r and LF as \n, and a name's colon as \x3a. What the
// framework makes anew for every answer is replaced by a placeholder of its
// kind, ⟦KIND⟧, wherever its exact value stands in a header value or the
// body, and every ⟦ of the answer is written ⟦⟦, so two answers of the same
// handler to the same request by the same visitor give the same text:
//
//   - ⟦TOKEN⟧: the token of the render's markers, found as Shard finds it
//     (the shard header, else the runtime's script element), and the
//     token of each shard render a call's answer carries (Showing).
//   - ⟦NONCE⟧: the nonce attribute of the runtime's script element, as
//     templ.WithNonce gave it, and each 'nonce-VALUE' source of the answer's
//     Content-Security-Policy and Content-Security-Policy-Report-Only
//     headers, with a page or without one.
//   - ⟦SESSION⟧: the token of the session cookie ui.StartSession sets.
//   - ⟦FLASHSEAL⟧: the expiry and tag of the flash cookie ui.Flash sets; its
//     kind and text stay.
//   - ⟦UPLOAD⟧: the sealed token of a direct upload's hook answer (its token
//     and stored members), and ⟦EXPIRES⟧ the number of its expires member,
//     there only.
//
// A kind with several values in one answer is numbered by first
// appearance, ⟦TOKEN1⟧, ⟦TOKEN2⟧, so the answer's structure is kept.
//
// A value is read from where the framework wrote it, a nonce also from the
// policy header, which is the application's, never guessed by its shape in
// visitor data, and replaced only when it has the exact shape the framework
// writes: a token 26 characters of base32, a session token 43 of base64url, a
// flash seal digits, | and a tag of 43 of base64url, an upload token ts1.,
// base64url, . and such a tag, a nonce 16 characters or more of letters,
// digits and + / = - _ (the nonce is the application's: a shorter or other one
// is left as sent, so two answers with different such nonces differ). Any
// other value is left as sent, and so is everything else: an application's own
// cookies (one named session or flash with the framework's shape aside) and
// headers, a token-shaped string in visitor data. Data that holds one of the
// replaced values is replaced with it: visitor data cannot know them, as they
// are random per answer (the nonce when the application makes it so).
//
// The text is one-to-one: escaped, no header line holds a line break and no
// name a colon, so the status, each header and the body read back one way;
// each ⟦ reads back as ⟦⟦, the answer's, or ⟦KIND⟧, a placeholder. Two
// answers give the same text only when they are equal but for replaced
// values.
//
// A body sent with Content-Encoding: gzip is compared decoded, the header
// kept and a Content-Length replaced by the decoded length; a body that
// does not decode fails the test. Other encodings stay bytes. An answer
// derived from another (Item, Carried) has that answer's headers, but its
// Content-Length, the length of all its items, and the status of its item;
// its body is its item's JSON. Rendered's has the headers of a shard's own
// answer.
//
// An answer built by hand from Status, Header and Body alone, as from an
// httptest.ResponseRecorder, is a whole answer too and gives the text of a
// client's answer of the same three, but for a direct upload hook's: it
// names no request, by which a hook's answer is known, so its token and
// expiry are left as sent. As it has no test to fail, a gzip body that does
// not decode panics with the message.
func (a *Answer) Stable() string {
	if a.t != nil {
		a.t.Helper()
	}
	header, body := a.Header, a.Body
	if a.item != nil && body == "" {
		body = string(a.item)
	}
	switch {
	case a.derived && header.Values("Content-Length") != nil:
		header = header.Clone()
		header.Del("Content-Length")
	case !a.derived && body != "" && isGzip(header):
		r, err := gzip.NewReader(strings.NewReader(body))
		var decoded []byte
		if err == nil {
			decoded, err = io.ReadAll(r)
		}
		if err != nil {
			const failure = "uitest.Stable: the body is sent with Content-Encoding gzip and does not decode: %v"
			if a.t == nil {
				panic(fmt.Sprintf(failure, err))
			}
			a.t.Fatalf(failure, err)
		}
		body = string(decoded)
		if header.Values("Content-Length") != nil {
			header = header.Clone()
			header.Set("Content-Length", strconv.Itoa(len(body)))
		}
	}
	values := answerValues(a.Status, header, body)
	var expires []int
	if _, query, ok := strings.Cut(a.target, "?"); ok && a.Status == http.StatusOK {
		if q, err := url.ParseQuery(query); err == nil && q.Get("_upload") != "" {
			values["UPLOAD"], expires = hookValues(body)
		}
	}
	plain := layout(a.Status, header, body, strings.NewReplacer(), nil)
	return layout(a.Status, header, body, placeholders(plain, values), expires)
}

// isGzip reports whether h names gzip, alone, as the content encoding.
func isGzip(h http.Header) bool {
	v := h.Values("Content-Encoding")
	return len(v) == 1 && strings.EqualFold(strings.TrimSpace(v[0]), "gzip")
}

// The escapers of a header's name and value in Stable's text.
var (
	nameEscaper  = strings.NewReplacer(`\`, `\\`, "\r", `\r`, "\n", `\n`, ":", `\x3a`)
	valueEscaper = strings.NewReplacer(`\`, `\\`, "\r", `\r`, "\n", `\n`)
)

// layout writes status, h and body as Stable lays them out, header values
// and body through replace, the span expires of body, when given, as
// ⟦EXPIRES⟧.
func layout(status int, h http.Header, body string, replace *strings.Replacer, expires []int) string {
	var b strings.Builder
	b.WriteString(strconv.Itoa(status) + "\n")
	for _, name := range slices.Sorted(maps.Keys(h)) {
		for _, v := range h[name] {
			b.WriteString(nameEscaper.Replace(name) + ": " + valueEscaper.Replace(replace.Replace(v)) + "\n")
		}
	}
	b.WriteString("\n")
	if expires == nil {
		b.WriteString(replace.Replace(body))
	} else {
		b.WriteString(replace.Replace(body[:expires[0]]) + "⟦EXPIRES⟧" + replace.Replace(body[expires[1]:]))
	}
	return b.String()
}

// answerValues returns the values the framework made for the answer that
// have its shape, by kind, each kind's in no particular order.
func answerValues(status int, h http.Header, body string) map[string][]string {
	values := map[string][]string{}
	add := func(kind, v string, shaped bool) {
		if shaped && !slices.Contains(values[kind], v) {
			values[kind] = append(values[kind], v)
		}
	}
	token := link.ReadToken(h, body)
	if render.IsToken(token) {
		add("TOKEN", token, true)
		nonce := scriptNonce(body, token)
		add("NONCE", nonce, isNonce(nonce))
	}
	for _, nonce := range policyNonces(h) {
		add("NONCE", nonce, isNonce(nonce))
	}
	if renders, err := link.ReadInline(status, h, []byte(body)); err == nil {
		for _, e := range renders {
			add("TOKEN", e.Token, render.IsToken(e.Token))
		}
	}
	for _, line := range h.Values("Set-Cookie") {
		k, err := http.ParseSetCookie(line)
		if err != nil {
			continue
		}
		switch strings.TrimPrefix(k.Name, "__Host-") {
		case "session":
			add("SESSION", k.Value, link.Shaped("session", k.Value))
		case "flash":
			_, seal, _ := strings.Cut(k.Value, "|")
			add("FLASHSEAL", seal, link.Shaped("flash", seal))
		}
	}
	return values
}

// nonceAlphabet is what a nonce Stable replaces is made of: base64, base64url
// and hexadecimal.
const nonceAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/=-_"

// isNonce reports whether v has the shape of a nonce Stable replaces.
func isNonce(v string) bool { return len(v) >= 16 && strings.Trim(v, nonceAlphabet) == "" }

// policyNonces returns the value of each 'nonce-VALUE' source, the keyword
// in any case, of the policies h sends, read as a browser reads them: a
// comma ends a policy, a semicolon a directive, and ASCII whitespace
// separates a directive's name and its sources.
func policyNonces(h http.Header) []string {
	const keyword = "'nonce-"
	var nonces []string
	for _, policy := range slices.Concat(h.Values("Content-Security-Policy"), h.Values("Content-Security-Policy-Report-Only")) {
		for directive := range strings.FieldsFuncSeq(policy, func(r rune) bool { return r == ',' || r == ';' }) {
			words := strings.FieldsFunc(directive, func(r rune) bool { return strings.ContainsRune(" \t\n\f\r", r) })
			for i, source := range words {
				if i == 0 || len(source) < len(keyword) || !strings.EqualFold(source[:len(keyword)], keyword) {
					continue
				}
				if nonce, closed := strings.CutSuffix(source[len(keyword):], "'"); closed {
					nonces = append(nonces, nonce)
				}
			}
		}
	}
	return nonces
}

// scriptNonce returns the value of the nonce attribute, as written, of the
// runtime's script element that announces token, "" without one.
func scriptNonce(body, token string) string {
	at := strings.Index(body, ` data-templstack-token="`+token+`"`)
	start := strings.LastIndex(body[:max(at, 0)], "<script")
	if at < 0 || start < 0 {
		return ""
	}
	_, nonce, ok := strings.Cut(body[start:at], ` nonce="`)
	if !ok {
		return ""
	}
	nonce, _, _ = strings.Cut(nonce, `"`)
	return nonce
}

// hookValues returns the upload tokens of body, a direct upload hook's
// answer, its token and stored members of the shape the framework seals,
// and the span of its expires member's number: nil without one, and nil
// for an object without such a token, which is no hook's answer (an
// application's own JSON keeps its expires), or a number longer than a
// time in seconds.
func hookValues(body string) (tokens []string, expires []int) {
	dec := jsontext.NewDecoder(strings.NewReader(body))
	if open, err := dec.ReadToken(); err != nil || open.Kind() != '{' {
		return nil, nil
	}
	for dec.PeekKind() == '"' {
		name, err := dec.ReadToken()
		if err != nil {
			return tokens, expires
		}
		member := name.String() // before ReadValue voids name
		v, err := dec.ReadValue()
		if err != nil {
			return tokens, expires
		}
		end := int(dec.InputOffset())
		start := end - len(v)
		var s string
		switch member {
		case "token", "stored":
			if json.Unmarshal(v, &s) == nil && link.Shaped("upload", s) {
				tokens = append(tokens, s)
			}
		case "expires":
			if body[start:end] == string(v) && len(v) <= 12 && strings.Trim(string(v), "0123456789") == "" {
				expires = []int{start, end}
			}
		}
	}
	if tokens == nil {
		return nil, nil
	}
	return tokens, expires
}

// placeholders returns the replacer of values, each kind's by ⟦KIND⟧,
// numbered from 1 in order of first appearance in text when the kind has
// several, and of ⟦ by ⟦⟦.
func placeholders(text string, values map[string][]string) *strings.Replacer {
	pairs := []string{"⟦", "⟦⟦"}
	for _, kind := range []string{"TOKEN", "NONCE", "SESSION", "FLASHSEAL", "UPLOAD"} {
		found := slices.DeleteFunc(slices.Clone(values[kind]), func(v string) bool { return !strings.Contains(text, v) })
		slices.SortFunc(found, func(x, y string) int { return strings.Index(text, x) - strings.Index(text, y) })
		for i, v := range found {
			name := kind
			if len(found) > 1 {
				name += strconv.Itoa(i + 1)
			}
			pairs = append(pairs, v, "⟦"+name+"⟧")
		}
	}
	return strings.NewReplacer(pairs...)
}
