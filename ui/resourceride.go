package ui

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
)

// Resources in a mutation's answer (single flight): a procedure or form
// declared with Refreshes gets, with its call or its submission in place,
// the sets of arguments of its declared resources that the page shows
// ("resources": [[NAME, ARGS], ...], as a page data request names them),
// and its answer carries, for each resource its function named with
// cx.Refresh, the item its endpoint would answer for each set, so the
// browser needs no second request. Each resource runs as one call of its
// endpoint (rideBatch), behind its own chain, against the endpoint's
// request built from the mutation's request as it entered the mutation's
// middleware.

// readResourceRiders reads the reads a mutation carries from dec: an array
// of 1 to maxResourceSets reads, [NAME, ARGS] each, none twice (readReads),
// NAME among declared, its arguments decoded strictly as its endpoint
// decodes them.
func readResourceRiders(dec *jsontext.Decoder, declared []string) ([]resourceRead, error) {
	return readReads(dec, "reads", "read", func(dec *jsontext.Decoder) (resourceRead, error) {
		return readRead(dec, func(name string) (*proc, error) {
			p := lookupResource(name)
			if p == nil || !slices.Contains(declared, name) {
				return nil, fmt.Errorf("%.40q is no resource the procedure or form declares", name)
			}
			return p, nil
		})
	})
}

// formResourceRiders reads the reads of a submission in place from the
// value of its pair _resources, list, for a form that declares the
// resources declared.
func formResourceRiders(list []string, declared []string) ([]resourceRead, error) {
	if declared == nil {
		return nil, errors.New("the form declares no resource")
	}
	dec := jsontext.NewDecoder(strings.NewReader(list[0]))
	reads, err := readResourceRiders(dec, declared)
	if err != nil {
		return nil, err
	}
	return reads, bodyEnd(dec, "the body")
}

// formEnteredKey is the key of the request context that holds, for a
// submission of a route tree's page whose form declares resources, the
// request as it entered the page's middleware (formPost, entered): the
// request its riding reads' endpoint requests are built from.
type formEnteredKey struct{}

// ridingKey is the key of the context of the riding reads' runs: their
// chains name the visitor of the request as it arrived (SnapshotVisitor),
// after the function that may have given the answer's, which stays.
type ridingKey struct{}

// nullItem is the item of a read that rides in no answer.
var nullItem = jsontext.Value("null")

// rideResources runs reads, those a mutation's request r carried, after
// its function returned with cx, and returns their items, one per read in
// the order of reads, null for a read not run, or nil when none ran, and
// the generation of each live resource whose reads ride (rideBatch), in
// the order of first read, nil for none. A read runs when the function named its resource with cx.Refresh and did
// not redirect, fail or refresh the page, and the handler of r serves the
// resource: each resource's reads run as one call of its endpoint
// (rideBatch), with the endpoint's request for the visitor of in, the
// mutation's request as it entered its middleware, and its items are
// those the endpoint answers. A chain that answers itself, a set that
// redirects, a deadline or a panic of its middleware (logged) leaves the
// resource's reads out: the browser asks for them and gets that answer,
// and the mutation's answer stands. What the runs write goes nowhere:
// the mutation's answer carries their items alone. Once r's context ends
// (a middleware's timeout, a client gone) the run under way sees its
// context end and nothing more runs.
func rideResources(r, in *http.Request, cx *Cx, reads []resourceRead) (items []jsontext.Value, gens []ridingGen) {
	if len(reads) == 0 || in == nil || cx.refreshPage || cx.redirected || cx.failure != nil {
		return nil, nil
	}
	ctx, cancel := context.WithCancel(in.Context())
	defer cancel()
	defer context.AfterFunc(r.Context(), cancel)()
	// What a run writes goes nowhere: one whose context ends answers nothing.
	in = in.WithContext(context.WithValue(context.WithValue(ctx, arrivedKey{}, noClient), ridingKey{}, true))
	items = make([]jsontext.Value, len(reads))
	carried := false
	for _, name := range namesOf(reads) {
		if ctx.Err() != nil {
			break
		}
		if !slices.Contains(cx.refreshResources, name) || servedResource(ctx, name) == nil {
			continue
		}
		at, sets := readsOf(reads, name)
		got, gen := rideBatch(r, in, name, sets)
		for j, item := range got {
			items[at[j]] = item
			carried = true
		}
		if got != nil && gen != nil {
			gens = append(gens, *gen)
		}
	}
	if !carried {
		return nil, nil
	}
	for i, item := range items {
		if item == nil {
			items[i] = nullItem
		}
	}
	return items, gens
}

