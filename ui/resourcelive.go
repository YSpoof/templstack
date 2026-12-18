package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/yspoof/templstack/internal/render"
)

// Live resources (design-live-resources): a resource created with ui.Live
// is named on the live connection of a page that shows it, beside the
// page's live shards, and Invalidate makes every such page ask again for
// the argument sets it shows, through the resource's endpoint: a frame
// carries the name and a generation, never data. The hub keys a resource
// apart from a shard of the same name (liveResourceKey).

// resourceKeyMark starts the hub's key of a resource: it occurs in no name
// (namePattern), so no shard's key, its bare name, starts with it.
const resourceKeyMark = "@"

// liveResourceKey returns the hub's key of the live resource name.
func liveResourceKey(name string) string { return resourceKeyMark + name }

// splitKeys returns the names of the live shards and of the live resources
// among the hub's keys keys, each in the order of keys.
func splitKeys(keys []string) (shards, resources []string) {
	shards, resources = []string{}, []string{} // a nil list would be null: the page reads arrays
	for _, key := range keys {
		if name, ok := strings.CutPrefix(key, resourceKeyMark); ok {
			resources = append(resources, name)
		} else {
			shards = append(shards, key)
		}
	}
	return shards, resources
}

// lookupLiveResource returns the live resource name and true, or false for
// a name that is no live resource.
func lookupLiveResource(name string) (*proc, bool) {
	p := lookupResource(name)
	return p, p != nil && p.live
}

// liveTarget is what Invalidate and InvalidateFor know of a Refreshable:
// its key in the hub, its kind for messages, its name, whether it is live
// and the function of its Audience, nil for none.
type liveTarget struct {
	key, kind, name string
	live            bool
	audience        func(ctx context.Context) string
}

// liveTargetOf returns the liveTarget of it, a shard or a resource.
func liveTargetOf(it Refreshable) liveTarget {
	kind, name := it.refreshName()
	t := liveTarget{key: name, kind: kind, name: name}
	if kind == resourceEndpoint.key {
		t.key = liveResourceKey(name)
		if p := lookupResource(name); p != nil {
			t.live, t.audience = p.live, p.audience
		}
	} else if sh := lookupShard(name); sh != nil {
		t.live, t.audience = sh.live, sh.audience
	}
	return t
}

// liveGenOf returns the generation now of the resource name for the
// audience of ctx, and whether it is live; the error of an audience that
// fails. It is read before the reads it goes with run: a page never holds
// a generation newer than a result, so a change during a run is told by a
// frame.
func liveGenOf(ctx context.Context, name string) (gen uint64, live bool, err error) {
	p, live := lookupLiveResource(name)
	if !live {
		return 0, false, nil
	}
	audience, err := audienceOf(ctx, p.audience)
	if err != nil {
		return 0, true, err
	}
	return hub.generationFor(liveResourceKey(name), audience), true, nil
}

// readLiveGen records in rc, the render of ctx, the generation of resource
// name for the render's audience when it is live (liveGenOf), once per
// render, and is called before the render's first run of any set of name
// (member l of the table). An audience that fails stops the render, as a
// live shard's placement does.
func readLiveGen(ctx context.Context, rc *render.Context, name string) {
	if _, read := rc.LiveGen(name); read {
		return
	}
	gen, live, err := liveGenOf(ctx, name)
	if err != nil {
		panic(stopRender{fmt.Errorf("ui: resource %q: %w", name, err)})
	}
	if live {
		rc.KeepLiveGen(name, gen)
	}
}

// refreshFrame returns the frame of f, a refresh of a key of the hub:
// ["refresh", NAME, GEN] for a live shard, ["resource", NAME, GEN] for a
// live resource.
func refreshFrame(f liveRefresh) []byte {
	if name, ok := strings.CutPrefix(f.name, resourceKeyMark); ok {
		return liveFrame(liveFrameResource, name, f.gen)
	}
	return liveFrame(liveFrameRefresh, f.name, f.gen)
}
