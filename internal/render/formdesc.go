package render

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"slices"
)

// Form descriptors (design-universal-forms 1.2): the static part of a
// form's marker, which a render the browser makes needs to write the form's
// attributes as the server writes them (browser/formRender.js). A render
// writes them in member d of its table,
//
//	"d":[[NAME, MULTIPART, LIMIT, FIELDS, SENSITIVE, SHARDS, RESOURCES], ...]
//
// with an eighth member, TIMELIMIT, for a form declared with ui.TimeLimit,
// 0 for none (WireLimit), a ninth, ACTION, for a form declared with
// ui.Action, whose TIMELIMIT is then null for the default, and a tenth,
// HOOKLIMIT, for a form whose direct uploads declare how long their hooks
// wait (ui.DirectUpload's HookLimit), 0 for none, whose TIMELIMIT and
// ACTION are then null for the default and for none; one per form,
// sorted by name: the forms the page's view reaches, while the browser
// renders views (FormsInBrowser), and the forms UseForm noted.
// FIELDS, SENSITIVE, SHARDS and RESOURCES are null where the form declares
// none, so the marker's shape follows from the descriptor alone. All of it
// is public: every marker of the form holds it.

// FormDescriptor is the static part of the marker of a form.
type FormDescriptor struct {
	Name      string
	Multipart bool
	// Limit is the upload limit of a multipart form, else 0.
	Limit int64
	// Direct are the paths of its stored file fields when they upload
	// straight to storage, Sensitive the paths of its sensitive fields
	// (SensitiveFields: a row's without its index),
	// Shards and Resources what it declares with ui.Refreshes; nil for none.
	Direct, Sensitive, Shards, Resources []string
	// TimeLimit is the time limit of the answer of a submission
	// (FormTimeLimit): whole milliseconds, -1 for none, 0 for the default.
	TimeLimit int64
	// Action is the action the form declares (FormFixedAction), "" for
	// none.
	Action string
	// HookLimit is the time limit of the answer of each hook of its direct
	// uploads (FormHookLimit): whole milliseconds, -1 for none, 0 for the
	// default.
	HookLimit int64
}

// DescribeForm returns the descriptor of the form name.
func DescribeForm(name string) FormDescriptor {
	d := FormDescriptor{Name: name}
	d.Limit, d.Multipart = FormUpload(name)
	d.Direct = FormDirect(name)
	_, d.Sensitive = FormSpec(name)
	d.Shards, d.Resources = FormRefreshes(name)
	d.TimeLimit = FormTimeLimit(name)
	d.Action = FormFixedAction(name)
	d.HookLimit = FormHookLimit(name)
	return d
}

// Marker returns the entry of the marker data-ts-form of the instance key
// ("" for the form itself): [NAME], growing to [NAME, LIMIT, KEY, FIELDS,
// SENSITIVE, SHARDS, RESOURCES, TIMELIMIT, ACTION, HOOKLIMIT] only as far
// as the form needs (ref.FormRef documents each shape).
func (d FormDescriptor) Marker(key string) []any {
	list := func(paths []string) []string { return append([]string{}, paths...) } // [] for none
	entry := []any{d.Name, d.Limit, key, list(d.Direct), list(d.Sensitive), list(d.Shards), d.Resources, d.wireLimit(), d.wireAction(), WireLimit(d.HookLimit)}
	n := 1 // the members up to the last one the form has
	switch {
	case d.HookLimit != 0:
		entry[6] = list(d.Resources)
		n = 10
	case d.Action != "":
		entry[6] = list(d.Resources)
		n = 9
	case d.TimeLimit != 0:
		entry[6] = list(d.Resources)
		n = 8
	case d.Resources != nil:
		n = 7
	case d.Shards != nil:
		n = 6
	case d.Sensitive != nil:
		n = 5
	case d.Direct != nil:
		n = 4
	case key != "":
		n = 3
	case d.Multipart:
		n = 2
	}
	return entry[:n:n]
}

// Wire returns the descriptor as member d holds it, the JSON of a nil list
// null (json.FormatNilSliceAsNull), the time limit only when declared or
// before an action (wireLimit), the action only when declared or before a
// hook limit (wireAction), the hook limit last only when declared.
func (d FormDescriptor) Wire() []any {
	wire := []any{d.Name, d.Multipart, d.Limit, d.Direct, d.Sensitive, d.Shards, d.Resources}
	switch {
	case d.HookLimit != 0:
		return append(wire, d.wireLimit(), d.wireAction(), WireLimit(d.HookLimit))
	case d.Action != "":
		return append(wire, d.wireLimit(), d.Action)
	case d.TimeLimit != 0:
		return append(wire, d.wireLimit())
	}
	return wire
}

// wireLimit returns the time limit as the marker and the descriptor write
// it: 0 for none (WireLimit), nil, JSON null, for the default, which only a
// form with an action writes.
func (d FormDescriptor) wireLimit() any {
	if d.TimeLimit == 0 {
		return nil
	}
	return WireLimit(d.TimeLimit)
}

// wireAction returns the action as the marker and the descriptor write
// it: nil, JSON null, for none, which only a form with a hook limit
// writes.
func (d FormDescriptor) wireAction() any {
	if d.Action == "" {
		return nil
	}
	return d.Action
}

// FormsInBrowser reports whether the browser renders page views, in
// development (the check of a page's view) or once navigations render them
// (ui.ServerNavigation(false)): only then does a page with a view carry the
// descriptors of its forms, so no page changes otherwise. Package ui sets
// it.
var FormsInBrowser = func() bool { return false }

