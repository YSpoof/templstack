package coherence

import (
	"reflect"
	"testing"

	"github.com/yspoof/templstack/internal/coherence/cases"
	"github.com/yspoof/templstack/rx"
)

// TestScenarioValues checks the Go side of the scenarios that name a
// result; TestCoherence shows that JavaScript gives the same.
func TestScenarioValues(t *testing.T) {
	all := cases.All()
	if got := all["pkgSharedExample"].(func() int)(); got != 2999 {
		t.Errorf("lineTotal(1999, 1500) = %d, want 2999", got)
	}
	want := []rx.ParsedInt{{Value: 123456, OK: true}, {Value: -50, OK: true}, {}, {}, {Value: 156, OK: true}, {Value: -156, OK: true}, {Value: 155, OK: true}}
	if got := all["parseCentsExamples"].(func() []rx.ParsedInt)(); !reflect.DeepEqual(got, want) {
		t.Errorf("parseCents of 1.234,56, -0,50, 1.5, 1,-5, 1,555, -1,555, 1,554 = %v, want %v", got, want)
	}
	if got := all["pkgPanicInside"].(func(int, int) int); panicOf(func() int { return got(1, 0) }) != "runtime error: integer divide by zero" {
		t.Error("perUnit(1, 0) does not panic with integer divide by zero")
	}
}
