package render

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// The options of handlers and two-way bindings, as their markers carry
// them: the handler marker's event field EVENT/OPTIONS and the model
// marker's PAYLOAD OPTIONS. The runtime has the same rules
// (browser/options.js); browser/testdata/markers.json pins both.

// handlerOptions are the handler options in the order a marker writes them.
// active and server have no option of package on: the generator writes
// active for a handler that calls e.PreventDefault(), whose listener must
// not be passive, and server for a window handler of a server event
// (ui.NewEvent), which the page lists on its live connection. notEditable
// and server come last, after the options older markers carry.
var handlerOptions = []string{"prevent", "stop", "once", "self", "capture", "passive", "active", "outside", "debounce", "throttle", "keys", "notEditable", "server"}

// MaxDelay is the longest delay of Debounce and Throttle.
const MaxDelay = time.Hour

// Modifiers are the modifier keys of on.Keys, in the order a marker writes
// them.
var Modifiers = []string{"ctrl", "alt", "shift", "meta"}

// namedKeys are the keys of on.Keys that are not modifiers, besides the
// letters a to z and the digits 0 to 9.
var namedKeys = []string{
	"enter", "escape", "tab", "space", "backspace", "delete", "insert", "home", "end", "pageup", "pagedown",
	"arrowup", "arrowdown", "arrowleft", "arrowright",
	"f1", "f2", "f3", "f4", "f5", "f6", "f7", "f8", "f9", "f10", "f11", "f12",
}

// KeyRule says which key names on.Keys takes, for messages.
const KeyRule = "a key is one of ctrl, alt, shift, meta, enter, escape, tab, space, backspace, delete, insert, home, end, pageup, pagedown, " +
	"arrowup, arrowdown, arrowleft, arrowright, f1 to f12, a to z and 0 to 9, in lower case"

// isKey reports whether name is a key of on.Keys that is not a modifier.
func isKey(name string) bool {
	if len(name) == 1 {
		return 'a' <= name[0] && name[0] <= 'z' || '0' <= name[0] && name[0] <= '9'
	}
	return slices.Contains(namedKeys, name)
}

// CanonicalKeys returns the keys of on.Keys as a marker writes them: the
// modifiers in the order of Modifiers, then the one other key, joined by +.
func CanonicalKeys(keys []string) (string, error) {
	var mods []string
	key := ""
	for _, k := range keys {
		switch {
		case slices.Contains(Modifiers, k):
			if slices.Contains(mods, k) {
				return "", fmt.Errorf("key %q is given twice", k)
			}
			mods = append(mods, k)
		case isKey(k):
			if key != "" {
				return "", fmt.Errorf("keys %q and %q are two keys that are not modifiers; on.Keys takes one, with any modifiers", key, k)
			}
			key = k
		default:
			return "", fmt.Errorf("%q is not a key name: %s", k, KeyRule)
		}
	}
	if key == "" {
		return "", errors.New("on.Keys takes one key that is not a modifier, such as \"enter\", with any modifiers")
	}
	slices.SortFunc(mods, func(a, b string) int { return slices.Index(Modifiers, a) - slices.Index(Modifiers, b) })
	return strings.Join(append(mods, key), "+"), nil
}

// DelayText returns the delay d as a marker writes it, in milliseconds.
func DelayText(d time.Duration) (string, error) {
	if d%time.Millisecond != 0 || d < time.Millisecond || d > MaxDelay {
		return "", fmt.Errorf("a duration is a whole number of milliseconds from 1ms to 1h, not %v", d)
	}
	return strconv.FormatInt(d.Milliseconds(), 10), nil
}

var delayForm = regexp.MustCompile(`^[1-9][0-9]{0,6}$`)

// validDelay reports whether text is a delay as DelayText writes it.
func validDelay(text string) bool {
	n, err := strconv.Atoi(text)
	return delayForm.MatchString(text) && err == nil && time.Duration(n)*time.Millisecond <= MaxDelay
}

