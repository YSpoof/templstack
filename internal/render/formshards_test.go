package render

import (
	"net/url"
	"reflect"
	"slices"
	"testing"
)

// The pair _shards of a submission in place (add-single-flight) is taken
// out before the field lookup: it names no field, and a second one is
// refused as any value given twice.
func TestDecodePairsShards(t *testing.T) {
	type input struct{ Name string }
	fields, err := FormFields(reflect.TypeFor[input]())
	if err != nil {
		t.Fatal(err)
	}
	values, err := decodePairs(url.Values{"Name": {"a"}, ShardsPair: {"[]"}}, reflect.TypeFor[input](), fields)
	if err != nil || !slices.Equal(values.Shards, []string{"[]"}) || values.Input.Interface().(input).Name != "a" || values.Texts[ShardsPair] != nil {
		t.Errorf("%+v %v", values, err)
	}
	if values, err := decodePairs(url.Values{"Name": {"a"}}, reflect.TypeFor[input](), fields); err != nil || values.Shards != nil {
		t.Errorf("without the pair: %+v %v", values, err)
	}
	if _, err := decodePairs(url.Values{ShardsPair: {"[]", "[]"}}, reflect.TypeFor[input](), fields); err == nil {
		t.Error("_shards twice decoded")
	}
}
