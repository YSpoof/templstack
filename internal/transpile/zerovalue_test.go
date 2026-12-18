package transpile

import (
	"go/types"
	"testing"
)

// ZeroValue writes a value type's zero as a struct literal fills a field
// left out, and refuses a type that is no value.
func TestZeroValue(t *testing.T) {
	point := types.NewStruct([]*types.Var{
		types.NewField(0, nil, "X", types.Typ[types.Int], false),
		types.NewField(0, nil, "Tags", types.NewSlice(types.Typ[types.String]), false),
	}, nil)
	for typ, want := range map[types.Type]string{types.Typ[types.Int]: "0n", types.Typ[types.String]: `""`, point: `({X: 0n, Tags: []})`} {
		if got, ok := ZeroValue(typ); !ok || got != want {
			t.Errorf("ZeroValue(%s) = %q, %v; want %q", typ, got, ok, want)
		}
	}
	if _, ok := ZeroValue(types.NewMap(types.Typ[types.String], types.Typ[types.Int])); ok {
		t.Error("ZeroValue of a map: ok, want refused")
	}
}
