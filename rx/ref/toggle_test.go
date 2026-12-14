package ref

import (
	"context"
	"log/slog"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

// refusedRuns counts the runs of TestStyleRefLogsRefusedValueOnce.
var refusedRuns atomic.Int64

// A refused style value is logged once per property and reference for the
// whole process, however many renders write it, so a client that sends
// such values cannot fill the log. The properties are this test's own.
func TestStyleRefLogsRefusedValueOnce(t *testing.T) {
	var log strings.Builder
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	// A second run of the test (-count=2) takes properties of its own.
	run := strconv.Itoa(int(refusedRuns.Add(1)))
	a, b := "--refused-once-a"+run, "--refused-once-b"+run
	for range 3 { // three renders
		StyleRef(context.Background(), "", Prop(a, "", "url(x)"), Prop(b, "", "url(y)"))
	}
	for _, name := range []string{a, b} {
		if n := strings.Count(log.String(), "property="+name); n != 1 {
			t.Errorf("%s logged %d times: %s", name, n, log.String())
		}
	}
}
