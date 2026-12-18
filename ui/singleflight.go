package ui

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/yspoof/templstack/internal/render"
)

// Single flight (add-single-flight): a procedure or form declared with
// Refreshes gets, with its call or its submission in place, the requests
// of the instances of those shards the page shows (riders), and its answer
// carries the render of each one whose shard the function named with
// cx.Refresh, so the browser needs no second request.

// maxRiders is how many shard instances one call or submission may carry
// (browser/testdata/procedures.json, singleFlight).
const maxRiders = 16

// riderDigest is the form of a digest a rider carries (answerDigest).
var riderDigest = regexp.MustCompile(`^[A-Za-z0-9_-]{22}$`)

// rider is one shard instance sent with a mutation, checked.
type rider struct {
	name   string
	sh     *shard
	digest string // "" for none
	in     shardInput
}

// readRiders reads the riders, a JSON array, from dec: at most maxRiders,
// none twice (by shard and instance), each {"name": NAME, "digest":
// DIGEST, "request": REQUEST} with NAME among declared, DIGEST optional and
// REQUEST a body its shard's own request accepts (decodeRequest).
func readRiders(dec *jsontext.Decoder, declared []string) ([]rider, error) {
	if err := expect(dec, '[', "an array of shards"); err != nil {
		return nil, err
	}
	var riders []rider
	for dec.PeekKind() != ']' {
		if len(riders) == maxRiders {
			return nil, fmt.Errorf("more than %d shards", maxRiders)
		}
		rd, err := readRider(dec, declared)
		if err != nil {
			return nil, fmt.Errorf("shard %d: %w", len(riders)+1, err)
		}
		if slices.ContainsFunc(riders, func(o rider) bool { return o.name == rd.name && o.in.instance == rd.in.instance }) {
			return nil, fmt.Errorf("shard %s, instance %s, is given twice", rd.name, rd.in.instance)
		}
		riders = append(riders, rd)
	}
	if _, err := dec.ReadToken(); err != nil { // the closing bracket
		return nil, err
	}
	if len(riders) == 0 {
		return nil, errors.New("the array of shards is empty")
	}
	return riders, nil
}

// readRider reads one rider of readRiders.
func readRider(dec *jsontext.Decoder, declared []string) (rider, error) {
	if err := expect(dec, '{', "an object"); err != nil {
		return rider{}, err
	}
	var rd rider
	var request jsontext.Value
	for dec.PeekKind() != '}' {
		tok, err := dec.ReadToken()
		if err != nil {
			return rider{}, err
		}
		switch key := tok.String(); key {
		case "name":
			if tok, err = dec.ReadToken(); err != nil {
				return rider{}, err
			}
			if tok.Kind() != '"' || !slices.Contains(declared, tok.String()) {
				return rider{}, fmt.Errorf("%.40s is no shard the procedure or form declares", tok)
			}
			rd.name = tok.String()
		case "digest":
			if tok, err = dec.ReadToken(); err != nil {
				return rider{}, err
			}
			if tok.Kind() != '"' || !riderDigest.MatchString(tok.String()) {
				return rider{}, fmt.Errorf("the digest %.40s is not 22 characters of base64url", tok)
			}
			rd.digest = tok.String()
		case "request":
			raw, err := dec.ReadValue()
			if err != nil {
				return rider{}, err
			}
			request = raw.Clone() // raw is valid until the next read only
		default:
			return rider{}, fmt.Errorf("unknown member %.40q", key)
		}
	}
	if _, err := dec.ReadToken(); err != nil { // the closing brace
		return rider{}, err
	}
	if rd.name == "" || request == nil {
		return rider{}, errors.New(`a shard needs "name" and "request"`)
	}
	rd.sh = lookupShard(rd.name) // a declared shard exists
	in, err := rd.sh.decodeRequest(bytes.NewReader(request))
	if err != nil {
		return rider{}, fmt.Errorf("%s: %w", rd.name, err)
	}
	rd.in = in
	return rd, nil
}

// formRiders reads the riders of a submission in place from the value of
// its pair _shards, list, for a form that declares the shards declared.
func formRiders(list []string, declared []string) ([]rider, error) {
	if declared == nil {
		return nil, errors.New("the form declares no shard")
	}
	dec := jsontext.NewDecoder(strings.NewReader(list[0]))
	riders, err := readRiders(dec, declared)
	if err != nil {
		return nil, err
	}
	if _, err := dec.ReadToken(); err != io.EOF {
		return nil, errors.New("data after the array of shards")
	}
	return riders, nil
}

