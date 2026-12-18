package ui

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// The live connection of the test helpers (uitest.Client.Live): the body a
// page connects with and the reader of its frames, beside the code that
// writes them. Installed under ui/internal/link.

func init() {
	link.EncodeLive = encodeLive
	link.ReadLiveFrame = readLiveFrame
	link.WatchEmits = watchEmits
	link.AttachHeader = func(conn string, id int) http.Header {
		return http.Header{attachHeader: {conn + "." + strconv.Itoa(id)}}
	}
	link.ReadLiveValue = func(typ string, value []byte, t reflect.Type) (reflect.Value, error) {
		typed, err := json.Marshal([]any{typ, jsontext.Value(value)})
		if err != nil {
			return reflect.Value{}, err
		}
		return readTyped(typed, t)
	}
}

// emitWatchers are the functions that see each accepted Emit and EmitFor
// (uitest.RecordEmits), by a key of their own.
// any tells, without the lock, whether there is one: a program without
// tests has none, and its emits take no lock.
var emitWatchers = struct {
	sync.Mutex
	any atomic.Bool
	fns map[*byte]func(name, audience, detail string)
}{fns: map[*byte]func(name, audience, detail string){}}

// watchEmit tells every watcher of an accepted emit.
func watchEmit(name, audience, detail string) {
	if !emitWatchers.any.Load() {
		return
	}
	emitWatchers.Lock()
	defer emitWatchers.Unlock()
	for _, fn := range emitWatchers.fns {
		fn(name, audience, detail)
	}
}

// watchEmits has fn see each accepted emit until stop is called.
func watchEmits(fn func(name, audience, detail string)) (stop func()) {
	key := new(byte)
	emitWatchers.Lock()
	defer emitWatchers.Unlock()
	emitWatchers.fns[key] = fn
	emitWatchers.any.Store(true)
	return func() {
		emitWatchers.Lock()
		defer emitWatchers.Unlock()
		delete(emitWatchers.fns, key)
		emitWatchers.any.Store(len(emitWatchers.fns) > 0)
	}
}

// encodeLive returns the path and the body of the live connection page, an
// answer's body, holds while it is shown, as the runtime lists it: each
// live shard placed with the markers of token, with the generation its
// instances share or 0, then the resources of listed with the generation
// the page's table carries for each, or the one stated (link.LiveResource),
// then each server event its window handlers listen to, at most
// liveMaxNames names in sorted order, the shards first.
func encodeLive(page, token string, listed []link.LiveResource) (string, []byte, error) {
	gens := map[string]string{}
	for _, s := range render.ShardStarts(page, token) {
		switch gen, seen := gens[s.Name]; {
		case s.Live == "":
		case !seen:
			gens[s.Name] = s.Live
		case gen != s.Live:
			gens[s.Name] = "0"
		}
	}
	shards := map[string]uint64{}
	for _, name := range slices.Sorted(maps.Keys(gens)) {
		if len(shards) == liveMaxNames {
			break
		}
		gen, err := strconv.ParseUint(gens[name], 10, 64)
		if err != nil {
			return "", nil, fmt.Errorf("live shard %s: generation %q", name, gens[name])
		}
		shards[name] = gen
	}
	resources, err := listedResources(page, token, listed)
	if err != nil {
		return "", nil, err
	}
	if len(shards)+len(resources) > liveMaxNames {
		return "", nil, fmt.Errorf("%d live shards and %d resources; a connection lists at most %d names", len(shards), len(resources), liveMaxNames)
	}
	events := render.ServerEvents(page, token)
	events = events[:min(len(events), liveMaxNames-len(shards)-len(resources))]
	body, err := json.Marshal(struct {
		Shards    map[string]uint64 `json:"shards"`
		Resources map[string]uint64 `json:"resources,omitempty"`
		Events    []string          `json:"events,omitempty"`
	}{shards, resources, events}, json.Deterministic(true))
	return livePath, body, err
}

// listedResources returns the generation of each resource of listed by its
// name: the one stated, else the one the table of page with token carries
// (member l), which fails when it carries none. A resource twice fails.
func listedResources(page, token string, listed []link.LiveResource) (map[string]uint64, error) {
	var out map[string]uint64
	for _, l := range listed {
		name, _, ok := render.ResourceOf(l.Resource)
		if !ok {
			return nil, fmt.Errorf("%T is no resource", l.Resource)
		}
		gen := l.Gen
		if _, twice := out[name]; twice {
			return nil, fmt.Errorf("resource %s is listed twice", name)
		}
		if !l.AtGen {
			var carried bool
			if gen, carried = render.TableLive(page, token, name); !carried {
				return nil, fmt.Errorf("the page carries no generation of resource %s: it shows it live only when a reactive read follows it; state one with ListeningAt", name)
			}
		}
		if out == nil {
			out = map[string]uint64{}
		}
		out[name] = gen
	}
	return out, nil
}

// withResources returns into with resources after it when the frame
// fields has one field more than into holds: the open and names frames end
// with RESOURCES only when the connection's body listed some.
func withResources(fields []jsontext.Value, into []any, resources *[]string) []any {
	if len(fields) == len(into)+2 {
		return append(into, resources)
	}
	return into
}

// readLiveFrame reads one line of a live connection by the form its kind
// has, and fails for another form.
func readLiveFrame(line []byte) (link.LiveFrame, error) {
	var fields []jsontext.Value
	if err := json.Unmarshal(line, &fields); err != nil || len(fields) == 0 {
		return link.LiveFrame{}, fmt.Errorf("the line %.80s is no frame", line)
	}
	var f link.LiveFrame
	if err := json.Unmarshal(fields[0], &f.Kind); err != nil {
		return f, fmt.Errorf("the line %.80s is no frame", line)
	}
	var into []any
	switch f.Kind {
	case liveFrameOpen:
		var bound int64
		into = []any{&f.Shards, &f.Events, &bound, &f.Conn}
		into = withResources(fields, into, &f.Resources)
	case liveFrameNames:
		var bound int64
		var token string
		into = []any{&f.Shards, &f.Events, &bound, &token}
		into = withResources(fields, into, &f.Resources)
	case liveFrameRefresh, liveFrameResource:
		var gen uint64
		into = []any{&f.Name, &gen}
	case liveFrameEvent:
		into = []any{&f.Name, &f.Detail}
	case frameAttach:
		into = []any{&f.Stream, &f.Type}
	case frameValue:
		into = []any{&f.Stream, (*jsontext.Value)(&f.Value)}
	case frameEnd, frameFail:
		into = []any{&f.Stream}
	case framePing, liveFrameReconnect, frameShutdown:
	default:
		return f, fmt.Errorf("the line %.80s is a frame of unknown kind", line)
	}
	if len(fields) != len(into)+1 {
		return f, fmt.Errorf("the %s frame %.80s has %d fields", f.Kind, line, len(fields))
	}
	for i, to := range into {
		if err := json.Unmarshal(fields[i+1], to); err != nil {
			return f, fmt.Errorf("the %s frame %.80s: %w", f.Kind, line, err)
		}
	}
	return f, nil
}
