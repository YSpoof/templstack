package ui

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"mime"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// The readers of answers for the test helpers (ui/uitest), beside the code
// that writes them: a test never parses a header, a frame or a cookie
// value. Installed under ui/internal/link.

func init() {
	link.ReadToken = readToken
	link.Shaped = shaped
	link.ReadRedirect = readRedirect
	link.ReadRefresh = readRefresh
	link.ReadRefreshPage = readRefreshPage
	link.ReadResources = readResources
	link.ReadResourceItem = readResourceItem
	link.ReadEmbedded = readEmbedded
	link.ReadRidden = readRidden
	link.ResourceSet = resourceSet
	link.ReadEmits = readEmits
	link.ReadStay = readStay
	link.ReadFlash = readFlash
	link.ReadFormErrors = readFormErrors
	link.ReadResult = readResult
	link.ReadInline = readInline
	link.InlineAnswer = inlineAnswerOf
	link.ReadFrames = readFrames
	link.IsValueFrame = isValueFrame
	link.CookieName = testCookieName
	link.DecodeCookie = decodeTestCookie
	link.TestCookie = testCookie
	link.BadHost = badHost
}

// readToken returns the token of the markers of an answer with header h
// and body: a shard's content names it in a header, a page announces it.
func readToken(h http.Header, body string) string {
	if token := h.Get(tokenHeader); token != "" {
		return token
	}
	return render.PageToken(body)
}

// shaped reports whether v has the exact shape the framework writes a value
// of kind in (link.Shaped): "session", a token of StartSession; "flash",
// the expiry and tag of sealFlash; "upload", a token of sealUntil.
func shaped(kind, v string) bool {
	switch kind {
	case "session":
		b, err := tokenEncoding.DecodeString(v)
		return err == nil && len(b) == tokenBytes
	case "flash":
		exp, tag, ok := strings.Cut(v, flashTagSep)
		return ok && exp != "" && len(exp) <= 12 && strings.Trim(exp, "0123456789") == "" && isTag(tag)
	case "upload":
		at := strings.LastIndexByte(v, '.')
		payload, ok := strings.CutPrefix(v[:max(at, 0)], tokenPrefix)
		_, err := base64.RawURLEncoding.Strict().DecodeString(payload)
		return ok && payload != "" && err == nil && isTag(v[at+1:])
	}
	return false
}

// isTag reports whether tag has the shape sealTag writes: 32 bytes in
// unpadded base64url.
func isTag(tag string) bool {
	b, err := base64.RawURLEncoding.Strict().DecodeString(tag)
	return err == nil && len(b) == sha256.Size
}

// readRedirect returns the destination of an answer: the Location of a
// 3xx, the redirect header of a 204, else "".
func readRedirect(status int, h http.Header) string {
	switch {
	case status >= 300 && status < 400:
		return h.Get("Location")
	case status == http.StatusNoContent:
		return h.Get(redirectHeader)
	}
	return ""
}

// readRefresh returns the names of the shards the answer asks the browser
// to render again.
func readRefresh(h http.Header) []string { return headerNames(h, refreshHeader) }

// readResources returns the names of the resources the answer asks the
// browser to read again.
func readResources(h http.Header) []string { return headerNames(h, resourcesHeader) }

// headerNames returns the names the header name of h lists, separated by
// commas, nil without it.
func headerNames(h http.Header, name string) []string {
	if v := h.Get(name); v != "" {
		return strings.Split(v, ",")
	}
	return nil
}

// answerIs reports whether an answer of status and header h has the status
// want and the media type media.
func answerIs(status int, h http.Header, want int, media string) bool {
	got, _, _ := mime.ParseMediaType(h.Get("Content-Type"))
	return status == want && got == media
}

// jsonObject reports whether body is a JSON object, as an answer that
// carries shards or resources beside a result, or alone, is.
func jsonObject(body []byte) bool { return bytes.HasPrefix(bytes.TrimSpace(body), []byte("{")) }

