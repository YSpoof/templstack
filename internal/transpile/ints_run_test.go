package transpile_test

import (
	"math"
	"testing"

	"github.com/yspoof/templstack/internal/transpile/testdata/run"
)

// edges are the int values around every integer type's limits, which the
// conversions of testdata/run/ints.go turn into each type's own edges.
var edges = ints(0, 1, -1, 2, 7, -7, 100, 127, 128, -128, -129, 255, 256, 300, -300,
	32767, 32768, -32768, -32769, 65535, 65536, 1<<31-1, 1<<31, -1<<31, -1<<31-1, 1<<32-1, 1<<32,
	1<<53+1, 1<<62, math.MaxInt64, math.MinInt64, math.MinInt64+1, math.MinInt64+1024, math.MinInt64+3072, -1025)

// intPrograms are the programs of testdata/run/ints.go.
var intPrograms = []program{
	{"Narrow", run.Narrow, edges},
	{"Widen", run.Widen, edges},
	{"Arith8", run.Arith8, edges},
	{"ArithU8", run.ArithU8, edges},
	{"Arith16", run.Arith16, edges},
	{"ArithU16", run.ArithU16, edges},
	{"Arith32", run.Arith32, edges},
	{"ArithU32", run.ArithU32, edges},
	{"Arith64", run.Arith64, edges},
	{"ArithU64", run.ArithU64, edges},
	{"Compare", run.Compare, edges},
	{"FloatOf", run.FloatOf, edges},
	{"Update", run.Update, edges},
	{"RangeSized", run.RangeSized, ints(0, 1, 5, -3, 127, 128)},
	{"SizedConstants", run.SizedConstants, edges},
	{"SizedFields", run.SizedFields, edges},
}

// TestIntsRun runs the integer programs in Go and, translated, in Node:
// conversions, arithmetic and comparisons of every integer type give Go's
// value, or Go's panic, at every width's edges.
func TestIntsRun(t *testing.T) { runPrograms(t, intPrograms) }
