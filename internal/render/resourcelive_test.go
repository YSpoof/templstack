package render

import (
	"strings"
	"testing"

	"encoding/json/jsontext"
)

// Member l holds the generation of each live resource with a consumer read
// that did not stop, the first one kept, in the order of the reads; a
// resource read by no consumer, or only by stopped reads, has none, and the
// frame's entries never hold it.
func TestLiveGenMember(t *testing.T) {
	rc := tableRender(t)
	rc.KeepLiveGen("other", 3)
	rc.KeepLiveGen("posts.list", 7)
	rc.KeepLiveGen("posts.list", 8) // read after the first run: ignored
	rc.KeepLiveGen("stopped", 9)
	readRows(rc)
	consumeRows(rc)
	rc.KeepResource(ResourceRead{Name: "stopped", Args: jsontext.Value(`[]`), Stop: "stopped"})
	rc.ConsumeResource("stopped", jsontext.Value(`[]`))
	if gen, ok := rc.LiveGen("posts.list"); !ok || gen != 7 {
		t.Errorf("LiveGen %d %v", gen, ok)
	}
	table := rc.SignalTable()
	if !strings.HasSuffix(table, `,"l":[["posts.list",7]]}-->`) {
		t.Errorf("table %s", table)
	}
	if gen, ok := TableLive(table, "", "posts.list"); !ok || gen != 7 {
		t.Errorf("read back %d %v", gen, ok)
	}
	if _, ok := TableLive(table, "", "other"); ok {
		t.Error("a read no consumer made has a generation")
	}
	if strings.Contains(rc.FrameTable(), "7") {
		t.Errorf("frame %q", rc.FrameTable())
	}
}

// A render without a live read writes no member l.
func TestLiveGenMemberNone(t *testing.T) {
	rc := tableRender(t)
	readRows(rc)
	consumeRows(rc)
	if table := rc.SignalTable(); strings.Contains(table, `"l"`) {
		t.Errorf("table %s", table)
	}
}
