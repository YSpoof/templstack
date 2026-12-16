package ui

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// The requests of the test helpers (ui/uitest), written by the code that
// reads them: a test never spells a path, a header or a body. Installed
// under ui/internal/link.

func init() {
	link.EncodeCall = encodeCall
	link.FormRiders = formRidersPair
	link.EncodeStream = encodeStream
	link.EncodeResource = encodeResource
	link.EncodeShard = encodeShard
	link.FormTarget = formTarget
	link.FormFiles = formFiles
	link.RequestHeaders = requestHeaders
}

// convertArgs checks args, the arguments of a test's call, against params,
// the parameter types, as a call site checks them, and returns them as
// values of those types (design decision 2 of add-test-helpers). what names
// the callee in the message of a wrong count.
func convertArgs(what string, params []reflect.Type, args []any) ([]reflect.Value, error) {
	if len(args) != len(params) {
		plural := "s"
		if len(params) == 1 {
			plural = ""
		}
		return nil, fmt.Errorf("%s takes %d argument%s, got %d", what, len(params), plural, len(args))
	}
	out := make([]reflect.Value, len(args))
	for i, a := range args {
		v, err := convertArg(a, params[i])
		if err != nil {
			return nil, fmt.Errorf("argument %d is %w", i+1, err)
		}
		out[i] = v
	}
	return out, nil
}

// maxExactInt is the largest magnitude of an int a float64 holds exactly.
const maxExactInt = 1 << 53

// convertArg returns a as a value of type p: taken when assignable, else
// converted from a default type of an untyped constant when nothing is
// lost.
func convertArg(a any, p reflect.Type) (reflect.Value, error) {
	if a == nil {
		return reflect.Value{}, fmt.Errorf("nil, the parameter is of type %s", p)
	}
	v := reflect.ValueOf(a)
	if v.Type().AssignableTo(p) {
		out := reflect.New(p).Elem()
		out.Set(v)
		return out, nil
	}
	ok, problem := false, ""
	switch x := a.(type) {
	case int:
		switch p.Kind() {
		case reflect.Int:
			ok = true
		case reflect.Float64:
			ok, problem = x >= -maxExactInt && x <= maxExactInt, "an int beyond 2^53, which a float64 does not hold exactly"
		}
	case float64:
		switch p.Kind() {
		case reflect.Float64:
			ok = true
		case reflect.Int:
			whole := !math.IsNaN(x) && !math.IsInf(x, 0) && x == math.Trunc(x)
			ok, problem = whole && x >= math.MinInt && x < math.MaxInt, "a float64 that is not a whole number in the range of int"
		}
	case string:
		ok = p.Kind() == reflect.String
	case bool:
		ok = p.Kind() == reflect.Bool
	}
	switch {
	case ok:
		return v.Convert(p), nil
	case problem != "":
		return reflect.Value{}, fmt.Errorf("%s (%v), the parameter is of type %s", problem, a, p)
	}
	return reflect.Value{}, fmt.Errorf("of type %s, the parameter of type %s", v.Type(), p)
}

// encodeArgs writes the arguments as the body of a call: a JSON array of
// encoded values.
func encodeArgs(args []reflect.Value) ([]byte, error) {
	entries := make([]any, len(args))
	for i, a := range args {
		entry, err := render.EncodeValue(a)
		if err != nil {
			return nil, fmt.Errorf("argument %d: %w", i+1, err)
		}
		entries[i] = entry
	}
	return json.Marshal(entries)
}

// encodeCall returns the path and the body of a call of the procedure proc,
// a declared procedure value, with args, carrying riders, and the type of
// its result.
func encodeCall(proc any, args []any, riders []link.Rider) (path string, body []byte, result reflect.Type, err error) {
	name, ok := render.ProcOf(proc)
	if _, stream := render.StreamOf(proc); !ok || stream {
		return "", nil, nil, fmt.Errorf("%T is no procedure", proc)
	}
	p := lookupProc(name)
	if p == nil {
		return "", nil, nil, errors.New("the procedure was never created")
	}
	values, err := convertArgs("procedure "+name, p.params, args)
	if err != nil {
		return "", nil, nil, err
	}
	if body, err = encodeArgs(values); err != nil || len(riders) == 0 {
		return callPath + name, body, p.fn.Type().Out(0), err
	}
	shards, err := ridersValue("procedure "+name, p.refreshes(), riders)
	if err != nil {
		return "", nil, nil, err
	}
	body, err = json.Marshal(struct {
		Args   jsontext.Value `json:"args"`
		Shards jsontext.Value `json:"shards"`
	}{body, shards})
	return callPath + name, body, p.fn.Type().Out(0), err
}