// readResourceItem returns the one item of a resource's answer of status
// 200 and type application/json: [TYPE, VALUE] as item, or the status of
// [STATUS]; none for any other answer, such as a refusal or a redirect.
func readResourceItem(status int, h http.Header, body []byte) (item []byte, itemStatus int, err error) {
	if !answerIs(status, h, http.StatusOK, "application/json") {
		return nil, 0, nil
	}
	var items [][]jsontext.Value
	if err := json.Unmarshal(body, &items); err != nil || len(items) != 1 {
		return nil, 0, fmt.Errorf("the answer %.80s is not one item", body)
	}
	switch m := items[0]; len(m) {
	case 1:
		if itemStatus, err = strconv.Atoi(string(m[0])); err != nil || itemStatus < 400 || itemStatus > 599 {
			return nil, 0, fmt.Errorf("the item %.80s is no status", body)
		}
		return nil, itemStatus, nil
	case 2:
		item, err = json.Marshal(m)
		return item, 0, err
	}
	return nil, 0, fmt.Errorf("the item %.80s is malformed", body)
}

// resourceSet returns the name of resource, a declared resource value, the
// key of its set args and the type of its result.
func resourceSet(resource any, args []any) (name, key string, result reflect.Type, err error) {
	name, p, values, err := resourceArgs(resource, args)
	if err != nil {
		return "", "", nil, err
	}
	key, err = setKey(values)
	return name, key, p.fn.Type().Out(0), err
}

// readRidden returns the items of "resources" in the answer of status 200
// of a call ({"result", "resources"}) or of a stay ({"resources"}), as the
// runtime writes them: none for any other answer.
func readRidden(status int, h http.Header, body []byte) ([][]byte, error) {
	if !answerIs(status, h, http.StatusOK, "application/json") || !jsonObject(body) {
		return nil, nil
	}
	var answer struct {
		Resources []jsontext.Value `json:"resources"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return nil, fmt.Errorf("the resources of the answer do not decode: %w", err)
	}
	items := make([][]byte, len(answer.Resources))
	for i, item := range answer.Resources {
		items[i] = item
	}
	return items, nil
}

// readEmbedded returns the result that the page body, whose markers carry
// token, carries for the resource resource with args, as a value of type
// t, the resource's result type, and whether it carries one.
func readEmbedded(body, token string, resource any, args []any, t reflect.Type) (reflect.Value, bool, error) {
	name, p, values, err := resourceArgs(resource, args)
	if err != nil {
		return reflect.Value{}, false, err
	}
	if result := p.fn.Type().Out(0); result != t {
		return reflect.Value{}, false, fmt.Errorf("the resource's result is of type %s, not %s", result, t)
	}
	key, err := setKey(values)
	if err != nil {
		return reflect.Value{}, false, err
	}
	typ, value, ok := render.TableResult(body, token, name, jsontext.Value(key))
	if !ok {
		return reflect.Value{}, false, nil
	}
	pair, err := json.Marshal([]any{typ, value})
	if err != nil {
		return reflect.Value{}, false, err
	}
	v, err := readTyped(pair, t)
	return v, err == nil, err
}

// readRefreshPage reports whether the answer asks the browser to refresh
// the page on screen.
func readRefreshPage(h http.Header) bool { return h.Get(refreshPageHeader) == "1" }

// readEmits returns the events of the answer as [name, detail] pairs, in
// order.
func readEmits(h http.Header) ([][2]string, error) {
	v := h.Get(emitHeader)
	if v == "" {
		return nil, nil
	}
	var events [][2]string
	if err := json.Unmarshal([]byte(v), &events); err != nil {
		return nil, fmt.Errorf("the events %q do not decode: %w", v, err)
	}
	return events, nil
}

// readStay reports whether the answer is a success that stays on the page,
// and whether the controls keep their values: a 204, or a 200 that carries
// the render of shards, of type application/json.
func readStay(status int, h http.Header) (stayed, keep bool) {
	if status != http.StatusNoContent && !answerIs(status, h, http.StatusOK, "application/json") {
		return false, false
	}
	switch h.Get(stayHeader) {
	case stayValue(false):
		return true, false
	case stayValue(true):
		return true, true
	}
	return false, false
}

// readFlash returns the flash an answer delivers: by the header of an
// answer that does not navigate, or by the cookie of a redirect; two empty
// strings for none. plain: the client is on a plain HTTP page.
func readFlash(status int, h http.Header, plain bool) (kind, text string) {
	var f *render.Flash
	if raw := h.Get(flashHeader); raw != "" {
		f = decodeFlash(raw)
	} else if redirectAnswer(status, h) {
		wire := wireName(render.Dev || plain, flashCookie)
		for _, c := range (&http.Response{Header: h}).Cookies() {
			if c.Name == wire {
				f = openFlash(wire, c.Value)
			}
		}
	}
	if f == nil {
		return "", ""
	}
	return f.Kind, f.Text
}

// readFormErrors returns the field errors of the 422 answer to a
// submission in place, an empty map for none, and nil for any other
// answer. Beside them the answer may hold member o, what was sent, which
// the runtime asks for (valuesHeader); a malformed one is an error, as to
// the runtime.
func readFormErrors(status int, h http.Header, body []byte) (map[string]string, error) {
	if !answerIs(status, h, http.StatusUnprocessableEntity, "application/json") {
		return nil, nil
	}
	var answer struct {
		Errors  map[string]string `json:"errors"`
		Outcome jsontext.Value    `json:"o"`
	}
	if err := json.Unmarshal(body, &answer, json.RejectUnknownMembers(true)); err != nil {
		return nil, fmt.Errorf("the errors do not decode: %w", err)
	}
	if answer.Outcome != nil {
		if _, ok := render.ReadOutcome(answer.Outcome); !ok {
			return nil, fmt.Errorf("the values sent back, %.80s, are malformed", answer.Outcome)
		}
	}
	if answer.Errors == nil {
		answer.Errors = map[string]string{}
	}
	return answer.Errors, nil
}

// readResult returns the result of a procedure call as a value of type t.
func readResult(status int, h http.Header, body []byte, t reflect.Type) (reflect.Value, error) {
	if !answerIs(status, h, http.StatusOK, "application/json") {
		return reflect.Value{}, fmt.Errorf("the answer has status %d and type %q, not a result of status 200: %q", status, h.Get("Content-Type"), excerpt(body))
	}
	if jsonObject(body) {
		var answer struct {
			Result jsontext.Value `json:"result"`
		}
		if err := json.Unmarshal(body, &answer); err != nil {
			return reflect.Value{}, fmt.Errorf("the answer %.80s does not decode: %w", body, err)
		}
		body = answer.Result
	}
	return readTyped(body, t)
}

// readInline returns the shard renders an answer of status 200 carries
// ({"result", "shards"} of a call, {"shards"} of a stay), none for any
// other answer.
func readInline(status int, h http.Header, body []byte) ([]link.Inline, error) {
	if !answerIs(status, h, http.StatusOK, "application/json") || !jsonObject(body) {
		return nil, nil
	}
	var answer struct {
		Shards []inlineEntry `json:"shards"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return nil, fmt.Errorf("the shards of the answer do not decode: %w", err)
	}
	out := make([]link.Inline, len(answer.Shards))
	for i, e := range answer.Shards {
		out[i] = link.Inline{Name: e.Name, Instance: e.Instance, Token: e.Token, Digest: e.Digest, HTML: e.HTML, Poll: e.Poll}
	}
	return out, nil
}

