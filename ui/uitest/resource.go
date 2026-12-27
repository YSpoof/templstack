package uitest

import (
	"net/http"
	"reflect"

	"github.com/yspoof/templstack/ui/internal/link"
)

// Resource reads the resource declared as resource with args through its
// endpoint, as the runtime does, and returns the answer: Value reads its
// result. args are checked against the resource's parameters as Call
// checks them. When the function chose a status (cx.Fail) or failed, the
// answer's Status is that status ([STATUS] in the answer), 500 for a
// failure; a redirect reads as Answer.Redirect, and a refusal (403, 404,
// a middleware's answer) as the status of the request.
func (c *Client) Resource(resource any, args ...any) *Answer {
	c.t.Helper()
	path, body, result, err := link.EncodeResource(resource, args)
	if err != nil {
		c.t.Fatalf("uitest.Resource: %v", err)
	}
	return c.readResource("uitest.Resource", path, body, result)
}

// readResource sends body to path, the request of a resource whose result
// is of type result, and returns the answer as Resource does; a failure
// names helper.
func (c *Client) readResource(helper, path string, body []byte, result reflect.Type) *Answer {
	c.t.Helper()
	a := c.send(http.MethodPost, path, link.CallRequest, "", body)
	a.typ = result
	item, status, err := link.ReadResourceItem(a.Status, a.Header, []byte(a.Body))
	if err != nil {
		c.t.Fatalf("%s: %v", helper, err)
	}
	if status != 0 {
		a.Status = status
	}
	a.item = item
	return a
}

// Embedded returns the result that page, the answer of a page or of a
// shard, carries for the resource declared as resource with args, decoded
// as T, and whether it carries one. A page carries a result only when the
// browser reads the resource there (a reactive expression or block reads
// it, a consumer read); a read the server alone makes carries none. A
// carried read publishes its arguments and every exported field of the
// result: Embedded shows what a visitor can read. It
// fails the test when T is not the resource's result type or args do not
// fit its parameters.
func Embedded[T any](page *Answer, resource any, args ...any) (T, bool) {
	page.t.Helper()
	var zero T
	v, ok, err := link.ReadEmbedded(page.Body, link.ReadToken(page.Header, page.Body), resource, args, reflect.TypeFor[T]())
	if err != nil {
		page.t.Fatalf("uitest.Embedded: %v", err)
	}
	if !ok {
		return zero, false
	}
	return v.Interface().(T), true
}