// ridersValue returns the JSON array of riders as the runtime sends them
// with a call or submission of what, which declares the shards declared.
func ridersValue(what string, declared []string, riders []link.Rider) (jsontext.Value, error) {
	if len(riders) > maxRiders {
		return nil, fmt.Errorf("%d placements; a call or submission carries at most %d", len(riders), maxRiders)
	}
	out := make([]any, len(riders))
	for i, rd := range riders {
		if !slices.Contains(declared, rd.Name) {
			return nil, fmt.Errorf("shard %s is no shard %s declares with ui.Refreshes", rd.Name, what)
		}
		out[i] = struct {
			Name    string         `json:"name"`
			Request jsontext.Value `json:"request"`
		}{rd.Name, rd.Body}
	}
	return json.Marshal(out)
}

// formRidersPair returns the pair _shards that carries riders in a
// submission in place of the form name.
func formRidersPair(name string, riders []link.Rider) (pair, value string, err error) {
	f := lookupForm(name)
	if f == nil {
		return "", "", errors.New("the form was never created")
	}
	shards, err := ridersValue("form "+name, f.refreshes(), riders)
	return render.ShardsPair, string(shards), err
}

// encodeStream returns the path and the body of a request of the stream
// stream, a declared stream value, with args, and the type of its values.
func encodeStream(stream any, args []any) (path string, body []byte, value reflect.Type, err error) {
	name, ok := render.StreamOf(stream)
	if !ok {
		return "", nil, nil, fmt.Errorf("%T is no stream", stream)
	}
	p := lookupEntry(name)
	if p == nil || p.stream == nil {
		return "", nil, nil, errors.New("the stream was never created")
	}
	values, err := convertArgs("stream "+name, p.params, args)
	if err != nil {
		return "", nil, nil, err
	}
	body, err = encodeArgs(values)
	return streamPath + name, body, p.stream.send.In(0), err
}

// encodeResource returns the path and the body of a request of the
// resource resource, a declared resource value, with one set of args, and
// the type of its result.
func encodeResource(resource any, args []any) (path string, body []byte, result reflect.Type, err error) {
	name, p, values, err := resourceArgs(resource, args)
	if err != nil {
		return "", nil, nil, err
	}
	set, err := encodeArgs(values)
	return resourcePath + name, append(append([]byte{'['}, set...), ']'), p.fn.Type().Out(0), err
}

// resourceArgs returns the name and the registration of resource, a
// declared resource value, and args checked against its parameters.
func resourceArgs(resource any, args []any) (string, *proc, []reflect.Value, error) {
	name, _, ok := render.ResourceOf(resource)
	if !ok {
		return "", nil, nil, fmt.Errorf("%T is no resource", resource)
	}
	p := lookupResource(name)
	if p == nil {
		return "", nil, nil, errors.New("the resource was never created")
	}
	values, err := convertArgs("resource "+name, p.params, args)
	return name, p, values, err
}

