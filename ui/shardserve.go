package ui

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// shardPath is where shard requests arrive: shardPath followed by the
// shard's name.
const shardPath = AssetsPath + "shard/"

// maxScopedSignals is how many signal values of the instance's scope a
// request may carry, beyond the limit of the body size; State refuses to
// create more inside a shard. Identities are bounded by their form: at most
// 8 levels of 6 digits and a 9-digit counter.
const maxScopedSignals = render.MaxScopedSignals

// tokenHeader carries the token of the markers of a shard's content.
const tokenHeader = "X-Templstack-Token"

// errBadSent marks a render again that failed because a sent value did not
// decode: the client's failure, answered with 400.
var errBadSent = errors.New("a sent value does not decode")

var (
	// instanceForm is a shard instance (render.InstanceForm).
	instanceForm = render.InstanceForm
	// counterForm is a signal's place inside its scope.
	counterForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,8})$`)
	// pageCounterForm is a whole number of at most 16 digits (exactNumber).
	pageCounterForm = regexp.MustCompile(`^(0|[1-9][0-9]{0,15})$`)
)

// exactNumber reports whether raw is a JSON number the browser holds
// exactly, a whole number from 0 to 2^53 - 1: the identity of a signal
// outside every shard, and a generation of the live connection.
func exactNumber(raw []byte) bool {
	return pageCounterForm.Match(raw) && (len(raw) < 16 || string(raw) <= "9007199254740991")
}

// signalID is a signal identity: n outside shards (instance ""), the text
// "INSTANCE:n" inside shard INSTANCE.
type signalID struct {
	instance string
	n        int
}

// in reports whether the identity was created inside shard instance or a
// shard nested in it.
func (id signalID) in(instance string) bool {
	return id.instance == instance || strings.HasPrefix(id.instance, instance+".")
}

// parseScopedID reads the identity of a signal created inside a shard or
// the page region, "INSTANCE:n" or "0:n".
func parseScopedID(s string) (signalID, bool) {
	instance, n, ok := strings.Cut(s, ":")
	if !ok || (instance != render.RegionInstance && !instanceForm.MatchString(instance)) || !counterForm.MatchString(n) {
		return signalID{}, false
	}
	count, err := strconv.Atoi(n)
	return signalID{instance: instance, n: count}, err == nil
}

// parseSignalID reads the identity of a signal argument: a JSON number for
// a signal outside every shard, a string "INSTANCE:n" for one inside.
func parseSignalID(raw jsontext.Value) (signalID, error) {
	switch raw.Kind() {
	case '0':
		if !exactNumber(raw) {
			return signalID{}, fmt.Errorf("identity %.40s is not an integer from 0 to 2^53-1", raw)
		}
		n, err := strconv.Atoi(string(raw))
		return signalID{n: n}, err
	case '"':
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return signalID{}, err
		}
		if id, ok := parseScopedID(s); ok {
			return id, nil
		}
	}
	return signalID{}, fmt.Errorf("identity %.40s is neither a number nor INSTANCE:n", raw)
}

// shardArg is one argument of a request, decoded by its parameter's type:
// the value, and for a signal argument the signal's identity.
type shardArg struct {
	value  reflect.Value
	signal bool
	id     signalID
}

// shardInput is a request after every check: the instance to render, the
// arguments and the values of the signals of the instance's scope, keyed by
// their identity's text.
type shardInput struct {
	instance string
	args     []shardArg
	scoped   map[string]render.Sent
}

// decodeRequest reads the body of a request for sh:
//
//	{"instance": "2", "args": [[0, "t", "go"], "10"], "signals": {"2:0": ["i", "3"]}}
//
// It is strict: an unknown or repeated member, a missing one, an instance or
// identity of another form, a signal of another scope, a signal value that
// does not decode by its type descriptor, a wrong argument count or an
// argument its parameter's type does not decode are errors. It reads the
// body as it goes and stops at the first argument beyond the shard's
// parameters and at the first signal beyond maxScopedSignals, so a long body
// is refused without being held in memory.
func (sh *shard) decodeRequest(body io.Reader) (shardInput, error) {
	dec := jsontext.NewDecoder(body) // refuses repeated names and invalid UTF-8
	in := shardInput{scoped: map[string]render.Sent{}}
	if err := expect(dec, '{', "an object"); err != nil {
		return shardInput{}, err
	}
	members := map[string]bool{}
	for dec.PeekKind() != '}' {
		tok, err := dec.ReadToken()
		if err != nil {
			return shardInput{}, err
		}
		name := tok.String()
		switch name {
		case "instance":
			err = readInstance(dec, &in)
		case "args":
			err = sh.readArgs(dec, &in)
		case "signals":
			err = readSignals(dec, &in)
		default:
			err = fmt.Errorf("unknown member %.40q", name)
		}
		if err != nil {
			return shardInput{}, err
		}
		members[name] = true
	}
	if _, err := dec.ReadToken(); err != nil { // the closing brace
		return shardInput{}, err
	}
	if err := bodyEnd(dec, "the object"); err != nil {
		return shardInput{}, err
	}
	if len(members) != 3 {
		return shardInput{}, errors.New(`the body needs "instance", "args" and "signals"`)
	}
	// The members come in any order, so the scopes are checked once the
	// instance is known.
	for key := range in.scoped {
		if id, _ := parseScopedID(key); !id.in(in.instance) {
			return shardInput{}, fmt.Errorf("signal %.40q is not of shard instance %.40s", key, in.instance)
		}
	}
	for i, arg := range in.args {
		if arg.signal && arg.id.instance != "" && arg.id.in(in.instance) {
			return shardInput{}, fmt.Errorf("argument %d: signal %.40s:%d belongs to the shard's own scope", i+1, arg.id.instance, arg.id.n)
		}
	}
	return in, nil
}

// expect reads the next token, which has to be of kind, described as what.
func expect(dec *jsontext.Decoder, kind jsontext.Kind, what string) error {
	tok, err := dec.ReadToken()
	if err != nil {
		return err
	}
	if tok.Kind() != kind {
		return fmt.Errorf("%s expected, got %s", what, tok.Kind())
	}
	return nil
}

// readInstance reads the instance, a string such as "2.1".
func readInstance(dec *jsontext.Decoder, in *shardInput) error {
	tok, err := dec.ReadToken()
	if err != nil {
		return err
	}
	if tok.Kind() != '"' || !instanceForm.MatchString(tok.String()) {
		return fmt.Errorf("instance %.40s is not of the form 1, 2.1, ...", tok)
	}
	in.instance = tok.String()
	return nil
}

// readArgs reads the arguments, one entry per parameter of sh.
func (sh *shard) readArgs(dec *jsontext.Decoder, in *shardInput) error {
	if err := expect(dec, '[', "an array of arguments"); err != nil {
		return err
	}
	// One signal may be passed twice; both entries must then agree.
	seen := map[signalID]string{}
	for dec.PeekKind() != ']' {
		i := len(in.args)
		if i == len(sh.params) {
			return fmt.Errorf("more than %d arguments", len(sh.params))
		}
		arg, entry, err := sh.params[i].read(dec)
		if err != nil {
			return fmt.Errorf("argument %d: %w", i+1, err)
		}
		if arg.signal {
			if earlier, ok := seen[arg.id]; ok && earlier != entry {
				return fmt.Errorf("argument %d: a signal given twice with two types or values", i+1)
			}
			seen[arg.id] = entry
		}
		in.args = append(in.args, arg)
	}
	if _, err := dec.ReadToken(); err != nil { // the closing bracket
		return err
	}
	if len(in.args) != len(sh.params) {
		return fmt.Errorf("%d arguments, want %d", len(in.args), len(sh.params))
	}
	return nil
}

// readSignals reads the values of the signals of the instance's scope, at
// most maxScopedSignals: "INSTANCE:n": [TYPE, value]. Each value is checked
// here, before the component runs, by the text alone: State decodes it
// again only when its own type has the same descriptor.
func readSignals(dec *jsontext.Decoder, in *shardInput) error {
	if err := expect(dec, '{', "an object of signals"); err != nil {
		return err
	}
	for dec.PeekKind() != '}' {
		if len(in.scoped) == maxScopedSignals {
			return fmt.Errorf("more than %d signals", maxScopedSignals)
		}
		tok, err := dec.ReadToken()
		if err != nil {
			return err
		}
		key := tok.String()
		if _, ok := parseScopedID(key); !ok {
			return fmt.Errorf("signal %.40q is not of the form INSTANCE:n", key)
		}
		if err := expect(dec, '[', "[TYPE, value]"); err != nil {
			return fmt.Errorf("signal %s: %w", key, err)
		}
		tok, err = dec.ReadToken()
		if err != nil {
			return err
		}
		if tok.Kind() != '"' {
			return fmt.Errorf("signal %s: a type descriptor expected, got %s", key, tok.Kind())
		}
		typeText := tok.String()
		raw, err := dec.ReadValue()
		if err != nil {
			return err
		}
		value := raw.Clone() // raw is valid until the next read only
		if err := expect(dec, ']', "the end of [TYPE, value]"); err != nil {
			return fmt.Errorf("signal %s: %w", key, err)
		}
		if err := render.ValidValue(typeText, value); err != nil {
			return fmt.Errorf("signal %s: %w", key, err)
		}
		in.scoped[key] = render.Sent{Type: typeText, Value: value}
	}
	_, err := dec.ReadToken() // the closing brace
	return err
}

// read reads one argument from dec: a plain value by the parameter's type,
// a signal as [id, TYPE, value] with TYPE the descriptor of the signal's
// value type, element by element, so a longer array is refused at its
// fourth element. For a signal, entry is its text, to compare two entries
// of one signal.
func (p shardParam) read(dec *jsontext.Decoder) (arg shardArg, entry string, err error) {
	if !p.signal {
		raw, err := dec.ReadValue()
		if err != nil {
			return shardArg{}, "", err
		}
		v, err := render.DecodeValue(raw, p.typ)
		return shardArg{value: v}, "", err
	}
	if err := expect(dec, '[', "signal [id, TYPE, value]"); err != nil {
		return shardArg{}, "", err
	}
	raw, err := dec.ReadValue() // valid until the next read
	if err != nil {
		return shardArg{}, "", err
	}
	id, err := parseSignalID(raw)
	if err != nil {
		return shardArg{}, "", err
	}
	tok, err := dec.ReadToken()
	if err != nil {
		return shardArg{}, "", err
	}
	if tok.Kind() != '"' || tok.String() != p.descriptor {
		return shardArg{}, "", fmt.Errorf("signal of type %.40s, want %s", tok, p.descriptor)
	}
	if raw, err = dec.ReadValue(); err != nil {
		return shardArg{}, "", err
	}
	v, err := render.DecodeValue(raw, p.value)
	if err != nil {
		return shardArg{}, "", err
	}
	entry = fmt.Sprintf("%v %s", id, raw)
	if err := expect(dec, ']', "the end of [id, TYPE, value]"); err != nil {
		return shardArg{}, "", err
	}
	return shardArg{value: v, signal: true, id: id}, entry, nil
}

// newShardHandler returns the handler of shard requests, for paths under
// shardPath. Every check runs before the shard's function, because the
// request comes from the browser and is user input.
func newShardHandler() http.Handler {
	return newShardHandlerWith(crossOrigin)
}

// newShardHandlerWith is newShardHandler with its own cross-origin
// protection, so tests can trust origins without changing the program's.
func newShardHandlerWith(protection *http.CrossOriginProtection) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { serveShard(rw, r, protection) })
}

func serveShard(rw http.ResponseWriter, r *http.Request, protection *http.CrossOriginProtection) {
	// The content belongs to one request's values; no cache may reuse it.
	rw.Header().Set("Cache-Control", "no-store")
	name, _ := strings.CutPrefix(r.URL.Path, shardPath)
	// As for calls: the checks, the name, the middleware, the body, bounded
	// before the middleware, which may read it too.
	if !checkPost(rw, r, protection, shardEndpoint, name) {
		return
	}
	sh := lookupShard(name)
	if sh == nil || !servedHere(r.Context(), shardEndpoint.key, name) {
		answerNotFound(rw, r)
		return
	}
	r.Body = http.MaxBytesReader(rw, r.Body, maxBody)
	serveBehind(rw, r, chainOf(shardEndpoint.key, name), func(rw http.ResponseWriter, r *http.Request) {
		markVisitor(rw, r, shardEndpoint, name)
		in, err := sh.decodeRequest(r.Body)
		if err != nil {
			refuseBody(rw, r, err)
			return
		}
		answerShard(rw, r, name, sh, in)
	})
}

// answerShard renders sh for the checked input in and writes the answer:
// 200 with the content and its digest (shardpoll.go), 204 without it when
// the request carries the same digest, 400 when a sent value fails to decode after the
// checks passed (State refuses it; the output is not sent) or when the
// instance nests the shards the content places too deep, the plain answer
// of the status the content chose by Fail, 500 without detail for any other
// failure. It is a function of its own so a test can
// reach the late 400, which the checks before the render make unreachable
// through the wire.
func answerShard(rw http.ResponseWriter, r *http.Request, name string, sh *shard, in shardInput) {
	refuseFlash(r, "a shard rendered again")
	a, err := renderShardAnswer(r, name, sh, in, r.Header.Get(digestHeader))
	if errors.Is(err, errBadSent) {
		answerError(rw, r, "400 bad request: "+refusalText(err), http.StatusBadRequest)
		return
	}
	if errors.Is(err, render.ErrShardNesting) {
		// The client named an instance too deep for the shards its content
		// places; the page could not have rendered it. The rest of the
		// error may come from the application, so it is not sent.
		answerError(rw, r, "400 bad request: "+render.ErrShardNesting.Error(), http.StatusBadRequest)
		return
	}
	if status, ok := errors.AsType[failStatus](err); ok {
		// The status the application chose, not logged; no token, as
		// for any failure.
		answerFailure(rw, r, int(status))
		return
	}
	if err != nil {
		shardEndpoint.failed(rw, r, name, err)
		return
	}
	if a.redirect.Redirected {
		answerEndpointRedirect(rw, r, a.redirect.Redirect, shardEndpoint, name)
		return
	}
	if a.poll != nil {
		rw.Header().Set(pollHeader, strconv.FormatInt(a.poll.Milliseconds(), 10))
	}
	rw.Header().Set(digestHeader, a.digest)
	if a.unchanged {
		// The page shows this content already: no body, no token.
		rw.WriteHeader(http.StatusNoContent)
		return
	}
	rw.Header().Set("Content-Type", "text/html; charset=utf-8")
	if a.token != "" {
		rw.Header().Set(tokenHeader, a.token)
	}
	_, _ = rw.Write(a.html) // the client went away; nothing to do
}

// shardAnswer is a render again, written as a shard's answer or carried in
// a mutation's (singleflight.go).
type shardAnswer struct {
	html   []byte
	token  string
	digest string
	// poll is the wait the render asked for (PollIn), nil for none.
	poll *time.Duration
	// unchanged: the digest is the one the request carried, sent.
	unchanged bool
	// redirect is the redirect the render recorded; there is no content.
	redirect render.Outcome
}

// renderShardAnswer renders sh, the shard name, for the request r and its
// checked input in, as render does, and returns the answer with its digest,
// unchanged when it equals sent ("" for none). The errors are render's.
func renderShardAnswer(r *http.Request, name string, sh *shard, in shardInput, sent string) (shardAnswer, error) {
	rc := &render.Context{ShardRender: true}
	rc.KeepTable()
	html, token, redirect, err := sh.render(r, rc, name, in)
	if err != nil || redirect.Redirected {
		return shardAnswer{redirect: redirect}, err
	}
	a := shardAnswer{html: html, token: token}
	if rc.PollAsked {
		a.poll = &rc.Poll
	}
	// The digest leaves out shard state no marker reads: it changes nothing
	// shown. A 204 leaves the browser's value, which the next request sends.
	shown := slices.Concat(bytes.TrimSuffix(html, []byte(rc.SignalTable())), []byte(rc.ShownTable()))
	a.digest = answerDigest(shown, token, templ.GetNonce(r.Context()))
	a.unchanged = sent == a.digest
	return a, nil
}

// render renders the content of sh, the shard name, without the shard's
// comments, in the render context rc, for the request r and its checked
// input, and returns it with the token its
// markers carry ("" for markers without one). The content renders in the
// instance's scope, so its signals get the identities they have on the page,
// and start from the values the browser sent. A status the render asks for,
// as through NotFound, is ignored: the answer is the content. A redirect
// the render recorded (ui.Redirect, ui.Moved) is returned as redirect,
// whatever error the render returned, and then there is no content; so is a
// failure with a status (ui.Fail), as the error failure gives. A panic
// becomes an error that holds the stack, without argument values.
func (sh *shard) render(r *http.Request, rc *render.Context, name string, in shardInput) (html []byte, token string, redirect render.Outcome, err error) {
	defer func() {
		// A sent value that did not decode makes the request the client's
		// failure, whatever else happened; the output is not sent.
		if bad := rc.RestoreError(); bad != nil {
			html, token, redirect, err = nil, "", render.Outcome{}, fmt.Errorf("%w: %w", errBadSent, bad)
		}
	}()
	defer recoverPanic(&err)
	ctx := render.With(r.Context(), rc)
	// The request that the shard's components and ui.Request see is the
	// shard request, carrying the render context.
	rc.Request = r.WithContext(ctx)
	args := make([]reflect.Value, len(in.args))
	// A signal passed twice is one signal, also in the render again.
	type made struct {
		id  signalID
		typ reflect.Type
	}
	signals := map[made]reflect.Value{}
	for i, arg := range in.args {
		if !arg.signal {
			args[i] = arg.value
			continue
		}
		key := made{arg.id, sh.params[i].typ}
		if _, ok := signals[key]; !ok {
			signals[key] = render.MakeSignal(key.typ, rc, rc.KnownID(arg.id.instance, arg.id.n), arg.value)
		}
		args[i] = signals[key]
	}
	rc.Restore(in.scoped)
	held := make([]any, len(args))
	for i, a := range args {
		held[i] = a.Interface()
	}
	defer rc.HoldArguments(name, held)()
	var buf bytes.Buffer
	// A resource read in the function or the render may stop it, with an
	// outcome to answer (stoppable).
	err = stoppable(func() error {
		c, _ := sh.fn.Call(args)[0].Interface().(templ.Component)
		if c == nil {
			return errors.New("the function returned no component")
		}
		return c.Render(render.ShardScope(ctx, in.instance, name), &buf)
	})
	if rc.Outcome.Failed {
		return nil, "", render.Outcome{}, failure("ui.Fail", rc.Outcome.Status)
	}
	if rc.Outcome.Ended() {
		return nil, "", rc.Outcome, nil
	}
	if err != nil {
		return nil, "", render.Outcome{}, err
	}
	if render.MarkerTokens {
		token = rc.Token()
	}
	// The answer ends with its signal table, which the digest covers.
	buf.WriteString(rc.SignalTable())
	if err := rc.TableError(); err != nil {
		return nil, "", render.Outcome{}, err
	}
	return buf.Bytes(), token, render.Outcome{}, nil
}
