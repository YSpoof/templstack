package handlertest_test

import (
	"bytes"
	"testing"

	"github.com/yspoof/templstack/internal/routes/handlertest/testdata/barefeed"
	"github.com/yspoof/templstack/internal/routes/handlertest/testdata/barefeed/feed"
)

// bareFeedRoot is a tree whose directory feed has a layout marked bare,
// with pages that write XML.
const bareFeedRoot = "testdata/barefeed"

// TestBareFeedTreeIsCurrent keeps the route handler of bareFeedRoot equal
// to what the generator writes for it (UPDATE_GOLDEN=1 rewrites it): the
// pages under feed's bare layout are wrapped in that layout alone, never
// in the framework's default document (ui.Document).
func TestBareFeedTreeIsCurrent(t *testing.T) {
	if bytes.Contains(currentHandler(t, bareFeedRoot), []byte(".Document(")) {
		t.Errorf("the handler of %s places a page in the default document", bareFeedRoot)
	}
}

// A page under a bare layout that writes XML: the answer is the page's
// own bytes, with no document of the framework around them, but the
// Content-Type stays text/html (ui answers every page as HTML: a
// limitation, a page cannot choose its type). In the default mode the
// page region's comments stand around the XML, so its first bytes are a
// comment before the XML declaration, which an XML parser refuses;
// csr=false writes the page's bytes alone.
func TestBareLayoutXMLPage(t *testing.T) {
	h := barefeed.Handler()
	for _, c := range []struct {
		path    string
		regions string
	}{
		{"/feed", "[" + feed.RSS + "]"},
		{"/feed/plain", feed.RSS},
	} {
		rec := request(h, "GET", c.path)
		body := rec.Body.String()
		if rec.Code != 200 {
			t.Fatalf("GET %s: %d\n%s", c.path, rec.Code, body)
		}
		if got := rec.Header().Get("Content-Type"); got != "text/html; charset=utf-8" {
			t.Errorf("GET %s: Content-Type %q", c.path, got)
		}
		if got := regions(body); got != c.regions {
			t.Errorf("GET %s:\n%s\nwant\n%s", c.path, got, c.regions)
		}
	}
}
