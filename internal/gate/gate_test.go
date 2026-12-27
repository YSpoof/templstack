package gate

// The gate measurement, today's side: what a navigation in place costs in
// bytes and in server time, and, beside it, what the page's data alone costs.
// The report runs only when asked, under the project's capped script:
//
//	TEMPLSTACK_GATE=1 PKGS=./internal/gate/... CAP_TIMEOUT=2400 \
//		nice -n 19 ionice -c3 scripts/test.sh -run TestGateReport -v -count=1
//
// The benchmarks run with -bench, as the perf package's.

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"testing"
	"text/tabwriter"

	"github.com/yspoof/templstack/ui/uitest"
)

// benchRuns is how many times the report runs each benchmark; it keeps the
// fastest, the run least disturbed by the machine's other work.
const benchRuns = 5

// BenchmarkNavigate answers the navigation in place of each subject's page.
func BenchmarkNavigate(b *testing.B) {
	h := Handler()
	for _, s := range subjects {
		b.Run(s.name, serveBench(h, requestsOf(b, h, s).navigation))
	}
}

// BenchmarkResource answers the resource call of each subject alone: the
// lower bound of any answer that carries the page's data.
func BenchmarkResource(b *testing.B) {
	h := Handler()
	for _, s := range subjects {
		b.Run(s.name, serveBench(h, requestsOf(b, h, s).resource))
	}
}

// BenchmarkData answers the page data request of each subject.
func BenchmarkData(b *testing.B) {
	h := Handler()
	for _, s := range subjects {
		b.Run(s.name, serveBench(h, requestsOf(b, h, s).data))
	}
}

// BenchmarkViewNavigate answers the navigation the browser renders of
// each subject's page: the reads, then the layouts around an empty region
// with the results, the frame digest compared (ui/viewnav.go).
func BenchmarkViewNavigate(b *testing.B) {
	h := Handler()
	for _, s := range subjects {
		q := requestsOf(b, h, s)
		viewAnswerOf(b, h, q.view)
		b.Run(s.name, serveBench(h, q.view))
	}
}

// BenchmarkFrame answers the navigation in place of framePath: the layouts
// around a region that is all but empty, the stand-in for what a frame check
// would add to a data request.
func BenchmarkFrame(b *testing.B) {
	h := Handler()
	serveBench(h, frameRequest(b, h))(b)
}

// TestSmoke checks that the pages answer and the list has its rows.
func TestSmoke(t *testing.T) {
	h := Handler()
	c := uitest.New(t, h)
	for _, path := range []string{"/", "/rows/7", "/item/7", "/small"} {
		if a := c.Get(path); a.Status != http.StatusOK {
			t.Errorf("GET %s: status %d", path, a.Status)
		}
	}
	if got := strings.Count(c.Get("/rows/7").Body, `data-templstack-key="`); got != 7 {
		t.Errorf("/rows/7: %d keyed rows, want 7", got)
	}
	for _, s := range subjects {
		q := requestsOf(t, h, s)
		p := split(t, answerOf(t, h, q.navigation))
		if len(p.embedded) == 0 || p.head == 0 || p.frame <= 0 || p.region <= 0 {
			t.Errorf("%s: odd parts %+v", s.name, p)
		}
		if !strings.HasPrefix(string(answerOf(t, h, q.data)), "[[") {
			t.Errorf("%s: the data answer is not a list of items", s.name)
		}
		// The frame document's head region carries the separator of its two
		// parts (ui/pagehead.go placeHead): <!--ts^ TOKEN page-->.
		const separator = len("<!--ts^ ") + 26 + len(" page-->")
		if v := split(t, viewAnswerOf(t, h, q.view)); !bytes.Equal(v.embedded, p.embedded) || v.frame != p.frame || v.head != p.head+separator {
			t.Errorf("%s: the view answer %+v, the navigation's %+v", s.name, v, p)
		}
	}
}

// TestHasView fails when a gate page stops qualifying for a view: the
// measurement would then compare pages no view could render.
func TestHasView(t *testing.T) {
	c := uitest.New(t, Handler())
	for _, pattern := range []string{"/", "/{$}", "/rows/{n}", "/item/{id}", "/small"} {
		if !c.HasView(pattern) {
			t.Errorf("%s has no view: templstack generate -explain internal/gate says why", pattern)
		}
	}
}

// measured is what the report knows of a subject.
type measured struct {
	subject
	document, navigation, embedded, data, view size
	parts                                      parts
	nav, res, dat, vnav                        cpu
}

// TestGateReport prints the table of the gate measurement.
func TestGateReport(t *testing.T) {
	if os.Getenv("TEMPLSTACK_GATE") == "" {
		t.Skip("set TEMPLSTACK_GATE=1 to measure")
	}
	h := Handler()
	var all []measured
	var navRequest request
	for _, s := range subjects {
		q := requestsOf(t, h, s)
		navRequest = q.navigation
		m := measured{subject: s}
		m.document = sizeOf(answerOf(t, h, q.document))
		nav := answerOf(t, h, q.navigation)
		m.navigation = sizeOf(nav)
		m.parts = split(t, nav)
		m.embedded = sizeOf(m.parts.embedded)
		m.data = sizeOf(answerOf(t, h, q.data))
		m.view = sizeOf(viewAnswerOf(t, h, q.view))
		m.nav = best(t, benchRuns, serveBench(h, q.navigation))
		m.res = best(t, benchRuns, serveBench(h, q.resource))
		m.dat = best(t, benchRuns, serveBench(h, q.data))
		m.vnav = best(t, benchRuns, serveBench(h, q.view))
		all = append(all, m)
	}
	frame := best(t, benchRuns, serveBench(h, frameRequest(t, h)))
	t.Log("\n" + report(navRequest, frame, all))
}

