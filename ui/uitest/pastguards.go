package uitest

import "net/http"

// PastGuards returns a client whose requests run with every middleware
// chain of the route tree replaced by stand: a middleware the test writes
// in place of the directories' own, which puts in the request's context
// what the real guard would put there for the viewer under test, and
// refuses nobody. Wherever a request would run behind a directory's chain
// (a page, a navigation, a page data request, a resource, a procedure, a
// stream, a form, a shard, a direct upload's hook), it runs behind stand
// instead, constructed for the request, which counts as that chain having
// run: a page past the guards places the shards and reads the resources of
// its own directory. So each helper reaches the declaration's function,
// and the answer is the function's own: its cx.Fail, its 404, its value.
// What a declaration behind no middleware serves runs as before, without
// stand; but when no request of the client ran behind a directory's
// middleware, though one was answered with a success, the test fails at
// its end: stand never ran, so the test proved nothing of it, as for a
// tree without middleware. Everything else stays real: the origin and token checks, the
// decoding and bounds of the arguments, the rule of reads that write, the
// request in the endpoint's shape.
//
// A test that passes proves that the function's own check refuses the
// viewer stand describes, or answers for it. It does not prove that the
// real guard and the function agree on who the viewer is: what stand puts
// in the context is the test's claim; test the guard with the plain client.
//
// Only a test's client can do this: stand travels in the context of the
// requests the client makes, which no request from the network carries.
// The client is a copy of c, as From makes one: it shares the cookies, and
// a client With or From makes of it is past the guards too; c is not.
func (c *Client) PastGuards(stand func(http.Handler) http.Handler) *Client {
	c.t.Helper()
	if stand == nil {
		c.t.Fatalf("uitest.PastGuards: the stand-in is nil")
	}
	past := c.copied()
	past.stand, past.use = stand, &standUse{}
	c.t.Cleanup(func() { past.use.check(c.t) })
	return past
}
