package uitest

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"reflect"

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

// PageData sends the page data request of path with reads, as the runtime
// will on a navigation that renders the page in the browser: a POST to the
// page's URL with X-Templstack-Data: 1 and the reads as [NAME, ARGS]
// tuples. The page's middleware runs; its function and render do not. It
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
	body := []byte{'['}
	types := make([]reflect.Type, len(reads))
	for i, read := range reads {
		_, set, result, err := link.EncodeResource(read.resource, read.args)
		if err != nil {
			c.t.Fatalf("uitest.PageData: read %d: %v", i+1, err)
		}
		name, _, _ := render.ResourceOf(read.resource) // EncodeResource checked it
		quoted, err := json.Marshal(name)
		if err != nil {
			c.t.Fatalf("uitest.PageData: read %d: %v", i+1, err)
		}
		if i > 0 {
			body = append(body, ',')
		}
		// set is [ARGS] of the resource's own request: one set.
		body = fmt.Appendf(body, "[%s,%s]", quoted, set[1:len(set)-1])
		types[i] = result
	}
	r := c.request(http.MethodPost, path, link.CallRequest, "", append(body, ']'))
	r.Header.Set("X-Templstack-Data", "1")
	a := c.serve(r)
	a.items = c.pageItems(a, types)
	return a
}

// pageItems returns the items of a, a page data answer to reads whose
// results are of types: none unless a is 200.
func (c *Client) pageItems(a *Answer, types []reflect.Type) []*Answer {
	c.t.Helper()
	if a.Status != http.StatusOK {
		return nil
	}
	var values []jsontext.Value
	if err := json.Unmarshal([]byte(a.Body), &values); err != nil || len(values) != len(types) {
		c.t.Fatalf("uitest.PageData: the answer %.80s is not %d items", a.Body, len(types))
	}
	items := make([]*Answer, len(values))
	for i, v := range values {
		one := append(append([]byte{'['}, v...), ']')
		item, status, err := link.ReadResourceItem(a.Status, a.Header, one)
		if err != nil {
			c.t.Fatalf("uitest.PageData: item %d: %v", i+1, err)
		}
		items[i] = &Answer{Status: a.Status, Header: a.Header, Body: string(v), t: a.t, typ: types[i], item: item, plain: a.plain, local: a.local}
		if status != 0 {
			items[i].Status = status
		}
	}
	return items
}

// Item returns the item of read i (from 0) of a page data answer
// (PageData): its Status is the status the resource's function chose
// ([STATUS]), else 200 with a result that Value reads. It fails the test
// for an answer that is not 200, or holds no item i.
func (a *Answer) Item(i int) *Answer {
	a.t.Helper()
	if i < 0 || i >= len(a.items) {
		a.t.Fatalf("uitest.Item: the answer (status %d) holds %d items, not item %d", a.Status, len(a.items), i)
	}
	return a.items[i]
}

// HasView reports whether the page of pattern, as its route tree lists the
// page (/posts/{id}), passed the page check: its view exists; templstack
// generate -explain says why not. It fails the test when no registered
// route tree has a page of pattern.
func (c *Client) HasView(pattern string) bool {
	c.t.Helper()
	page, has := link.HasView(pattern)
	if !page {
		c.t.Fatalf("uitest.HasView: no route tree has a page %q", pattern)
	}
	return has
}

// RendersInBrowser reports whether a navigation to the page of pattern, as
// its route tree lists the page (/posts/{id}), may be rendered in the
// browser: its tree's pages.js names the page's view, which it does only
// once ui.ServerNavigation(false) turned views on, for a page with a view
// (HasView). It fails the test when no registered route tree has a page of
// pattern.
func (c *Client) RendersInBrowser(pattern string) bool {
	c.t.Helper()
	page, renders := link.RendersInBrowser(pattern)
	if !page {
		c.t.Fatalf("uitest.RendersInBrowser: no route tree has a page %q", pattern)
	}
	return renders
}