// report writes the table: a column per subject, a line per measure. frame
// is the navigation of framePath, added to the data request as the estimate
// of a data request that also checks the frame.
func report(nav request, frame cpu, all []measured) string {
	var b strings.Builder
	fmt.Fprintf(&b, "navigation request: GET %s, headers:\n", nav.r.URL.RequestURI())
	keys := make([]string, 0, len(nav.r.Header))
	for k := range nav.r.Header {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&b, "  %s: %s\n", k, strings.Join(nav.r.Header[k], ", "))
	}
	b.WriteString("bytes raw / gzip level 6; cpu: best of the runs, ns/op, allocs/op\n")
	tw := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	line := func(label string, cell func(m measured) string) {
		fmt.Fprint(tw, label)
		for _, m := range all {
			fmt.Fprint(tw, "\t", cell(m))
		}
		fmt.Fprintln(tw)
	}
	pair := func(s size) string { return cell(s.raw, s.gz) }
	ratio := func(a, b int64) string { return fmt.Sprintf("%.2f", float64(a)/float64(b)) }
	line("", func(m measured) string { return m.name })
	line("document", func(m measured) string { return pair(m.document) })
	line("navigation", func(m measured) string { return pair(m.navigation) })
	line("  head / frame / region / table (raw)", func(m measured) string {
		p := m.parts
		return fmt.Sprintf("%d / %d / %d / %d", p.head, p.frame, p.region, p.table)
	})
	line("embedded data (table r)", func(m measured) string { return pair(m.embedded) })
	line("data answer", func(m measured) string { return pair(m.data) })
	line("view answer (frame document + results)", func(m measured) string { return pair(m.view) })
	line("navigation gz : embedded data gz", func(m measured) string { return ratio(int64(m.navigation.gz), int64(m.embedded.gz)) })
	line("navigation gz : data answer gz", func(m measured) string { return ratio(int64(m.navigation.gz), int64(m.data.gz)) })
	line("navigation gz : view answer gz", func(m measured) string { return ratio(int64(m.navigation.gz), int64(m.view.gz)) })
	line("navigation ns/op", func(m measured) string { return fmt.Sprint(m.nav.ns) })
	line("resource endpoint ns/op", func(m measured) string { return fmt.Sprint(m.res.ns) })
	line("data answer ns/op", func(m measured) string { return fmt.Sprint(m.dat.ns) })
	line("data + frame check (estimate) ns/op", func(m measured) string { return fmt.Sprint(m.dat.ns + frame.ns) })
	line("view answer ns/op", func(m measured) string { return fmt.Sprint(m.vnav.ns) })
	line("navigation ns : resource ns", func(m measured) string { return ratio(m.nav.ns, m.res.ns) })
	line("navigation ns : data answer ns", func(m measured) string { return ratio(m.nav.ns, m.dat.ns) })
	line("navigation ns : data + frame check ns", func(m measured) string { return ratio(m.nav.ns, m.dat.ns+frame.ns) })
	line("navigation ns : view answer ns", func(m measured) string { return ratio(m.nav.ns, m.vnav.ns) })
	line("navigation allocs / bytes", func(m measured) string { return cell(int(m.nav.allocs), int(m.nav.bytes)) })
	line("resource allocs / bytes", func(m measured) string { return cell(int(m.res.allocs), int(m.res.bytes)) })
	line("data answer allocs / bytes", func(m measured) string { return cell(int(m.dat.allocs), int(m.dat.bytes)) })
	line("view answer allocs / bytes", func(m measured) string { return cell(int(m.vnav.allocs), int(m.vnav.bytes)) })
	tw.Flush()
	fmt.Fprintf(&b, "frame check estimate: navigation in place of %s (layouts around a heading), %d ns/op, %d allocs, added to the data answer\n", framePath, frame.ns, frame.allocs)
	return b.String()
}

// TestByteGate holds the one gate of the README that bytes decide, on every
// run: on /rows/500 the page data answer is at least twice as small in gzip
// as the answer of the navigation in place, and the answer of a navigation
// the browser renders is smaller than it. The bytes are the same on every
// machine; the gates of time are read from TestGateReport.
func TestByteGate(t *testing.T) {
	h := Handler()
	for _, s := range subjects {
		if s.name != "rows500" {
			continue
		}
		q := requestsOf(t, h, s)
		navigation := sizeOf(answerOf(t, h, q.navigation))
		data := sizeOf(answerOf(t, h, q.data))
		view := sizeOf(viewAnswerOf(t, h, q.view))
		if data.gz == 0 || 2*data.gz > navigation.gz {
			t.Errorf("%s: the data answer is %d bytes in gzip, the navigation answer %d: want at most half", s.path, data.gz, navigation.gz)
		}
		if view.gz == 0 || view.gz >= navigation.gz {
			t.Errorf("%s: the view answer is %d bytes in gzip, the navigation answer %d: want fewer", s.path, view.gz, navigation.gz)
		}
		return
	}
	t.Fatal("no subject rows500")
}