// inlineAnswerOf returns the answer the shard's own request gets for the
// render e: 200 with the content, its type, token, digest and poll, or the
// 204 of an unchanged digest.
func inlineAnswerOf(e link.Inline) (status int, h http.Header, body string) {
	h = http.Header{}
	h.Set(digestHeader, e.Digest)
	if e.Poll != nil {
		h.Set(pollHeader, strconv.FormatInt(*e.Poll, 10))
	}
	if e.HTML == nil {
		return http.StatusNoContent, h, ""
	}
	h.Set("Content-Type", "text/html; charset=utf-8")
	if e.Token != "" {
		h.Set(tokenHeader, e.Token)
	}
	return http.StatusOK, h, *e.HTML
}

// readTyped reads a typed value, [TYPE, value], as a value of type t.
func readTyped(raw []byte, t reflect.Type) (reflect.Value, error) {
	var pair []jsontext.Value
	var typ string
	if err := json.Unmarshal(raw, &pair); err != nil || len(pair) != 2 || json.Unmarshal(pair[0], &typ) != nil {
		return reflect.Value{}, fmt.Errorf("%.80s is no typed value", raw)
	}
	want, err := render.Descriptor(t)
	if err != nil {
		return reflect.Value{}, fmt.Errorf("%s cannot travel between browser and server: %w", t, err)
	}
	if typ != want {
		return reflect.Value{}, fmt.Errorf("the value has the type descriptor %q, %s has %q", typ, t, want)
	}
	return render.DecodeValue(pair[1], t)
}