// ridingGen is the generation of a live resource whose reads ride in a
// mutation's answer, [NAME, GEN] in its member "live".
type ridingGen [2]any

// rideBatch runs sets, the reads of the resource name a mutation's request
// r carried, as one call of its endpoint for the visitor of in: behind the
// resource's chain (serveResourceChain), with the request its endpoint
// would get (endpointRequest), run with the request that chain hands on
// (readItems), as each resource of a page data request is (answerBatch).
// It returns their items, nil when they ride in no answer, and, for a live
// resource, its generation for the audience of the request the chain
// handed on, the audience of the page's live connection (handsOn), read
// before the reads run (liveGenOf). A panic of the resource's middleware,
// or an audience that fails, is logged and leaves them out.
func rideBatch(r, in *http.Request, name string, sets []resourceRead) (got [][]byte, gen *ridingGen) {
	var err error
	defer func() {
		if err != nil {
			resourceEndpoint.logFailed(r, name, err)
			got, gen = nil, nil
		}
	}()
	defer recoverPanic(&err) // a panic of the chain
	serveResourceChain(&discardWriter{header: http.Header{}}, endpointRequest(r, in, name, sets), name, func(rw http.ResponseWriter, e *http.Request) bool {
		g, live, failed := func() (g uint64, live bool, failed error) {
			defer recoverPanic(&failed) // a panic of the audience's function, not the chain's to recover
			return liveGenOf(e.Context(), name)
		}()
		if failed != nil {
			err = failed
			return false
		}
		if live {
			gen = &ridingGen{name, g}
		}
		items, _, ended := readItems(rw, e, sets)
		if !ended {
			got = items
		}
		return !ended
	})
	return got, gen
}

// readCallRiders reads the members of a call's object after its opening
// brace: "args", required, and "shards" (readRiders) and "resources"
// (readResourceRiders), at least one, each only when the procedure
// declares shards or resources (declared), in any order.
func readCallRiders(dec *jsontext.Decoder, params []reflect.Type, d declared) (args []reflect.Value, riders []rider, reads []resourceRead, err error) {
	read := map[string]bool{}
	for dec.PeekKind() != '}' {
		tok, err := dec.ReadToken()
		if err != nil {
			return nil, nil, nil, err
		}
		key := tok.String() // tok is valid until the next read only; a name twice is the decoder's error
		switch {
		case key == "args":
			if err = expect(dec, '[', "an array of arguments"); err == nil {
				args, err = readCallArgs(dec, params)
			}
		case key == "shards" && d.shards != nil:
			riders, err = readRiders(dec, d.shards)
		case key == "resources" && d.resources != nil:
			reads, err = readResourceRiders(dec, d.resources)
		default:
			err = fmt.Errorf("unknown member %.40q", key)
		}
		if err != nil {
			return nil, nil, nil, err
		}
		read[key] = true
	}
	if _, err := dec.ReadToken(); err != nil { // the closing brace
		return nil, nil, nil, err
	}
	if !read["args"] || len(read) < 2 {
		return nil, nil, nil, errors.New(`the body needs "args" and "shards" or "resources"`)
	}
	return args, riders, reads, nil
}

// formAllRiders reads the values of a submission's pairs _shards,
// shardsList, and _resources, resourcesList, for a form that declares d;
// nil for a pair it does not carry.
func formAllRiders(shardsList, resourcesList []string, d declared) (riders []rider, reads []resourceRead, err error) {
	if shardsList != nil {
		if riders, err = formRiders(shardsList, d.shards); err != nil {
			return nil, nil, err
		}
	}
	if resourcesList != nil {
		if reads, err = formResourceRiders(resourcesList, d.resources); err != nil {
			return nil, nil, err
		}
	}
	return riders, reads, nil
}