// inlineEntry is one shard answer carried in a mutation's answer: with HTML
// the content of a 200, without it the 204 of an unchanged digest.
type inlineEntry struct {
	Name     string  `json:"name"`
	Instance string  `json:"instance"`
	HTML     *string `json:"html,omitzero"`
	Token    string  `json:"token,omitzero"`
	Digest   string  `json:"digest"`
	Poll     *int64  `json:"poll,omitzero"`
}

// chainWarned holds the pairs of a procedure or form and a declared shard
// whose warning that the shard is behind other middleware was logged.
var chainWarned sync.Map

// renderInline renders, in request order, each rider whose shard cx.Refresh
// named, the handler of r serves and checkPlacement admits for r, after the
// function, called ownerName, of the endpoint owner returned; a failure
// leaves the rider out. Nothing renders for a function that redirected,
// failed or refreshes the page, and nothing more once r's context is done.
func renderInline(r *http.Request, cx *Cx, riders []rider, owner endpoint, ownerName string) []inlineEntry {
	if cx.refreshPage || cx.redirected || cx.failure != nil {
		return nil
	}
	ctx := r.Context()
	var entries []inlineEntry
	refused := false
	for _, rd := range riders {
		if ctx.Err() != nil {
			break
		}
		if !slices.Contains(cx.refresh, rd.name) || !servedHere(ctx, shardEndpoint.key, rd.name) {
			continue
		}
		// Never behind less than the shard's own chain, and never a second
		// chain inside this handler: the browser asks for it instead.
		if checkPlacement(ctx, rd.name) != nil {
			if _, warned := chainWarned.LoadOrStore([3]string{owner.key, ownerName, rd.name}, true); !warned {
				slog.WarnContext(ctx, "ui: a shard declared with ui.Refreshes is behind middleware that did not run for the call or submission; its render comes in a second request", owner.key, ownerName, "shard", rd.name)
			}
			continue
		}
		// The function's flash stays; a shard's render may set none.
		if !refused {
			refuseFlash(r, "a shard rendered inline")
			refused = true
		}
		if entry, ok := inlineAnswer(r, rd); ok {
			entries = append(entries, entry)
		}
	}
	return entries
}

// inlineAnswer renders the rider rd as its own request would, and returns
// its entry, or false when the render failed in any way: the browser then
// asks for it and gets the real outcome. A failure that is a 500 is logged.
func inlineAnswer(r *http.Request, rd rider) (inlineEntry, bool) {
	a, err := renderShardAnswer(r, rd.name, rd.sh, rd.in, rd.digest)
	_, chosen := errors.AsType[failStatus](err)
	switch {
	case errors.Is(err, errBadSent) || errors.Is(err, render.ErrShardNesting):
		slog.DebugContext(r.Context(), "ui: shard left out of the answer: a sent value does not decode or nests too deep", "shard", rd.name)
		return inlineEntry{}, false
	case chosen:
		return inlineEntry{}, false
	case err != nil:
		shardEndpoint.logFailed(r, rd.name, err)
		return inlineEntry{}, false
	case a.redirect.Redirected:
		return inlineEntry{}, false
	}
	entry := inlineEntry{Name: rd.name, Instance: rd.in.instance, Digest: a.digest}
	if a.poll != nil {
		ms := a.poll.Milliseconds()
		entry.Poll = &ms
	}
	if a.unchanged {
		return entry, true
	}
	if !utf8.Valid(a.html) {
		// JSON carries no invalid UTF-8; the shard's own answer does.
		slog.DebugContext(r.Context(), "ui: shard left out of the answer: its content is not UTF-8", "shard", rd.name)
		return inlineEntry{}, false
	}
	html := string(a.html)
	entry.HTML, entry.Token = &html, a.token
	return entry, true
}

// writeEnvelope writes v, a JSON answer that carries the content of shards,
// HTML, or the items of resources, which no browser may take for another
// type.
func writeEnvelope(rw http.ResponseWriter, v shardsAnswer) {
	body, _ := json.Marshal(v) // strings, numbers and valid JSON: cannot fail
	itemsHeader(rw.Header())
	_, _ = rw.Write(body) // the client went away; nothing to do
}

// shardsAnswer is the envelope: the answer of a call or a stay that
// carries the render of shards or the items of resources
// (resourceride.go): a call's result, as its plain answer is, the entries,
// the items and the generations of the live resources among them, each
// only when there are any; a stay has no result.
type shardsAnswer struct {
	Result    jsontext.Value   `json:"result,omitzero"`
	Shards    []inlineEntry    `json:"shards,omitzero"`
	Resources []jsontext.Value `json:"resources,omitzero"`
	Live      []ridingGen      `json:"live,omitzero"`
}