// readFrames returns the values of a stream's answer as values of type t,
// and whether the stream failed: ["fail"], or ["shutdown"], which a stream
// without Restart reads as a failure. Ping frames are skipped. cut allows
// a body without its last frame, as a request cancelled after a value
// leaves it.
func readFrames(status int, h http.Header, body []byte, t reflect.Type, cut bool) (values []reflect.Value, failed bool, err error) {
	if !answerIs(status, h, http.StatusOK, "application/x-ndjson") {
		return nil, false, fmt.Errorf("the answer has status %d and type %q, not a stream: %q", status, h.Get("Content-Type"), excerpt(body))
	}
	lines := bytes.Split(bytes.TrimSuffix(body, []byte("\n")), []byte("\n"))
	for i, line := range lines {
		var frame []jsontext.Value
		var kind string
		if err := json.Unmarshal(line, &frame); err != nil || len(frame) == 0 || json.Unmarshal(frame[0], &kind) != nil {
			return nil, false, fmt.Errorf("frame %d, %.80s, is malformed", i+1, line)
		}
		last := i == len(lines)-1
		switch {
		case kind == frameValue && len(frame) == 3 && (!last || cut):
			typed, _ := json.Marshal(frame[1:])
			v, err := readTyped(typed, t)
			if err != nil {
				return nil, false, fmt.Errorf("value %d: %w", len(values)+1, err)
			}
			values = append(values, v)
		case kind == framePing && len(frame) == 1 && (!last || cut):
		case (kind == frameEnd || kind == frameFail || kind == frameShutdown) && len(frame) == 1 && last:
			return values, kind != frameEnd, nil
		case kind == frameValue:
			return nil, false, errors.New("the last frame, end, fail or shutdown, is missing")
		default:
			return nil, false, fmt.Errorf("frame %d, %.80s, is out of place", i+1, line)
		}
	}
	if cut {
		return values, false, nil
	}
	return nil, false, errors.New("the last frame, end, fail or shutdown, is missing")
}

// isValueFrame reports whether line, without its newline, is a value
// frame.
func isValueFrame(line []byte) bool {
	var frame []jsontext.Value
	var kind string
	return json.Unmarshal(line, &frame) == nil && len(frame) == 3 && json.Unmarshal(frame[0], &kind) == nil && kind == frameValue
}

// testCookieName returns the name the cookie name has in the browser in
// the current mode: an HTTPS client gets the secure form outside
// development mode, also from a handler behind PlainHTTP; plain: the client
// is on a plain HTTP page (uitest.NewPlain), which gets the plain name. The
// reserved names are allowed, so a test can read or plant them.
func testCookieName(name string, plain bool) (string, error) {
	if problem := cookieNameProblem(name); problem != "" {
		return "", errors.New(problem)
	}
	return wireName(render.Dev || plain, name), nil
}

// decodeTestCookie decodes raw, the value of the cookie wire a test client
// holds, as Cookie or Flashed reads it: the flash's is kind:text when
// openFlash opens it for wire, else none.
func decodeTestCookie(wire, raw string) (string, bool) {
	if wire != wireName(true, flashCookie) && wire != wireName(false, flashCookie) {
		return decodeCookie(raw)
	}
	if f := openFlash(wire, raw); f != nil {
		return f.Kind + ":" + f.Text, true
	}
	return "", false
}

// testCookie returns the cookie name with value as SetCookie writes it,
// for a session that ends with the browser's. The flash's, value kind:text,
// is sealed as sendFlash seals it: the test runs in the server's process,
// so the server reads it.
func testCookie(name, value string, plain bool) (*http.Cookie, error) {
	wire, err := testCookieName(name, plain)
	if err != nil {
		return nil, err
	}
	encoded := url.QueryEscape(value)
	if name == flashCookie {
		encoded = sealFlash(wire, encoded)
	}
	return newCookie(wire, encoded, 0), nil
}

// excerpt returns the first 200 bytes of an answer's body, for a message.
func excerpt(body []byte) []byte {
	return body[:min(len(body), 200)]
}
