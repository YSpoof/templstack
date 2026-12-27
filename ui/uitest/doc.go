// Package uitest tests an application through its http.Handler as the
// browser and the framework's runtime use it, without a browser and without
// writing the wire format by hand.
//
// A Client is one visitor of one handler: it serves each request in the
// test's process, as an HTTPS request to localhost (NewPlain: from a plain
// HTTP page of another host), keeps the cookies of its answers and does not
// follow redirects. Every request returns an Answer:
//
//	c := uitest.New(t, Handler())
//	page := c.Get("/")
//	if !strings.Contains(page.Clean(), `<p class="count">0</p>`) { ... }
//	greeting := uitest.Value[string](c.Call(greet, "Ada"))
//
// Procedures, resources, streams, shards and forms are named by their
// declared values, so a renamed one is a compile error in the test. Every
// helper fails the test with t.Fatalf on the t of the client that made the
// request, before any request when the test itself is wrong.
//
// The package's functions and types are a compatibility promise; the wire
// format is not: paths, bodies, header values and marker forms may change,
// and so may Answer.Body beyond what the application renders. Client.Do and
// Answer.Body are the escape hatch, and depend on the wire.
package uitest
