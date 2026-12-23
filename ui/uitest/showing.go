package uitest

import (
	"slices"

	"github.com/yspoof/templstack/ui/internal/link"
)

// Showing returns a client that sends, with its next calls and
// submissions in place, the requests of placements, as the runtime sends
// those of the instances on the page of the shards a procedure or form
// declares with ui.Refreshes: the answer then carries the render of each
// one whose shard the function refreshed, which Answer.Rendered reads. The
// client is the same visitor: it shares everything else with c. A
// placement of a shard the procedure or form does not declare, more than
// 16 placements, or a submission without InPlace fails the test.
func (c *Client) Showing(placements ...Placement) *Client {
	c.t.Helper()
	for _, p := range placements {
		if p.name == "" {
			c.t.Fatalf("uitest.Showing: a placement is empty; take one from Answer.Shard")
		}
	}
	shown := c.copied()
	shown.showing = slices.Clone(placements)
	return shown
}

// riders returns the requests of the placements of Showing.
func (c *Client) riders(helper string) []link.Rider {
	c.t.Helper()
	var riders []link.Rider
	for _, p := range c.showing {
		_, body, err := link.EncodeShard(p.name, p.instance, p.args, p.signals, nil)
		if err != nil {
			c.t.Fatalf("%s: %v", helper, err)
		}
		riders = append(riders, link.Rider{Name: p.name, Body: body})
	}
	return riders
}

// Rendered returns the render of the instance of p that the answer
// carries (Client.Showing) as the answer of the instance's own request:
// status 200, the headers of a shard's answer and the content as Body, so
// Clean and Shard work on it (204 stands for an unchanged digest, which a
// test never sends). It returns nil when the answer carries none for p:
// the function did not refresh its shard, or the shard is behind other
// middleware than the procedure or form.
func (a *Answer) Rendered(p Placement) *Answer {
	a.t.Helper()
	renders, err := link.ReadInline(a.Status, a.Header, []byte(a.Body))
	if err != nil {
		a.t.Fatalf("uitest.Rendered: %v", err)
	}
	for _, e := range renders {
		if e.Name == p.name && e.Instance == p.instance {
			status, h, body := link.InlineAnswer(e)
			return &Answer{Status: status, Header: h, Body: body, t: a.t, derived: true, plain: a.plain, local: a.local}
		}
	}
	return nil
}

// ResourceSet is a set of arguments of a resource that a page shows, as
// Shown makes it: what ShowingResources sends and Answer.Carried reads.
type ResourceSet struct {
	resource any
	args     []any
}

// Shown returns the set of arguments args of the resource declared as
// resource, as a page that reads it shows it. Whether they fit the
// resource's parameters is checked when a call or submission sends them.
func Shown(resource any, args ...any) ResourceSet {
	return ResourceSet{resource: resource, args: slices.Clone(args)}
}

// ShowingResources returns a client that sends, with its next calls and
// submissions in place, the sets, as the runtime sends the argument sets
// of the resources a procedure or form declares with ui.Refreshes that the
// page shows: the answer then carries the item of each set whose resource
// the function refreshed, which Answer.Carried reads. The client is the
// same visitor and shows the placements of Showing too; it shares
// everything else with c. A set of a resource the procedure or form does
// not declare, one that does not fit the resource's parameters, a set
// twice, more than 32 sets, or a submission without InPlace fails the test.
func (c *Client) ShowingResources(sets ...ResourceSet) *Client {
	c.t.Helper()
	for _, s := range sets {
		if s.resource == nil {
			c.t.Fatalf("uitest.ShowingResources: a set is empty; make one with Shown")
		}
	}
	shown := c.copied()
	shown.showingResources = slices.Clone(sets)
	return shown
}

// reads returns the sets of ShowingResources for the request encoders.
func (c *Client) reads() []link.ResourceRead {
	reads := make([]link.ResourceRead, len(c.showingResources))
	for i, s := range c.showingResources {
		reads[i] = link.ResourceRead{Resource: s.resource, Args: s.args}
	}
	return reads
}

// readKeys returns the identity of each set of ShowingResources, in order:
// the items of the answer come in the same order.
func (c *Client) readKeys(helper string) []readKey {
	c.t.Helper()
	keys := make([]readKey, len(c.showingResources))
	for i, s := range c.showingResources {
		name, key, _, err := link.ResourceSet(s.resource, s.args)
		if err != nil {
			c.t.Fatalf("%s: %v", helper, err)
		}
		keys[i] = readKey{name, key}
	}
	return keys
}

// readKey identifies a set of arguments of a resource.
type readKey struct{ name, key string }

// Carried returns the item that the answer carries for the set args of the
// resource declared as resource (Client.ShowingResources) as the answer of
// the resource's own request, as Client.Resource returns it: Value reads
// its result, and Status is the status when the resource chose one
// (cx.Fail). It returns nil when the answer carries none for the set: the
// function did not refresh the resource, it redirected, failed or
// refreshed the page, or the resource's middleware answered itself or
// failed (the browser then asks for it). It fails the test for a set the
// request did not carry.
func (a *Answer) Carried(resource any, args ...any) *Answer {
	a.t.Helper()
	name, key, result, err := link.ResourceSet(resource, args)
	if err != nil {
		a.t.Fatalf("uitest.Carried: %v", err)
	}
	i := slices.Index(a.sent, readKey{name, key})
	if i < 0 {
		a.t.Fatalf("uitest.Carried: the request carried no set of resource %s with these arguments; give it to ShowingResources", name)
	}
	items, err := link.ReadRidden(a.Status, a.Header, []byte(a.Body))
	if err != nil {
		a.t.Fatalf("uitest.Carried: %v", err)
	}
	if i >= len(items) || string(items[i]) == "null" {
		return nil
	}
	carried, err := a.itemAnswer(items[i], result)
	if err != nil {
		a.t.Fatalf("uitest.Carried: %v", err)
	}
	return carried
}
