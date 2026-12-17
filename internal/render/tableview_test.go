package render

import (
	"context"
	"encoding/json/jsontext"
	"strings"
	"testing"
)

// indexModule is the module of the view x.Index of these tests.
const indexModule = "view-0123456789abcdef01234567.js"

// withViewFile makes ViewFile name indexModule for x.Index, and no module
// for any other key, for the rest of the test.
func withViewFile(t *testing.T) {
	t.Helper()
	old := ViewFile
	ViewFile = func(key string) string {
		if key == "x.Index" {
			return indexModule
		}
		return ""
	}
	t.Cleanup(func() { ViewFile = old })
}

// viewRender returns a page render of a route whose view is x.Index, that
// keeps a table and whose layout read resource "layout" before the region,
// the page region's context, and the function that runs region in the
// region.
func viewRender(t *testing.T) (rc *Context, page, region context.Context) {
	t.Helper()
	rc = tableRender(t)
	rc.RouteView = "x.Index"
	page = With(context.Background(), rc)
	rc.KeepResource(ResourceRead{Name: "layout", Args: jsontext.Value(`[]`), Value: 1})
	region, err := EnterRegion(page)
	if err != nil {
		t.Fatal(err)
	}
	return rc, page, region
}

// Member v of a development render's table: the view the page region's own
// scope recorded first, its file by ViewFile, its captures' payload as
// written inline, and every read the region made with a value, consumer or
// not, in the memo's order, a layout's read the region made again
// included; a stopped read and a read of the layouts alone are not.
func TestTableView(t *testing.T) {
	withFakeResources(t)
	withViewFile(t)
	t.Cleanup(SwitchDev(true))
	rc, page, region := viewRender(t)
	if err := RecordView(page, "x.Layout", nil); err != nil {
		t.Fatal(err)
	}
	err := InRegion(region, func() error {
		shard, _, err := EnterShard(region, "x.s")
		if err != nil {
			return err
		}
		if err := RecordView(shard, "x.Shard", nil); err != nil {
			return err
		}
		if err := RecordView(region, "x.Index", []any{"3", 2, []string{"a"}, fakeResource{name: "posts.list"}}); err != nil {
			return err
		}
		if err := RecordView(region, "x.Second", nil); err != nil {
			return err
		}
		readRows(rc)
		rc.ConsumeResource("posts.list", jsontext.Value(`["2"]`))
		_, _ = rc.LookupResource("layout", jsontext.Value(`[]`))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	rc.KeepResource(ResourceRead{Name: "after", Args: jsontext.Value(`[]`), Value: 2})
	want := `<!--ts= {` + CommentEscaper.Replace(`"r":[["posts.list",["2"],"[{X:i,Y:t}]",[{"X":"1","Y":"<!-- -->"}]]],`+
		`"v":["`+indexModule+`",["3","2",["a"],"posts.list"],[["layout",[],"i","1"],["posts.list",["2"],"[{X:i,Y:t}]",[{"X":"1","Y":"<!-- -->"}]],["other",[],"i","5"],["posts.list",["3"],"[{X:i,Y:t}]",[]]]]`) + `}-->`
	if got := rc.SignalTable(); got != want {
		t.Errorf("table\n got %s\nwant %s", got, want)
	}
	if _, ok := parseTable(want[len("<!--ts= ") : len(want)-len("-->")]); !ok {
		t.Errorf("the reader refuses %s", want)
	}
	// Not in the layouts' part of the frame.
	if frame := rc.FrameTable(); frame != "" {
		t.Errorf("frame %q", frame)
	}
}

// Outside development mode, without a record, or for a record outside the
// region, a shard of it or a render without a table, the table has no v.
func TestTableNoView(t *testing.T) {
	withFakeResources(t)
	withViewFile(t)
	inRegion := func(region context.Context, record bool) error {
		return InRegion(region, func() error {
			if record {
				return RecordView(region, "x.Index", []any{"3"})
			}
			return nil
		})
	}
	for _, dev := range []bool{false, true} {
		t.Cleanup(SwitchDev(dev))
		rc, _, region := viewRender(t)
		if err := inRegion(region, !dev); err != nil {
			t.Fatal(err)
		}
		if got := rc.SignalTable(); got != "" {
			t.Errorf("dev %v: %s", dev, got)
		}
	}
	// A render without a table: nothing recorded, no failure.
	t.Cleanup(SwitchDev(true))
	plain := &Context{}
	region, err := EnterRegion(With(context.Background(), plain))
	if err != nil {
		t.Fatal(err)
	}
	if err := inRegion(region, true); err != nil || plain.table != nil {
		t.Errorf("no table: %v", err)
	}
	if err := RecordView(context.Background(), "x.Index", nil); err != nil {
		t.Errorf("no render: %v", err)
	}
	// A view of a key no view is registered under has no module: no v,
	// which the browser would refuse.
	rc, _, region := viewRender(t)
	if err := InRegion(region, func() error { return RecordView(region, "x.Unregistered", nil) }); err != nil || rc.SignalTable() != "" {
		t.Errorf("unregistered: %v %s", err, rc.SignalTable())
	}
	// A capture the payload cannot write fails the render, naming the view.
	rc, _, region = viewRender(t)
	err = InRegion(region, func() error { return RecordView(region, "x.Index", []any{map[int]int{}}) })
	if err == nil || rc.table.view != nil {
		t.Errorf("bad capture: %v", err)
	}
}

// Only the route's own view is recorded: a page the region calls as a
// component records its own key first, which is not the route's; a render
// of a route without a view records none.
func TestTableViewOfTheRoute(t *testing.T) {
	withFakeResources(t)
	withViewFile(t)
	t.Cleanup(SwitchDev(true))
	record := func(rc *Context, region context.Context) {
		t.Helper()
		err := InRegion(region, func() error {
			if err := RecordView(region, "x.Home", nil); err != nil {
				return err
			}
			return RecordView(region, "x.Index", []any{"3"})
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	rc, _, region := viewRender(t)
	record(rc, region)
	if got := rc.SignalTable(); !strings.Contains(got, CommentEscaper.Replace(indexModule)) {
		t.Errorf("the route's view: %s", got)
	}
	rc, _, region = viewRender(t)
	rc.RouteView = ""
	record(rc, region)
	if got := rc.SignalTable(); got != "" {
		t.Errorf("a route without a view: %s", got)
	}
}
