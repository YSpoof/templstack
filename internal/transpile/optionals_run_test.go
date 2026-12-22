package transpile_test

import (
	"math"
	"testing"

	"github.com/yspoof/templstack/internal/transpile/testdata/run"
)

// choiceRows are structs with optional fields: every one nil, then false,
// true, 0, -1, the largest int, 1.5, "" and "x" across them.
var choiceRows = [][]any{
	{run.Choice{}},
	{run.Choice{Title: "a", News: new(false), Count: new(0), Rate: new(0.0), Note: new("")}},
	{run.Choice{Title: "b", News: new(true), Count: new(-1), Rate: new(1.5), Note: new("x")}},
	{run.Choice{Title: "c", News: new(true), Count: new(math.MaxInt), Note: new("é😀")}},
	{run.Choice{Title: "d", Count: new(3), Rate: new(-2.25)}},
}

// optionalIntRows and optionalFloatRows are slices of optional values.
var (
	optionalIntRows   = [][]any{{[]*int{}}, {[]*int{nil}}, {[]*int{new(0), nil, new(-1), new(math.MaxInt)}}, {[]*int{new(2), new(3)}}}
	optionalFloatRows = [][]any{{[]*float64{}}, {[]*float64{nil, new(1.5), new(-0.0), nil}}}
)

// TestOptionalValuesRun runs the programs of testdata/run/optionals.go in
// Go and, translated, in Node: the same result, or the same panic for nil.
func TestOptionalValuesRun(t *testing.T) {
	runPrograms(t, []program{
		{"ChoiceRead", run.ChoiceRead, choiceRows},
		{"ChoiceBack", run.ChoiceBack, choiceRows},
		{"ChoiceZero", run.ChoiceZero, choiceRows},
		{"ChoiceAssign", run.ChoiceAssign, choiceRows},
		{"ChoiceDeref", run.ChoiceDeref, choiceRows},
		{"ChoiceDerefInt", run.ChoiceDerefInt, choiceRows},
		{"ChoiceText", run.ChoiceText, choiceRows},
		{"ChoiceSwitch", run.ChoiceSwitch, choiceRows},
		{"OptionalBoolPass", run.OptionalBoolPass, choiceRows},
		{"OptionalInts", run.OptionalInts, optionalIntRows},
		{"OptionalIntsBack", run.OptionalIntsBack, optionalIntRows},
		{"OptionalFloats", run.OptionalFloats, optionalFloatRows},
	})
}