// validKeys reports whether text is keys as CanonicalKeys writes them.
func validKeys(text string) bool {
	keys := strings.Split(text, "+")
	canonical, err := CanonicalKeys(keys)
	return err == nil && canonical == text
}

// ValidHandlerOptions reports why text is not the options of a handler
// marker of kind (e, w or d) in the form a marker writes, or nil: the
// options of handlerOptions, in that order, each once, separated by
// commas, debounce:MS, throttle:MS and keys:KEYS with their argument, the
// others without; no combination combinationProblem refuses.
func ValidHandlerOptions(kind, text string) error {
	if kind != "e" && kind != "w" && kind != "d" {
		return fmt.Errorf("kind %q takes no options", kind)
	}
	has := map[string]bool{}
	last := -1
	for item := range strings.SplitSeq(text, ",") {
		name, arg, hasArg := strings.Cut(item, ":")
		at := slices.Index(handlerOptions, name)
		if at < 0 {
			return fmt.Errorf("unknown option %q", name)
		}
		if at <= last {
			return fmt.Errorf("option %q is out of order or twice", name)
		}
		last = at
		has[name] = true
		switch name {
		case "debounce", "throttle":
			if !hasArg || !validDelay(arg) {
				return fmt.Errorf("option %q needs a delay in milliseconds", name)
			}
		case "keys":
			if !hasArg || !validKeys(arg) {
				return fmt.Errorf("option keys needs keys in their canonical form")
			}
		default:
			if hasArg {
				return fmt.Errorf("option %q takes no argument", name)
			}
		}
	}
	return combinationProblem(kind, has)
}

// combinationProblem says why the options has may not stand together on a
// handler of kind, or returns nil.
func combinationProblem(kind string, has map[string]bool) error {
	switch {
	case has["passive"] && has["prevent"]:
		return errors.New("passive and prevent: a passive listener cannot prevent the default action")
	case has["debounce"] && has["throttle"]:
		return errors.New("debounce and throttle: a handler is delayed one way")
	case has["active"] && (has["prevent"] || has["passive"] || has["outside"] || has["debounce"] || has["throttle"]):
		return errors.New("active with prevent, passive, outside, debounce or throttle: the handler could not prevent its own event")
	case has["outside"] && (has["prevent"] || has["stop"]):
		return errors.New("outside with prevent or stop would act on an event meant for another element")
	case has["outside"] && (has["self"] || has["capture"]):
		return errors.New("outside with self or capture: outside listens on the document in the capture phase")
	case kind != "e" && (has["self"] || has["outside"]):
		return errors.New("self and outside compare with the element, which a window or document handler does not listen on")
	case has["server"] && (kind != "w" || has["active"] || has["keys"]):
		return errors.New("server is an option of a window handler only, without active or keys: a server event arrives on the window and has no default action")
	}
	return nil
}

// ValidModelOptions reports why text is not the options of a model marker,
// or nil: lazy, or debounce:MS.
func ValidModelOptions(text string) error {
	if text == "lazy" {
		return nil
	}
	if ms, ok := strings.CutPrefix(text, "debounce:"); ok && validDelay(ms) {
		return nil
	}
	return fmt.Errorf("binding options %q are not lazy or debounce:MS", text)
}

// HandlerOptionsText returns options, each as an option of package on
// writes itself, in the form a handler marker of kind carries: sorted in
// the order of handlerOptions and joined by commas. It returns an error for
// an option that is not one item, and for options that ValidHandlerOptions
// refuses.
func HandlerOptionsText(kind string, options []string) (string, error) {
	if err := oneItemEach(options); err != nil {
		return "", err
	}
	text := strings.Join(inOrder(options, handlerOptions), ",")
	if err := ValidHandlerOptions(kind, text); err != nil {
		return "", err
	}
	return text, nil
}

// oneItemEach returns an error for an option that holds a comma: joined, it
// would stand as two options of the marker, the second one never given.
func oneItemEach(options []string) error {
	for _, o := range options {
		if strings.Contains(o, ",") {
			return fmt.Errorf("option %q is not one option", o)
		}
	}
	return nil
}

