package templgen

import (
	"slices"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/render"
)

// events are the standard events of elements, each with the name of its
// function in package on (on/events_gen.go is generated from this
// table: go generate ./on). The Go names split the words by eye, as people
// read them (DblClick, FocusIn, LoadedMetadata), not by a rule. Source: the HTML Living Standard's
// event handler IDL attributes of GlobalEventHandlers and
// DocumentAndElementEventHandlers (section 8.1.8.2, "Event handlers on
// elements, Document objects, and Window objects"), with the names it lists
// from other specifications (Pointer Events, CSS Animations, CSS
// Transitions, Touch Events, Selection API, Fullscreen API, CSS Scroll Snap,
// CSS Containment), each without its "on" prefix, plus events of the UI
// Events specification that have no handler attribute: focusin, focusout
// and the composition events. The webkit-prefixed legacy names are left
// out: browsers dispatch them in camel case (webkitAnimationEnd), which is
// a custom name here.
var events = []event{
	// GlobalEventHandlers (HTML)
	{"abort", "Abort"},
	{"auxclick", "AuxClick"},
	{"beforeinput", "BeforeInput"},
	{"beforematch", "BeforeMatch"},
	{"beforetoggle", "BeforeToggle"},
	{"blur", "Blur"},
	{"cancel", "Cancel"},
	{"canplay", "CanPlay"},
	{"canplaythrough", "CanPlayThrough"},
	{"change", "Change"},
	{"click", "Click"},
	{"close", "Close"},
	{"command", "Command"},
	{"contextlost", "ContextLost"},
	{"contextmenu", "ContextMenu"},
	{"contextrestored", "ContextRestored"},
	{"cuechange", "CueChange"},
	{"dblclick", "DblClick"},
	{"drag", "Drag"},
	{"dragend", "DragEnd"},
	{"dragenter", "DragEnter"},
	{"dragleave", "DragLeave"},
	{"dragover", "DragOver"},
	{"dragstart", "DragStart"},
	{"drop", "Drop"},
	{"durationchange", "DurationChange"},
	{"emptied", "Emptied"},
	{"ended", "Ended"},
	{"error", "Error"},
	{"focus", "Focus"},
	{"formdata", "FormData"},
	{"input", "Input"},
	{"invalid", "Invalid"},
	{"keydown", "KeyDown"},
	{"keypress", "KeyPress"},
	{"keyup", "KeyUp"},
	{"load", "Load"},
	{"loadeddata", "LoadedData"},
	{"loadedmetadata", "LoadedMetadata"},
	{"loadstart", "LoadStart"},
	{"mousedown", "MouseDown"},
	{"mouseenter", "MouseEnter"},
	{"mouseleave", "MouseLeave"},
	{"mousemove", "MouseMove"},
	{"mouseout", "MouseOut"},
	{"mouseover", "MouseOver"},
	{"mouseup", "MouseUp"},
	{"pause", "Pause"},
	{"play", "Play"},
	{"playing", "Playing"},
	{"progress", "Progress"},
	{"ratechange", "RateChange"},
	{"reset", "Reset"},
	{"resize", "Resize"},
	{"scroll", "Scroll"},
	{"scrollend", "ScrollEnd"},
	{"securitypolicyviolation", "SecurityPolicyViolation"},
	{"seeked", "Seeked"},
	{"seeking", "Seeking"},
	{"select", "Select"},
	{"slotchange", "SlotChange"},
	{"stalled", "Stalled"},
	{"submit", "Submit"},
	{"suspend", "Suspend"},
	{"timeupdate", "TimeUpdate"},
	{"toggle", "Toggle"},
	{"volumechange", "VolumeChange"},
	{"waiting", "Waiting"},
	{"wheel", "Wheel"},
	// DocumentAndElementEventHandlers (HTML)
	{"copy", "Copy"},
	{"cut", "Cut"},
	{"paste", "Paste"},
	// GlobalEventHandlers from other specifications
	{"gotpointercapture", "GotPointerCapture"},
	{"lostpointercapture", "LostPointerCapture"},
	{"pointercancel", "PointerCancel"},
	{"pointerdown", "PointerDown"},
	{"pointerenter", "PointerEnter"},
	{"pointerleave", "PointerLeave"},
	{"pointermove", "PointerMove"},
	{"pointerout", "PointerOut"},
	{"pointerover", "PointerOver"},
	{"pointerrawupdate", "PointerRawUpdate"},
	{"pointerup", "PointerUp"},
	{"animationcancel", "AnimationCancel"},
	{"animationend", "AnimationEnd"},
	{"animationiteration", "AnimationIteration"},
	{"animationstart", "AnimationStart"},
	{"transitioncancel", "TransitionCancel"},
	{"transitionend", "TransitionEnd"},
	{"transitionrun", "TransitionRun"},
	{"transitionstart", "TransitionStart"},
	{"touchcancel", "TouchCancel"},
	{"touchend", "TouchEnd"},
	{"touchmove", "TouchMove"},
	{"touchstart", "TouchStart"},
	{"selectionchange", "SelectionChange"},
	{"selectstart", "SelectStart"},
	{"fullscreenchange", "FullscreenChange"},
	{"fullscreenerror", "FullscreenError"},
	{"scrollsnapchange", "ScrollSnapChange"},
	{"scrollsnapchanging", "ScrollSnapChanging"},
	{"contentvisibilityautostatechange", "ContentVisibilityAutoStateChange"},
	// Media elements: Picture-in-Picture (video) and Encrypted Media
	// Extensions, without a handler attribute in GlobalEventHandlers
	{"enterpictureinpicture", "EnterPictureInPicture"},
	{"leavepictureinpicture", "LeavePictureInPicture"},
	{"encrypted", "Encrypted"},
	{"waitingforkey", "WaitingForKey"},
	// UI Events, without a handler attribute
	{"focusin", "FocusIn"},
	{"focusout", "FocusOut"},
	{"compositionstart", "CompositionStart"},
	{"compositionupdate", "CompositionUpdate"},
	{"compositionend", "CompositionEnd"},
}

