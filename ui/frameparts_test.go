package ui

import (
	"context"
	"encoding/json/v2"
	"html"
	"io"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

var partsPattern = regexp.MustCompile(`data-templstack-frameparts="([^"]*)"`)

// partsOf returns the frame's parts a page announces, nil for none.
func partsOf(t *testing.T, page string) [][2]string {
	t.Helper()
	m := partsPattern.FindStringSubmatch(page)
	if m == nil {
		return nil
	}
	var parts [][2]string
	if err := json.Unmarshal([]byte(html.UnescapeString(m[1])), &parts); err != nil {
		t.Fatal(err)
	}
	return parts
}

// Scenario "Development names the part of the frame that differs": a
// development render announces the frame's parts, labelled by marker; two
// renders whose layout shows a State of other values differ first at its
// text; a production render announces none.
func TestFrameParts(t *testing.T) {
	layout := func(value string) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			pos := rx.State(ctx, value)
			io.WriteString(w, "<nav>a</nav>")
			return ref.TextRef("0000000a.5", pos.Get(), pos).Render(ctx, w)
		})
	}
	setDev(t, true)
	one, two := partsOf(t, liveStatePage(t, "v1", layout("3"), regionPage(0, ""))), partsOf(t, liveStatePage(t, "v1", layout("7"), regionPage(0, "")))
	if len(one) < 3 || len(one) != len(two) {
		t.Fatalf("parts %v %v", one, two)
	}
	first := ""
	for i := range one {
		if one[i] != two[i] {
			first = one[i][0]
			break
		}
	}
	if first != "ts$ 0000000a.5" {
		t.Errorf("first part that differs %q in %v", first, one)
	}
	setDev(t, false)
	if parts := partsOf(t, liveStatePage(t, "v1", layout("3"), regionPage(0, ""))); parts != nil {
		t.Errorf("a production render announces parts: %v", parts)
	}
}

// Content names × the frame: two pages of one build whose regions differ
// carry the same content names on the script element, last, and the same
// frame digest; in development mode the same frame parts. A production
// page carries neither the parts attribute nor any of the parts' digests.
func TestFramePartsWithContentNames(t *testing.T) {
	layout := liveForms["text"]("3", "x")
	var digests []string
	for _, dev := range []bool{true, false} {
		setDev(t, dev)
		one, two := liveStatePage(t, "v1", layout, regionPage(0, "<p>one</p>")), liveStatePage(t, "v1", layout, regionPage(1, "<p>two</p>"))
		for _, page := range []string{one, two} {
			if !strings.Contains(page, contentAttributes()+`></script>`) {
				t.Errorf("development %v: no content names last on the script element: %s", dev, page)
			}
		}
		if frameOf(one) == "" || frameOf(one) != frameOf(two) {
			t.Errorf("development %v: frames %q %q", dev, frameOf(one), frameOf(two))
		}
		a, b := partsOf(t, one), partsOf(t, two)
		if !dev {
			if strings.Contains(one, "data-templstack-frameparts") {
				t.Errorf("a production page announces parts: %s", one)
			}
			for _, d := range digests {
				if strings.Contains(one, d) {
					t.Errorf("a production page holds the part digest %s", d)
				}
			}
			continue
		}
		if len(a) < 3 || !slices.Equal(a, b) {
			t.Errorf("development parts %v %v", a, b)
		}
		for _, part := range a {
			digests = append(digests, part[1])
		}
	}
}