// ViewForms returns the names of the forms the page view key reaches, nil
// for none. Package ui sets it.
var ViewForms = func(key string) []string { return nil }

// UseForm notes, for the render's table, that a render the browser makes
// of what this render wrote needs the descriptor of the form name: the
// render of a block that writes the form's attributes. A render without a
// table, or a paused one, notes nothing.
func (rc *Context) UseForm(name string) {
	if t := rc.recording(); t != nil {
		noteSorted(&t.usedForms, name)
	}
}

// formMember returns the entries of member d: the descriptors of the forms
// UseForm noted and, while FormsInBrowser or for a route the browser renders
// (BrowserView), of the forms the view of the route reaches, each once, sorted by name.
// A form of the view behind middleware that did not run for the render's
// request (FormPlaced, the check of a view navigation and of ref.FormRef)
// is left out: its descriptor is for those its middleware admitted, and a
// render that writes it fails on both sides.
func (rc *Context) formMember() []jsontext.Value {
	var entries []jsontext.Value
	for _, name := range rc.describedForms() {
		raw, err := json.Marshal(DescribeForm(name).Wire(), json.FormatNilSliceAsNull(true))
		if err != nil {
			panic(err) // names, paths, a bool and a number: cannot fail
		}
		entries = append(entries, raw)
	}
	return entries
}

// describedForms returns the names of the forms whose descriptors member d
// holds (formMember), each once, sorted.
func (rc *Context) describedForms() []string {
	names := slices.Clone(rc.table.usedForms)
	if rc.RouteView != "" && (rc.BrowserView || FormsInBrowser()) {
		for _, name := range ViewForms(rc.RouteView) {
			if rc.Request == nil || FormPlaced(rc.Request.Context(), name) == nil {
				names = append(names, name)
			}
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

// formDescriptorsOK reports whether list, the entries of member d, are
// descriptors as formMember writes them: [NAME, MULTIPART, LIMIT, FIELDS,
// SENSITIVE, SHARDS, RESOURCES] with a name, a bool, a whole number from 0
// and four arrays of strings or nulls, then a time limit for a form that
// declares one, whole milliseconds from 0 (none) to 2^31-1 (limitOK), or
// that or null, the default, then an action (ValidFixedAction) for a form
// that declares one, then a hook limit (limitOK) for a form that declares
// one, its action then null for none; each name once (parseDescriptors in
// browser/signalTable.js).
func formDescriptorsOK(list []jsontext.Value) bool {
	seen := map[string]bool{}
	notString := func(v jsontext.Value) bool { return v.Kind() != '"' }
	for _, e := range list {
		var name string
		var limit uint64
		var parts []jsontext.Value
		if e.Kind() != '[' || json.Unmarshal(e, &parts) != nil || (len(parts) != 7 && !timeLimitOK(parts) && !actionOK(parts) && !hookLimitOK(parts)) || parts[0].Kind() != '"' || parts[2].Kind() != '0' ||
			json.Unmarshal(parts[0], &name) != nil || name == "" || seen[name] ||
			(parts[1].Kind() != 't' && parts[1].Kind() != 'f') || json.Unmarshal(parts[2], &limit) != nil {
			return false
		}
		for _, part := range parts[3:7] {
			var names []jsontext.Value
			if part.Kind() != 'n' && (part.Kind() != '[' || json.Unmarshal(part, &names) != nil || slices.ContainsFunc(names, notString)) {
				return false
			}
		}
		seen[name] = true
	}
	return true
}

// timeLimitOK reports whether parts, a descriptor's members, are eight with
// a time limit last (limitOK).
func timeLimitOK(parts []jsontext.Value) bool {
	return len(parts) == 8 && limitOK(parts[7])
}

// maxLimit is the longest time limit the browser's timer holds, in
// milliseconds (isDescriptorLimit in browser/signalTable.js).
const maxLimit = 1<<31 - 1

// limitOK reports whether v is a time limit as a descriptor holds it:
// whole milliseconds from 0 (none, WireLimit) to maxLimit.
func limitOK(v jsontext.Value) bool {
	var ms int64
	return v.Kind() == '0' && json.Unmarshal(v, &ms) == nil && ms >= 0 && ms <= maxLimit
}

// actionOK reports whether parts, a descriptor's members, are nine with a
// time limit (limitOK) or null, the default, then an action
// (ValidFixedAction).
func actionOK(parts []jsontext.Value) bool {
	return len(parts) == 9 && (parts[7].Kind() == 'n' || limitOK(parts[7])) && fixedActionOK(parts[8])
}

// hookLimitOK reports whether parts, a descriptor's members, are ten with
// a time limit (limitOK) or null, an action (ValidFixedAction) or null,
// then a hook limit (limitOK).
func hookLimitOK(parts []jsontext.Value) bool {
	return len(parts) == 10 && (parts[7].Kind() == 'n' || limitOK(parts[7])) &&
		(parts[8].Kind() == 'n' || fixedActionOK(parts[8])) && limitOK(parts[9])
}

// fixedActionOK reports whether v is an action as a descriptor holds it
// (ValidFixedAction).
func fixedActionOK(v jsontext.Value) bool {
	var action string
	return v.Kind() == '"' && json.Unmarshal(v, &action) == nil && ValidFixedAction(action)
}