// event is one standard event: its name and its function in package on.
type event struct{ name, goName string }

// target is a set of the targets a handler can listen on besides its
// element: the window, the document. The zero target is the element.
type target int

const (
	onWindow target = 1 << iota
	onDocument
)

// wrapper returns the function of package on that binds a handler to t,
// which is the window or the document.
func (t target) wrapper() string {
	if t == onWindow {
		return "on.Window"
	}
	return "on.Document"
}

// noun names t, the window or the document.
func (t target) noun() string {
	if t == onWindow {
		return "the window"
	}
	return "the document"
}

// pageEvents fire on the window or the document, never on an element, each
// with its function in package on and the one target it fires at; the
// function works only inside the wrapper of that target, on.Window or
// on.Document. Source: the HTML Living Standard's index of events and
// WindowEventHandlers, and prerenderingchange from Prerendering Revamped.
// blur, focus, load, error and resize fire on the window too, and on
// elements: they are in events. The events without a handler form are in
// formless.
var pageEvents = []pageEvent{
	// WindowEventHandlers (HTML)
	{"afterprint", "AfterPrint", onWindow},
	{"beforeprint", "BeforePrint", onWindow},
	{"hashchange", "HashChange", onWindow},
	{"languagechange", "LanguageChange", onWindow},
	{"message", "Message", onWindow},
	{"messageerror", "MessageError", onWindow},
	{"offline", "Offline", onWindow},
	{"online", "Online", onWindow},
	{"pagehide", "PageHide", onWindow},
	{"pagereveal", "PageReveal", onWindow},
	{"pageshow", "PageShow", onWindow},
	{"pageswap", "PageSwap", onWindow},
	{"popstate", "PopState", onWindow},
	{"rejectionhandled", "RejectionHandled", onWindow},
	{"storage", "Storage", onWindow},
	{"unhandledrejection", "UnhandledRejection", onWindow},
	{"unload", "Unload", onWindow},
	// Fired at the Document (HTML, Prerendering Revamped)
	{"visibilitychange", "VisibilityChange", onDocument},
	{"prerenderingchange", "PrerenderingChange", onDocument},
}

// pageEvent is one event of the window or the document: its name, its
// function in package on and the target it fires at.
type pageEvent struct {
	name, goName string
	target       target
}

// formless are the events of the window and the document without a handler
// form, by their names in lower case, with the reason: they are refused
// whatever their case.
var formless = map[string]string{
	"beforeunload": "its handler must act synchronously on the event object (preventDefault, returnValue), which a handler cannot reach; " +
		"to keep unsaved input, spread { ConfirmLeave(dirty.Get(), \"Discard your changes?\")... } on the form instead",
	"domcontentloaded": "it fires once while the document loads, before handlers are bound, and never on a page reached by navigation in place, " +
		"so a handler would not run; render the page's starting state on the server",
	"readystatechange": "it fires only while the document loads, before or while handlers are bound, and never on a page reached by navigation in place, " +
		"so a handler would run sometimes or never; render the page's starting state on the server",
}

