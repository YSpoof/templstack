package uitest

import (
	"net/http"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// Placement is a place where a page, or a shard's answer, placed a shard:
// the shard, its instance, the arguments it was placed with and the values
// the answer's signal table holds for the instance's scope. Answer.Shard
// finds one; Client.Refresh renders it again.
type Placement struct {
	name, instance, args, signals string
}

// Shard returns the nth placement, counting from 1 in document order,
// nested ones included, of the shard declared as shard among the markers
// that carry the token of the answer's render. It fails the test, naming
// the shard, n and the count found, when there is no such placement. A
// page that announces no token, without ui.Scripts, or whose runtime script
// elements announce different ones, has none: the browser binds none of its
// markers either.
func (a *Answer) Shard(shard any, n int) Placement {
	a.t.Helper()
	name := shardName(a.t, "uitest.Shard", shard)
	token := link.ReadToken(a.Header, a.Body)
	var found []render.ShardStart
	for _, s := range render.ShardStarts(a.Body, token) {
		if s.Name == name {
			found = append(found, s)
		}
	}
	if n < 1 || n > len(found) {
		hint := ""
		switch {
		case token != "":
		case len(render.RuntimeScripts(a.Body)) > 1:
			hint = "; the page's runtime script elements announce different tokens, or one of them none, so the browser binds none of its markers"
		default:
			hint = "; the answer announces no token, so the browser binds none of its markers: render @ui.Scripts() in the page's head"
		}
		a.t.Fatalf("uitest.Shard: shard %s has no placement %d: the answer holds %d%s", name, n, len(found), hint)
	}
	s := found[n-1]
	return Placement{name: s.Name, instance: s.Instance, args: s.Payload, signals: s.Signals}
}

// Refresh requests the content of the shard of p as the runtime does for
// its instance: with the placed arguments, or with args, checked as Call
// checks them against the shard's arguments, a signal argument taking the
// value and keeping its identity. The signals of the instance's scope, its
// own and those of shards nested in it, are sent with the values the
// answer's signal table holds, as a browser sends them on its first
// refresh, a signal State made in the scope that no marker captures
// included: the table holds it, as it reaches the browser.
// An answer rendered without a table (ui.NewContext), whose markers carry
// their captures, sends none.
func (c *Client) Refresh(p Placement, args ...any) *Answer {
	c.t.Helper()
	if p.name == "" {
		c.t.Fatalf("uitest.Refresh: the placement is empty; take one from Answer.Shard")
	}
	path, body, err := link.EncodeShard(p.name, p.instance, p.args, p.signals, args)
	if err != nil {
		c.t.Fatalf("uitest.Refresh: %v", err)
	}
	return c.send(http.MethodPost, path, link.ShardRequest, "", body)
}
