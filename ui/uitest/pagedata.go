package uitest

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"reflect"
	"slices"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// PageRead is one read of a page data request; Read makes it.
type PageRead struct {
	resource any
	args     []any
}

// Read returns the read of the resource declared as resource with args, for
// PageData. args are checked against the resource's parameters as Call
// checks them.
func Read(resource any, args ...any) PageRead { return PageRead{resource, args} }

// PageData sends the page data request of path with reads: a POST to the
// page's URL with X-Templstack-Data: 1 and the reads as [NAME, ARGS]
// tuples. It is the request the runtime makes on a navigation that renders
// the page in the browser, without the navigation headers the runtime adds
// (ViewNavigate sends those). The page's middleware runs; its function and render do not. It
// returns the answer, whose Item(i) reads the item of read i with Value and
// Status as Resource's answer; a redirect reads as Answer.Redirect, and a
// refusal (400 for a read the page may not make, 403, a middleware's
// answer) as the status of the request. The request is off by default: a
// test turns it on with ui.ServerNavigation(false) and back with
// t.Cleanup; while it is off the page answers it as a POST without the
// header.
func (c *Client) PageData(path string, reads ...PageRead) *Answer {
	c.t.Helper()
	c.checkPath("uitest.PageData", path)
	body, types, err := pageDataBody(reads)
	if err != nil {
		c.t.Fatalf("uitest.PageData: %v", err)
	}
	r := c.request(http.MethodPost, path, link.CallRequest, "", body)
	r.Header.Set("X-Templstack-Data", "1")
	a := c.serve(r)
	if a.Status != http.StatusOK {
		return a
	}
	var values []jsontext.Value
	if err := json.Unmarshal([]byte(a.Body), &values); err != nil || len(values) != len(types) {
		c.t.Fatalf("uitest.PageData: the answer %.80s is not %d items", a.Body, len(types))
	}
	a.items = make([]*Answer, len(values))
	for i, v := range values {
		if a.items[i], err = a.itemAnswer(v, types[i]); err != nil {
			c.t.Fatalf("uitest.PageData: item %d: %v", i+1, err)
		}
		a.items[i].Body = string(v)
	}
	return a
}

// pageDataBody returns the body of a page data request with reads, a
// [NAME, ARGS] tuple each, and the type of each read's result.
func pageDataBody(reads []PageRead) (body []byte, types []reflect.Type, err error) {
	body = []byte{'['}
	types = make([]reflect.Type, len(reads))
	for i, read := range reads {
		_, set, result, err := link.EncodeResource(read.resource, read.args)
		if err != nil {
			return nil, nil, fmt.Errorf("read %d: %w", i+1, err)
		}
		name, _, _ := render.ResourceOf(read.resource) // EncodeResource checked it
		quoted, err := json.Marshal(name)
		if err != nil {
			return nil, nil, fmt.Errorf("read %d: %w", i+1, err)
		}
		if i > 0 {
			body = append(body, ',')
		}
		// set is [ARGS] of the resource's own request: one set.
		body = fmt.Appendf(body, "[%s,%s]", quoted, set[1:len(set)-1])
		types[i] = result
	}
	return append(body, ']'), types, nil
}

// itemAnswer returns the answer of a resource's own request that item
// stands for, one item of a's body, [TYPE, VALUE] or [STATUS], of a resource
// whose result is of typ: 200 with the result Value reads, or the status.
// An answer that is not of type application/json holds no item.
func (a *Answer) itemAnswer(item []byte, typ reflect.Type) (*Answer, error) {
	read, status, err := link.ReadResourceItem(http.StatusOK, a.Header, slices.Concat([]byte{'['}, item, []byte{']'}))
	switch {
	case err != nil:
		return nil, err
	case read == nil && status == 0:
		// ReadResourceItem reads no item of an answer of another type.
		return nil, fmt.Errorf("the answer is of type %q, not application/json", a.Header.Get("Content-Type"))
	case status == 0:
		status = http.StatusOK
	}
	part := a.part(status, a.Header, "")
	part.typ, part.item = typ, read
	return part, nil
}

// Item returns the item of read i (from 0) of a page data answer
// (PageData) or of a frame document (ViewNavigate, PrefetchView): its
// Status is the status the resource's function chose
// ([STATUS]), else 200 with a result that Value reads. It fails the test
// for an answer that is not 200, or holds no item i.
func (a *Answer) Item(i int) *Answer {
	a.t.Helper()
	if i < 0 || i >= len(a.items) {
		a.t.Fatalf("uitest.Item: the answer (status %d) holds %d items, not item %d", a.Status, len(a.items), i)
	}
	return a.items[i]
}