// elementTargets are the element events known not to reach both the window
// and the document, with the targets they do reach: resize, blur, focus,
// load and error fire on the window itself, selectionchange on the
// document, and the others do not bubble, so they reach neither. Every
// other element event bubbles to the document and the window; enter and
// leave picture-in-picture, fullscreenchange and formdata are fired with
// bubbles true, and scroll, scrollend and the scroll snap events reach the
// window when the document scrolls.
var elementTargets = map[string]target{
	"resize": onWindow, "blur": onWindow, "focus": onWindow, "load": onWindow, "error": onWindow,
	"selectionchange": onDocument,
	// Media elements (HTML), simple events that do not bubble
	"abort": 0, "canplay": 0, "canplaythrough": 0, "durationchange": 0, "emptied": 0, "ended": 0,
	"loadeddata": 0, "loadedmetadata": 0, "loadstart": 0, "pause": 0, "play": 0, "playing": 0,
	"progress": 0, "ratechange": 0, "seeked": 0, "seeking": 0, "stalled": 0, "suspend": 0,
	"timeupdate": 0, "volumechange": 0, "waiting": 0, "cuechange": 0,
	// Forms, popovers, details and dialogs (HTML); command fires at the
	// element a button commands, without bubbling
	// (cancel is not here: it bubbles when a file input's picker is
	// cancelled, though not from a dialog)
	"invalid": 0, "toggle": 0, "beforetoggle": 0, "close": 0, "command": 0,
	// Canvas contexts (HTML)
	"contextlost": 0, "contextrestored": 0,
	// Encrypted Media Extensions, at the media element
	"encrypted": 0, "waitingforkey": 0,
	// CSS Containment: fired at the element with an Event whose bubbles is
	// false (Chromium bubbles it, against the specification)
	"contentvisibilityautostatechange": 0,
	// UI Events and Pointer Events: entering and leaving do not bubble
	"mouseenter": 0, "mouseleave": 0, "pointerenter": 0, "pointerleave": 0,
}

// targetProblem says why the function of package on for the standard event
// name, whose own target is home (zero for an element event), may not be
// used with t (zero outside a wrapper), or returns "". With capture (the
// handler has on.Capture or on.Outside) every element event reaches the
// window and the document, which it passes in the capture phase on its way
// to its target, whether it bubbles or not.
func targetProblem(name string, home, t target, capture bool) string {
	goName := goNameOf(name)
	if t == 0 {
		if home == 0 {
			return ""
		}
		return "on." + goName + " binds " + name + ", which fires on " + home.noun() + ", not on an element: write { " +
			home.wrapper() + "(on." + goName + "(func() { ... }))... }"
	}
	if home == 0 && capture {
		return ""
	}
	if reach, known := elementTargets[name]; home == 0 && known {
		if reach == 0 {
			return "on." + goName + " binds " + name + ", which fires only on elements and does not bubble, so it never reaches " + t.noun() +
				": spread { on." + goName + "(func() { ... })... } on the element"
		}
		home = reach
	}
	if home != 0 && home&t == 0 {
		return name + " fires on " + home.noun() + ", not on " + t.noun() + ": write " + home.wrapper() + "(on." + goName + "(func() { ... }))"
	}
	return ""
}

// customEventProblem says why on.Event may not bind name, or returns "",
// with a warning for a name it binds but does not know. wrapped is the
// target of the wrapper the call stands in, or zero. The name travels in
// the marker's attribute value and reaches addEventListener as written, so
// case matters. A standard event, in any case, has its own function of
// package on, and outside a wrapper an event of the window or the document
// needs the wrapper; an event without a handler form is refused in any
// case; a lower-case name close to a standard one is taken for a typo. Any
// other valid name is bound as written: a custom name holds an upper-case
// letter or - : or . , and an unknown lower-case name may be a standard
// event the table does not have yet.
func customEventProblem(name string, wrapped target, capture bool) (problem, warning string) {
	lower := strings.ToLower(name)
	standard := goNameOf(lower)
	home := pageEventTarget(lower)
	switch {
	case formless[lower] != "":
		return "event " + strconv.Quote(name) + " has no handler form: " + formless[lower], ""
	case home != 0 && wrapped == 0:
		return "event " + strconv.Quote(name) + " fires on " + home.noun() + ", not on an element: write { " +
			home.wrapper() + "(on." + standard + "(func() { ... }))... }", ""
	case standard != "" && wrapped != 0 && targetProblem(lower, home, wrapped, capture) != "":
		// The function would be refused in this wrapper too: say what to
		// write at once.
		return "event " + strconv.Quote(name) + " is a standard event: " + targetProblem(lower, home, wrapped, capture), ""
	case standard != "":
		return "event " + strconv.Quote(name) + " is a standard event: use on." + standard, ""
	case !render.ValidEventName(name):
		return "event " + strconv.Quote(name) + " is not a valid name: " + render.EventNameRule, ""
	case strings.HasPrefix(lower, "templstack:"):
		return "", frameworkEventWarning(name, wrapped)
	case name == lower && !strings.ContainsAny(name, "-:."):
		if near := nearestEvent(name); near != "" {
			return "unknown event " + strconv.Quote(name) + "; did you mean on." + near + "?", ""
		}
		return "", "event " + strconv.Quote(name) + " is not a known event; if it is a standard event of elements, report it; binding it as written"
	}
	return "", ""
}

