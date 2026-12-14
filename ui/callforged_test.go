package ui

import (
	"net/http"
	"sync/atomic"
	"testing"
)

// forgedRuns counts the runs of the struct and slice procedures below.
var forgedRuns atomic.Int64

var (
	forgedSlice = NewProc1("uiCallForged.slice", func(cx *Cx, weights []float64) int { forgedRuns.Add(1); return len(weights) })
	forgedForm  = NewProc1("uiCallForged.form", func(cx *Cx, p person) string { forgedRuns.Add(1); return p.Name })
	forgedBoth  = NewProc2("uiCallForged.both", func(cx *Cx, p person, weights []float64) int { forgedRuns.Add(1); return p.Age })
)

// A forged element of a slice or field of a struct is a 400 and the
// function does not run, as for the scalar arguments.
func TestCallForgedElementsDoNotRun(t *testing.T) {
	tests := []struct{ name, proc, body string }{
		{"bool element for float64", "uiCallForged.slice", `[[true]]`},
		{"number element for float64", "uiCallForged.slice", `[[1.5]]`},
		{"null element", "uiCallForged.slice", `[[null]]`},
		{"one bad element after good ones", "uiCallForged.slice", `[["1","2","x"]]`},
		{"nested array element", "uiCallForged.slice", `[[["1"]]]`},
		{"object for the slice", "uiCallForged.slice", `[{"0":"1"}]`},
		{"wrong field type", "uiCallForged.form", `[{"Name":"Ann","Age":"thirty"}]`},
		{"number for a text field", "uiCallForged.form", `[{"Name":5,"Age":"30"}]`},
		{"field renamed", "uiCallForged.form", `[{"Name":"Ann","Years":"30"}]`},
		{"field in another case", "uiCallForged.form", `[{"name":"Ann","Age":"30"}]`},
		{"field missing", "uiCallForged.form", `[{"Age":"30"}]`},
		{"field twice", "uiCallForged.form", `[{"Name":"Ann","Name":"Bo","Age":"30"}]`},
		{"extra field", "uiCallForged.form", `[{"Name":"Ann","Age":"30","Admin":true}]`},
		{"array for the struct", "uiCallForged.form", `[["Ann","30"]]`},
		{"struct good, slice element forged", "uiCallForged.both", `[{"Name":"Ann","Age":"30"},[true]]`},
		{"struct forged, slice good", "uiCallForged.both", `[{"Name":"Ann","Age":true},["1"]]`},
	}
	for _, test := range tests {
		before := forgedRuns.Load()
		rw := postCall(test.proc, test.body, nil)
		if rw.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400 (%s)", test.name, rw.Code, rw.Body)
		}
		if forgedRuns.Load() != before {
			t.Errorf("%s: the function ran", test.name)
		}
	}
	// The counter counts: the same procedures run for good values.
	before := forgedRuns.Load()
	if rw := postCall("uiCallForged.both", `[{"Name":"Ann","Age":"30"},["1","2.5"]]`, nil); rw.Code != http.StatusOK || forgedRuns.Load() != before+1 {
		t.Errorf("good arguments: status %d, %d runs", rw.Code, forgedRuns.Load()-before)
	}
}
