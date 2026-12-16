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
	shown := *c
	shown.showing = slices.Clone(placements)
	return &shown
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
			return &Answer{Status: status, Header: h, Body: body, t: a.t, plain: a.plain, local: a.local}
		}
	}
	return nil
}