// encodeShard returns the path and the body of a request of the shard name
// for its placement instance, whose arguments the page wrote as placed.
// Without args the placed arguments are sent; with args, checked as call
// arguments, their values, a signal argument keeping its identity. signals
// is the JSON object of the signals of the instance's scope, "" for none.
func encodeShard(name, instance, placed, signals string, args []any) (path string, body []byte, err error) {
	sh := lookupShard(name)
	if sh == nil {
		return "", nil, fmt.Errorf("shard %s was never created", name)
	}
	var entries []jsontext.Value
	if err := json.Unmarshal([]byte(placed), &entries); err != nil || len(entries) != len(sh.params) {
		return "", nil, fmt.Errorf("the placed arguments of shard %s do not fit its %d parameters", name, len(sh.params))
	}
	var values []reflect.Value
	if len(args) > 0 {
		types := make([]reflect.Type, len(sh.params))
		for i, p := range sh.params {
			types[i] = p.value
		}
		if values, err = convertArgs("shard "+name, types, args); err != nil {
			return "", nil, err
		}
	}
	out := make([]any, len(entries))
	for i, p := range sh.params {
		out[i], err = shardEntry(p, entries[i], values, i)
		if err != nil {
			return "", nil, fmt.Errorf("shard %s, argument %d: %w", name, i+1, err)
		}
	}
	if signals == "" {
		signals = "{}"
	}
	body, err = json.Marshal(map[string]any{"instance": instance, "args": out, "signals": jsontext.Value(signals)})
	return shardPath + name, body, err
}

// shardEntry returns argument i of a shard request: the placed entry, or
// the value values[i] when there are values; a signal as [id, TYPE, value]
// with the placed identity.
func shardEntry(p shardParam, placed jsontext.Value, values []reflect.Value, i int) (any, error) {
	var value any = placed
	if values != nil {
		encoded, err := render.EncodeValue(values[i])
		if err != nil {
			return nil, err
		}
		value = encoded
	}
	if !p.signal {
		return value, nil
	}
	var signal []jsontext.Value
	err := json.Unmarshal(placed, &signal)
	if err == nil && len(signal) == 1 {
		// ShardStarts resolves [id] in the answer's signal table.
		return nil, fmt.Errorf("the placed signal %s has no entry in the signal table of the answer", signal[0])
	}
	if err != nil || len(signal) < 3 {
		return nil, errors.New("the placed signal is not [id, TYPE, value]")
	}
	if values == nil {
		value = signal[2]
	}
	return []any{signal[0], p.descriptor, value}, nil
}

// formTarget returns the URL that the form form, a declared form value or
// an instance of one (Form.At), posts to from page, a path and query, and
// the form's name.
func formTarget(page string, form any) (target, name string, err error) {
	name, key, ok := render.FormOf(form)
	if !ok {
		return "", "", fmt.Errorf("%T is no form", form)
	}
	if lookupForm(name) == nil {
		return "", "", errors.New("the form was never created")
	}
	u, err := url.Parse(page)
	if err != nil || !strings.HasPrefix(page, "/") || strings.HasPrefix(page, "//") || u.Host != "" {
		return "", "", fmt.Errorf("the page %q is not a path that starts with one /", page)
	}
	action, err := url.Parse(render.FormAction(u, name, key))
	if err != nil {
		return "", "", err
	}
	return u.ResolveReference(action).RequestURI(), name, nil
}

// formFiles returns the field paths of the file fields of the form name,
// whose submission is multipart; none for a form that is not registered.
func formFiles(name string) []string {
	if f := lookupForm(name); f != nil {
		return render.FileFields(f.fields)
	}
	return nil
}

// requestHeaders returns the headers a browser and its runtime send with a
// request of kind, from a page of origin. Sec-Fetch-Site goes to a
// trustworthy origin only: https, or a plain HTTP page on the local
// machine. A browser sends no Sec-Fetch-* header from any other plain HTTP
// page.
func requestHeaders(kind link.RequestKind, origin string) http.Header {
	h := http.Header{}
	if u, err := url.Parse(origin); err == nil && (u.Scheme == "https" || localHost(u.Host)) {
		site := "same-origin"
		if kind == link.DocumentLoad {
			site = "none"
		}
		h.Set("Sec-Fetch-Site", site)
	}
	switch kind {
	case link.DocumentLoad:
		return h
	case link.Navigation:
		h.Set(navigateHeader, "1")
		return h
	case link.CallRequest, link.ShardRequest, link.StreamRequest:
		h.Set("Content-Type", "application/json")
		h.Set(requestHeader, "1")
	case link.Submission:
	case link.SubmissionInPlace:
		h.Set(requestHeader, "1")
	default:
		panic(fmt.Sprintf("ui: request kind %d unknown", kind))
	}
	h.Set("Origin", origin)
	return h
}