// frameworkEvents are the events the runtime dispatches on the document,
// each with the trigger that takes its place in a template, if any.
var frameworkEvents = []struct{ name, trigger string }{
	{"templstack:navigate", ""},
	{"templstack:leave", ""},
	{"templstack:shard", ""},
	{"templstack:beforeshard", ""},
	{"templstack:error", "on.Failure(func(f on.RequestFailure) { ... })"},
	{"templstack:flash", "on.Flash(func(f on.FlashMessage) { ... })"},
}

// frameworkEventWarning returns the warning for name, which starts with
// templstack: in some case, bound through on.Event in wrapped (zero on an
// element), or "": the runtime dispatches its events on the document only,
// the detail of an event never reaches a handler, and a name it does not
// dispatch never fires.
func frameworkEventWarning(name string, wrapped target) string {
	i := slices.IndexFunc(frameworkEvents, func(e struct{ name, trigger string }) bool { return e.name == name })
	if i < 0 {
		names := make([]string, len(frameworkEvents))
		for i, e := range frameworkEvents {
			names[i] = e.name
		}
		return "the runtime dispatches no event " + strconv.Quote(name) + "; its events are " + strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
	}
	var parts []string
	switch wrapped {
	case 0:
		parts = append(parts, "is dispatched on the document only and never reaches an element: write { on.Document(on.Event(...))... }")
	case onWindow:
		parts = append(parts, "is dispatched on the document only and never reaches the window: write { on.Document(on.Event(...))... }")
	}
	if trigger := frameworkEvents[i].trigger; trigger != "" {
		parts = append(parts, "carries its detail as an object, which never reaches a handler: spread { "+trigger+"... } on an element instead")
	}
	if len(parts) == 0 {
		return ""
	}
	return "event " + strconv.Quote(name) + " " + strings.Join(parts, "; it ")
}

// allEvents returns the element events and those of the window and the
// document, as events.
func allEvents() []event {
	all := slices.Clone(events)
	for _, e := range pageEvents {
		all = append(all, event{e.name, e.goName})
	}
	return all
}

// goNameOf returns the function of package on for the standard event
// name, or "".
func goNameOf(name string) string {
	for _, e := range allEvents() {
		if e.name == name {
			return e.goName
		}
	}
	return ""
}

// pageEventTarget returns the target the window or document event name
// fires at, or zero for any other name.
func pageEventTarget(name string) target {
	for _, e := range pageEvents {
		if e.name == name {
			return e.target
		}
	}
	return 0
}

// nearestEvent returns the function of package on for the standard event
// whose name is closest to name, when one is within edit distance 2.
func nearestEvent(name string) string {
	best, bestDistance := "", 3
	for _, e := range allEvents() {
		if d := editDistance(name, e.name); d < bestDistance {
			best, bestDistance = e.goName, d
		}
	}
	return best
}

// editDistance is the Levenshtein distance of a and b, counted in bytes:
// the names compared are ASCII.
func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}

// oldNames are the handler functions of earlier versions of rx, with what
// replaces them.
var oldNames = map[string]string{
	"OnClick": "on.Click", "OnInput": "on.Input", "OnChange": "on.Change", "OnEvent": "on.Event",
	"rx.OnClick": "on.Click", "rx.OnInput": "on.Input", "rx.OnChange": "on.Change", "rx.OnEvent": "on.Event",
}

// oldHandlers adds a line that says what to write to the compiler's error
// for a signal Bind cannot take, and for On, the
// handler wrapper of earlier versions: onclick={ On(func() { ... }) } and
// { On("click", func() { ... })... } are now { on.Click(func() { ... })... }.
func oldHandlers(err error) error {
	list, ok := err.(ErrorList)
	if !ok {
		return err
	}
	for i, e := range list {
		if strings.Contains(e.Msg, " does not satisfy ~string | ~bool | ~int | ~float64") {
			list[i].Msg += "\n\tBind binds a form field, which holds a string, bool, int or float64: pass a signal of one of those types"
		}
		name, undefined := strings.CutPrefix(e.Msg, "undefined: ")
		if want, ok := oldNames[name]; ok && undefined {
			list[i].Msg += "\n\tthe function to write is now " + want + ", spread on the element, of package github.com/yspoof/templstack/on"
		}
		if undefined && (name == "On" || strings.HasSuffix(name, ".On")) {
			list[i].Msg += "\n\ta handler is now a function of package github.com/yspoof/templstack/on, spread on the element: { on.Click(func() { ... })... }, " +
				"or { on.Event(\"my-event\", func() { ... })... } for a custom event"
		}
	}
	return list
}
