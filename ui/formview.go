package ui

import (
	"fmt"
	"net/http"
	"slices"
	"strconv"

	"github.com/yspoof/templstack/internal/render"
)

// The forms of page views (design-universal-forms 1.2): a view that writes
// a form's attributes reaches the form's variable as a handle, a capture
// after its parameters, as it reaches a resource. The page's table carries
// the descriptor of each such form (render.ViewForms), while the browser
// renders views, and a view navigation answers only where the page's
// chain placed every one of them (viewFormsPlaced).

func init() {
	render.FormsInBrowser = func() bool { return render.Dev || dataServed.Load() }
	render.ViewForms = viewForms
}

// viewHandles returns the set of the view key's handles, which handles
// gives, named names (nil for unnamed): their payload, as the view's module
// names them (render.Payload), each form as its capture, [NAME, {}] or
// [NAME, KEY, {}], which the browser decodes as a form's; and the forms
// among them. A handle never created (a procedure, stream, shard, resource
// or form of no name) or one the wire format cannot write is an error that names
// the view and the handle.
func viewHandles(key string, names []string, handles func() []any) (viewHandleSet, error) {
	var out []any
	if handles != nil {
		out = handles()
	}
	var forms []string
	for i, h := range out {
		if form, k, ok := render.FormOf(h); ok {
			out[i] = render.FormCapture{Name: form, Key: k}
			forms = append(forms, form)
		}
		if !handleCreated(h) {
			return viewHandleSet{}, fmt.Errorf("ui: the view of page %s: its handle %s was never created: assign it in its declaration, or in an init function of its package", key, handleLabel(names, i))
		}
		if _, err := render.Payload(out[i : i+1]); err != nil {
			return viewHandleSet{}, fmt.Errorf("ui: the view of page %s: its handle %s: %v", key, handleLabel(names, i), err)
		}
	}
	payload, err := render.Payload(out)
	if err != nil {
		return viewHandleSet{}, fmt.Errorf("ui: the view of page %s: %v", key, err)
	}
	slices.Sort(forms)
	return viewHandleSet{payload, slices.Compact(forms)}, nil
}

// handleCreated reports whether h, a view's handle, has a name when it is a
// procedure, a stream, a shard, a resource or a form: one of no name was
// never created (its variable was never assigned). A server event is no
// handle: the generator writes its name in the view.
func handleCreated(h any) bool {
	var name string
	switch h := h.(type) {
	case procCapture: // a procedure or a stream
		name = h.procName()
	case Shard:
		name = h.shardName()
	case resourceCapture:
		name, _ = h.resourceOf()
	case formCapture:
		name = h.formName()
	default:
		return true
	}
	return name != ""
}

// handleLabel names the handle i of a view: its variable as names gives
// it, or its position, from 1.
func handleLabel(names []string, i int) string {
	if i < len(names) {
		return names[i]
	}
	return strconv.Itoa(i + 1)
}

// viewForms returns the names of the forms the view key reaches, sorted,
// nil for none (render.ViewForms).
func viewForms(key string) []string {
	v := viewOf(key)
	if v == nil {
		return nil
	}
	set, _ := v.handles() // an error panicked at start-up (checkViews)
	return set.forms
}

// viewFormsPlaced reports whether the request the page's chain handed on,
// r, may show every form the view of its route reaches: each form's
// package's middleware ran for it (formPlaced), as a render of the
// page by the server checks for each form it writes. A view navigation
// that fails it is answered as a server navigation, whose render fails on
// the form it may not write.
func viewFormsPlaced(r *http.Request) bool {
	for _, name := range viewForms(routeView(r)) {
		if formPlaced(r.Context(), name) != nil {
			return false
		}
	}
	return true
}
