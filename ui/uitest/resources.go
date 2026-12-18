package uitest

import (
	"net/http"
	"reflect"
	"slices"

	"github.com/yspoof/templstack/ui/internal/link"
)

// ResourceInfo is a resource the client's handler serves, as Resources
// lists it. Its name is the registered one, as in the endpoint's path.
type ResourceInfo struct {
	// Name is the resource's registered name.
	Name string
	// Args holds the Go type of each argument, as text for a report.
	Args []string
	// Live is set for a resource made with ui.Live.
	Live bool

	params []reflect.Type
	result reflect.Type
	encode func(args []any) (path string, body []byte, err error)
}

// ZeroArgs returns the zero value of each argument: what ResourceByName
// sends when nothing sensible is known of them.
func (r ResourceInfo) ZeroArgs() []any {
	args := make([]any, len(r.params))
	for i, p := range r.params {
		args[i] = reflect.Zero(p).Interface()
	}
	return args
}

// Resources lists the resources the client's handler serves, sorted by
// name: those created at package level in the packages of its route tree,
// as its endpoint answers them. Procedures, shards, forms and streams are
// other endpoints and are not listed. It fails the test when the handler
// reaches no route tree.
func (c *Client) Resources() []ResourceInfo {
	c.t.Helper()
	t := c.pageTree("/")
	if t == nil {
		c.t.Fatalf("uitest.Resources: the client's handler reaches no route tree at /")
	}
	infos := link.Resources(t)
	list := make([]ResourceInfo, len(infos))
	for i, info := range infos {
		args := make([]string, len(info.Params))
		for j, p := range info.Params {
			args[j] = p.String()
		}
		list[i] = ResourceInfo{Name: info.Name, Args: args, Live: info.Live, params: info.Params, result: info.Result, encode: info.Encode}
	}
	return list
}

// ResourceByName reads the resource name, one of Resources, with args as
// Resource does and returns the same answer; args are checked against the
// resource's parameters as Call checks them (ResourceInfo.ZeroArgs gives
// zero values). It fails the test when the handler serves no resource of
// that name.
func (c *Client) ResourceByName(name string, args ...any) *Answer {
	c.t.Helper()
	list := c.Resources()
	i := slices.IndexFunc(list, func(r ResourceInfo) bool { return r.Name == name })
	if i < 0 {
		c.t.Fatalf("uitest.ResourceByName: the client's handler serves no resource %q", name)
	}
	path, body, err := list[i].encode(args)
	if err != nil {
		c.t.Fatalf("uitest.ResourceByName: %v", err)
	}
	a := c.send(http.MethodPost, path, link.CallRequest, "", body)
	a.typ = list[i].result
	item, status, err := link.ReadResourceItem(a.Status, a.Header, []byte(a.Body))
	if err != nil {
		c.t.Fatalf("uitest.ResourceByName: %v", err)
	}
	if status != 0 {
		a.Status = status
	}
	a.item = item
	return a
}
