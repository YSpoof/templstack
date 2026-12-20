package render

import (
	"context"
	"reflect"
	"strings"
	"testing"
)

// TestRegionScope: the page region numbers its identities "0:N" and its
// shards "0.1", ...; the layouts' identities around it do not depend on
// what the region declares; a second region placement numbers on; the
// region is no shard.
func TestRegionScope(t *testing.T) {
	ids := func(declared int) []ID {
		rc := &Context{}
		page := With(context.Background(), rc)
		next := func(ctx context.Context) ID {
			_, id := NextID(ctx, "test")
			id.Key = 0 // counts across scopes: not the page's
			return id
		}
		got := []ID{next(page)}
		region, err := EnterRegion(page)
		if err != nil {
			t.Fatal(err)
		}
		for range declared {
			got = append(got, next(region))
		}
		shard, instance, err := EnterShard(region, "x.s")
		if err != nil || instance != "0.1" {
			t.Fatalf("shard in the region: %q, %v", instance, err)
		}
		got = append(got, next(shard))
		layoutShard, instance, _ := EnterShard(page, "x.s")
		if instance != "1" {
			t.Errorf("layout shard after the region: %q, want 1", instance)
		}
		return append(got, next(page), next(layoutShard))
	}
	want := []ID{{0, "", 0}, {0, "0", 0}, {0, "0", 1}, {0, "0", 2}, {0, "0.1", 0}, {0, "", 1}, {0, "1", 0}}
	if got := ids(3); !reflect.DeepEqual(got, want) {
		t.Errorf("identities %v, want %v", got, want)
	}
	if few := ids(0); !reflect.DeepEqual(few[len(few)-2:], want[len(want)-2:]) {
		t.Errorf("layout identities after an empty region: %v", few)
	}

	rc := &Context{}
	page := With(context.Background(), rc)
	first, _ := EnterRegion(page)
	NextID(first, "test")
	second, _ := EnterRegion(page)
	if _, id := NextID(second, "test"); id.Instance != "0" || id.N != 1 {
		t.Errorf("a second placement: %v, want 0:1", id)
	}
	if InShard(first) || !InShard(mustShard(t, first)) {
		t.Error("the region is a shard, or its shard is not")
	}
	if (ID{Instance: "0"}).InShard() || !(ID{Instance: "0.2"}).InShard() || (ID{}).InShard() {
		t.Error("ID.InShard")
	}
	if _, err := EnterRegion(mustShard(t, page)); err == nil {
		t.Error("a region entered inside a shard")
	}
	if ctx, err := EnterRegion(context.Background()); err != nil || ctx != context.Background() {
		t.Error("a region without a render")
	}
}

func mustShard(t *testing.T, ctx context.Context) context.Context {
	t.Helper()
	inner, _, err := EnterShard(ctx, "x.s")
	if err != nil {
		t.Fatal(err)
	}
	return inner
}

// TestRegionShardNesting: the region's prefix is no level: shards nest 8
// deep inside it as outside, and the instances keep the shared form.
func TestRegionShardNesting(t *testing.T) {
	ctx, err := EnterRegion(With(context.Background(), &Context{}))
	if err != nil {
		t.Fatal(err)
	}
	instance := ""
	for range 8 {
		if ctx, instance, err = EnterShard(ctx, "x.s"); err != nil {
			t.Fatal(err)
		}
	}
	if instance != "0.1.1.1.1.1.1.1.1" || !InstanceForm.MatchString(instance) {
		t.Errorf("eighth level %q", instance)
	}
	if _, instance, err := EnterShard(ctx, "x.s"); err == nil || !strings.Contains(err.Error(), "nest") {
		t.Errorf("ninth level %q: error %v", instance, err)
	}
	for _, bad := range []string{"0", "0.0", "00.1", "1.0.1", "0.1.1.1.1.1.1.1.1.1"} {
		if InstanceForm.MatchString(bad) {
			t.Errorf("instance %q accepted", bad)
		}
	}
}

// TestRegionState: a signal of the region is page state: no type check,
// no limit, never held for a shard request, never restored from one.
func TestRegionState(t *testing.T) {
	rc := tableRender(t)
	region, _ := EnterRegion(With(context.Background(), rc))
	_, id := NextState(region, reflect.TypeFor[map[string]int]()) // a type a shard could not carry
	if id.Instance != RegionInstance {
		t.Fatalf("identity %v", id)
	}
	rc.HoldState(id, &fakeSignal{id: id}, nil)
	if rc.SignalTable() != "" {
		t.Error("a region signal was held")
	}
	rc.Restore(map[string]Sent{"0:0": {Type: "i", Value: []byte(`"1"`)}})
	if _, ok := rc.Restored(ID{Instance: "0"}, reflect.TypeFor[int]()); ok {
		t.Error("a region signal was restored from a shard request")
	}
}

// TestFrameTable: the frame's part of the table is the layouts' signals and
// derived values, by identity, and the forms captured outside the region
// (InRegion), without the region's entries and the held shard state.
func TestFrameTable(t *testing.T) {
	withFakes(t, map[int]any{0: 1, 1: 2, 2: 3, 3: 4, 4: 5})
	rc := tableRender(t)
	ctx := With(context.Background(), rc)
	layout := &fakeSignal{id: ID{Key: 0, N: 0}}
	region := &fakeSignal{id: ID{Key: 1, Instance: "0", N: 0}}
	regionShard := &fakeSignal{id: ID{Key: 2, Instance: "0.1", N: 0}}
	layoutShard := &fakeSignal{id: ID{Key: 3, Instance: "1", N: 0}}
	held := &fakeSignal{id: ID{Key: 4, Instance: "1", N: 1}}
	rc.HoldState(held.id, held, nil)
	payloadOf(t, rc, layout, layoutShard, FormCapture{Name: "search"}, FormCapture{Name: "both"})
	_ = InRegion(ctx, func() error {
		payloadOf(t, rc, region, regionShard, layout, FormCapture{Name: "contact"}, FormCapture{Name: "both"})
		return nil
	})
	_ = rc.SignalTable() // writes the held state
	want := `[0,"i","1"]` + "\n" + `["1:0","i","4"]` + "\n" + `["search",{}]` + "\n" + `["both",{}]` + "\n"
	if got := rc.FrameTable(); got != want {
		t.Errorf("frame table\n%s\nwant\n%s", got, want)
	}
	if (&Context{}).FrameTable() != "" {
		t.Error("a render without a table")
	}
}
