package ref

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/internal/render"
)

// refusedRuns counts the runs of TestStyleRefLogsRefusedValueOnce.
var refusedRuns atomic.Int64

// A refused style value is logged once per property and reference for the
// whole process, however many renders write it, so a client that sends
// such values cannot fill the log. The properties are this test's own.
func TestStyleRefLogsRefusedValueOnce(t *testing.T) {
	var log strings.Builder
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	// A second run of the test (-count=2) takes properties of its own.
	run := strconv.Itoa(int(refusedRuns.Add(1)))
	a, b := "--refused-once-a"+run, "--refused-once-b"+run
	for range 3 { // three renders
		StyleRef(context.Background(), "", Prop(a, "", "url(x)"), Prop(b, "", "url(y)"))
	}
	for _, name := range []string{a, b} {
		if n := strings.Count(log.String(), "property="+name); n != 1 {
			t.Errorf("%s logged %d times: %s", name, n, log.String())
		}
	}
}

// A Style without static declarations whose values are all empty writes no
// style attribute, which a strict style policy then has nothing to report
// (docs/reactivity.md, "Style under a strict policy"); a value, or a static
// declaration, writes one.
func TestStyleRefWritesNoAttributeWhenEmpty(t *testing.T) {
	styleOf := func(static string, props ...StyleProp) (string, bool) {
		for _, item := range StyleRef(context.Background(), static, props...).(templ.OrderedAttributes) {
			if item.Key == "style" {
				return item.Value.(string), true
			}
		}
		return "", false
	}
	if text, ok := styleOf("", Prop("width", "", ""), Prop("left", "", "")); ok {
		t.Errorf("empty values wrote style=%q", text)
	}
	if text, _ := styleOf("", Prop("width", "", ""), Prop("left", "", "4px")); text != "left:4px;" {
		t.Errorf("a value wrote style=%q", text)
	}
	if text, _ := styleOf("color: red", Prop("width", "", "")); text != "color:red;" {
		t.Errorf("a static declaration wrote style=%q", text)
	}
}

// classRefBefore is ClassRef as it was before it kept the names in one
// list and the attributes in one slice: a map of the names given, and the
// class attribute and the markers in slices of their own.
// TestClassRefSameAsBefore compares the two.
func classRefBefore(ctx context.Context, static string, toggles ...ClassToggle) templ.Attributer {
	names, ok := render.StaticClasses(static)
	if !ok {
		panic(fmt.Sprintf("rx.Class: static classes %q are not distinct class names separated by single spaces", static))
	}
	given := map[string]bool{}
	for _, n := range names {
		given[n] = true
	}
	var markers templ.OrderedAttributes
	for _, t := range toggles {
		switch {
		case !render.ValidClassName(t.name):
			panic(fmt.Sprintf("rx.Class: %q is not a class name; use printable ASCII without space, quotes, backtick, backslash and <", t.name))
		case given[t.name]:
			panic(fmt.Sprintf("rx.Class: class %q is both static and toggled, or toggled twice", t.name))
		}
		given[t.name] = true
		if t.on {
			names = append(names, t.name)
		}
		if t.ref != "" {
			markers = append(markers, marker(ctx, "c", t.name, t.ref, t.captures))
		}
	}
	var items templ.OrderedAttributes
	if len(names) > 0 {
		items = append(items, templ.KeyValue[string, any]{Key: "class", Value: strings.Join(names, " ")})
	}
	return append(items, markers...)
}

// ClassRef writes what it wrote before, and panics with the same message,
// for static classes and toggles of every combination: on and off, with
// and without a reference, invalid, repeated and static names.
func TestClassRefSameAsBefore(t *testing.T) {
	ctx := render.With(context.Background(), &render.Context{})
	outcome := func(class func(context.Context, string, ...ClassToggle) templ.Attributer, static string, toggles []ClassToggle) (out string) {
		defer func() {
			if p := recover(); p != nil {
				out = fmt.Sprint("panic: ", p)
			}
		}()
		var buf bytes.Buffer
		if err := templruntime.RenderAttributes(ctx, &buf, &buf, "p", class(ctx, static, toggles...)); err != nil {
			return err.Error()
		}
		return buf.String()
	}
	names := []string{"sel", "row", "b", "x y", "", "\xff", "a<"}
	var toggleSets [][]ClassToggle
	for _, a := range names {
		for _, b := range names[:4] {
			for mask := range 8 {
				ref := func(bit int) string {
					if mask&bit != 0 {
						return "ab.0"
					}
					return ""
				}
				toggleSets = append(toggleSets,
					[]ClassToggle{Toggle(a, ref(1), mask&2 != 0, 1)},
					[]ClassToggle{Toggle(a, ref(1), mask&2 != 0, 1), Toggle(b, ref(4), mask&4 != 0, 2)})
			}
		}
	}
	toggleSets = append(toggleSets, nil)
	for _, static := range []string{"", "row", "a b c", "row b", "a  b", "a a", " a", "x<"} {
		for _, toggles := range toggleSets {
			if got, want := outcome(ClassRef, static, toggles), outcome(classRefBefore, static, toggles); got != want {
				t.Errorf("%q %v:\n got %s\nwant %s", static, toggles, got, want)
			}
		}
	}
}

// The class attribute and the marker of a toggle are built without a map
// of the names given or a slice per kind of attribute: fewer allocations
// than classRefBefore.
func TestClassRefAllocations(t *testing.T) {
	ctx := render.With(context.Background(), &render.Context{})
	allocs := func(class func(context.Context, string, ...ClassToggle) templ.Attributer) float64 {
		return testing.AllocsPerRun(100, func() {
			class(ctx, "card row", Toggle("sel", "ab.0", true, 1), Toggle("off", "", false))
		})
	}
	if n, before := allocs(ClassRef), allocs(classRefBefore); n >= before {
		t.Errorf("%v allocations, %v before", n, before)
	}
}
