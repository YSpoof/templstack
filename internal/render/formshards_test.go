package render

import (
	"net/url"
	"reflect"
	"slices"
	"testing"
)

// The pairs _shards and _resources of a submission in place
// (add-single-flight) are taken out before the field lookup: they name no
// field, and a second one is refused as any value given twice.
func TestDecodePairsShards(t *testing.T) {
	type input struct{ Name string }
	fields, err := FormFields(reflect.TypeFor[input]())
	if err != nil {
		t.Fatal(err)
	}
	values, err := decodePairs(url.Values{"Name": {"a"}, ShardsPair: {"[]"}, ResourcesPair: {"[1]"}}, reflect.TypeFor[input](), fields)
	if err != nil || !slices.Equal(values.Shards, []string{"[]"}) || !slices.Equal(values.Resources, []string{"[1]"}) || values.Input.Interface().(input).Name != "a" ||
		values.Texts[ShardsPair] != nil || values.Texts[ResourcesPair] != nil {
		t.Errorf("%+v %v", values, err)
	}
	if values, err := decodePairs(url.Values{"Name": {"a"}}, reflect.TypeFor[input](), fields); err != nil || values.Shards != nil || values.Resources != nil {
		t.Errorf("without the pairs: %+v %v", values, err)
	}
	for _, pair := range []string{ShardsPair, ResourcesPair} {
		if _, err := decodePairs(url.Values{pair: {"[]", "[]"}}, reflect.TypeFor[input](), fields); err == nil {
			t.Errorf("%s twice decoded", pair)
		}
	}
}