// inOrder returns options, each NAME or NAME:ARGUMENT, sorted by the place
// of their names in order; those of one name keep their order.
func inOrder(options, order []string) []string {
	sorted := slices.Clone(options)
	name := func(o string) string { n, _, _ := strings.Cut(o, ":"); return n }
	slices.SortStableFunc(sorted, func(a, b string) int {
		return slices.Index(order, name(a)) - slices.Index(order, name(b))
	})
	return sorted
}

// MinInterval is the shortest period of on.Interval.
const MinInterval = 100 * time.Millisecond

// IntervalText returns the period d of on.Interval as a marker writes it, in
// milliseconds.
func IntervalText(d time.Duration) (string, error) {
	if d%time.Millisecond != 0 || d < MinInterval || d > MaxDelay {
		return "", fmt.Errorf("an interval is a whole number of milliseconds from 100ms to 1h, not %v", d)
	}
	return strconv.FormatInt(d.Milliseconds(), 10), nil
}

// triggerOptions are the options each trigger takes, in the order a marker
// writes them; interval needs every, mount, flash and failure take none.
var triggerOptions = map[string][]string{"visible": {"once"}, "size": {"debounce", "throttle"}, "interval": {"every"}, "leave": {"beforeFetch"}, "mount": {}, "flash": {}, "failure": {}}

// TriggerOptions returns the options the trigger name takes, or nil for an
// unknown name.
func TriggerOptions(name string) []string { return triggerOptions[name] }

// TriggerField returns the field NAME[/OPTIONS] of a marker of the trigger
// name with options, each as an option of package on writes itself or
// every:MS, sorted in the order of TriggerOptions. It returns an error for a
// name that is no trigger's, an option that is not one item, and a field
// that ValidTrigger refuses.
func TriggerField(name string, options []string) (string, error) {
	if _, ok := triggerOptions[name]; !ok {
		return "", fmt.Errorf("unknown trigger %q", name)
	}
	if err := oneItemEach(options); err != nil {
		return "", err
	}
	field := name
	if len(options) > 0 {
		field += "/" + strings.Join(inOrder(options, triggerOptions[name]), ",")
	}
	if err := ValidTrigger(field); err != nil {
		return "", err
	}
	return field, nil
}

// ValidTrigger reports why field is not the NAME[/OPTIONS] of a trigger
// marker (kind t) in the form a marker writes, or nil: visible with once,
// size with debounce:MS or throttle:MS, interval with every:MS, leave with
// beforeFetch, mount, flash and failure alone.
func ValidTrigger(field string) error {
	name, text, hasOptions := strings.Cut(field, "/")
	allowed, ok := triggerOptions[name]
	if !ok {
		return fmt.Errorf("unknown trigger %q", name)
	}
	has := map[string]bool{}
	if hasOptions {
		last := -1
		for item := range strings.SplitSeq(text, ",") {
			option, arg, hasArg := strings.Cut(item, ":")
			at := slices.Index(allowed, option)
			if at < 0 || at <= last {
				return fmt.Errorf("trigger %s does not take option %q here", name, option)
			}
			last = at
			has[option] = true
			switch {
			case option == "every":
				if n, _ := strconv.Atoi(arg); !validDelay(arg) || time.Duration(n)*time.Millisecond < MinInterval {
					return errors.New("every needs a period in milliseconds from 100 to 3600000")
				}
			case option == "debounce" || option == "throttle":
				if !hasArg || !validDelay(arg) {
					return fmt.Errorf("option %q needs a delay in milliseconds", option)
				}
			case hasArg:
				return fmt.Errorf("option %q takes no argument", option)
			}
		}
	}
	switch {
	case name == "interval" && !has["every"]:
		return errors.New("interval needs every:MS")
	case has["debounce"] && has["throttle"]:
		return errors.New("debounce and throttle: a handler is delayed one way")
	}
	return nil
}
