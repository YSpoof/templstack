package ui

import (
	"encoding/json/jsontext"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

// The procedures of these tests, with names unique in the package's tests.
var (
	policyDefault = NewProc1("uiPolicyTest.default", func(cx *Cx, n int) int { return n })
	policyOverlap = NewProc1("uiPolicyTest.overlap", func(cx *Cx, n int) int { return n }, Overlap)
	policyDrop    = NewProc1("uiPolicyTest.drop", func(cx *Cx, n int) int { return n }, Drop)
	policyLatest  = NewProc0("uiPolicyTest.latest", func(cx *Cx) int { return 0 }, Latest)
	policyQueue   = NewProc2("uiPolicyTest.queue", func(cx *Cx, a, b int) int { return a + b }, Queue)

	// uiPolicyTest.both holds two calls inside its function until both
	// have arrived.
	policyArrived sync.WaitGroup
	policyBoth    = NewProc0("uiPolicyTest.both", func(cx *Cx) int {
		policyArrived.Done()
		policyArrived.Wait()
		return 1
	}, Drop)
)

// Scenarios "Declared with a policy", "Declared without a policy",
// "Default policy" and "Drop policy": the payload entry is the name alone
// for the default and [name, policy] otherwise.
func TestPolicyInPayload(t *testing.T) {
	for _, c := range []struct {
		proc any
		want string
	}{
		{policyDefault, `["uiPolicyTest.default"]`},
		{policyOverlap, `["uiPolicyTest.overlap"]`},
		{policyDrop, `[["uiPolicyTest.drop","drop"]]`},
		{policyLatest, `[["uiPolicyTest.latest","latest"]]`},
		{policyQueue, `[["uiPolicyTest.queue","queue"]]`},
	} {
		got, err := render.Payload([]any{c.proc})
		if err != nil {
			t.Fatal(err)
		}
		if got != c.want {
			t.Errorf("payload %s, want %s", got, c.want)
		}
	}
}

// Scenario "Two policies", and a value outside the four.
func TestPolicyRefused(t *testing.T) {
	for _, c := range []struct {
		name   string
		policy []ProcOption
		want   string
	}{
		{"uiPolicyTest.two", []ProcOption{Drop, Queue}, "2 policies"},
		{"uiPolicyTest.unknown", []ProcOption{CallPolicy(9)}, "unknown policy 9"},
		{"uiPolicyTest.negative", []ProcOption{CallPolicy(-1)}, "unknown policy -1"},
	} {
		message := func() (message string) {
			defer func() { message, _ = recover().(string) }()
			NewProc0(c.name, func(cx *Cx) int { return 0 }, c.policy...)
			return ""
		}()
		if !strings.Contains(message, c.name) || !strings.Contains(message, c.want) {
			t.Errorf("%s: panic %q", c.name, message)
		}
		if lookupProc(c.name) != nil {
			t.Errorf("%s: registered despite the panic", c.name)
		}
	}
}

// Scenario "Two calls of a dropping procedure": the server serves both.
func TestPolicyNotEnforcedByTheServer(t *testing.T) {
	policyArrived.Add(2)
	codes := make(chan int, 2)
	for range 2 {
		go func() { codes <- postCall("uiPolicyTest.both", `[]`, nil).Code }()
	}
	for range 2 {
		if code := <-codes; code != http.StatusOK {
			t.Errorf("status %d", code)
		}
	}
}

// proceduresTable is browser/testdata/procedures.json, every key: an
// unknown one fails the decoding.
type proceduresTable struct {
	Policies    []sharedCase `json:"policies"`
	EventNames  []sharedCase `json:"eventNames"`
	EventLimits struct {
		NameBytes   int `json:"nameBytes"`
		Events      int `json:"events"`
		DetailBytes int `json:"detailBytes"`
		HeaderBytes int `json:"headerBytes"`
	} `json:"eventLimits"`
	StreamLimits struct {
		FrameBytes int `json:"frameBytes"`
	} `json:"streamLimits"`
	StreamFrames []string `json:"streamFrames"`
	// TimeLimits are the time limits' wire values (timelimit_test.go).
	TimeLimits struct {
		NoLimit int64 `json:"noLimit"`
		Values  []struct {
			Value any  `json:"value"`
			Valid bool `json:"valid"`
		} `json:"values"`
		Entries []struct {
			Value []any `json:"value"`
			Valid bool  `json:"valid"`
		} `json:"entries"`
	} `json:"timeLimits"`
	RestartEntries []struct {
		Value []any `json:"value"`
		Valid bool  `json:"valid"`
	} `json:"restartEntries"`
	SingleFlight struct {
		MaxRiders       int `json:"maxRiders"`
		MaxResourceSets int `json:"maxResourceSets"`
		Entries         []struct {
			Value []any `json:"value"`
			Valid bool  `json:"valid"`
		} `json:"entries"`
		// LiveRiders are answers of a mutation with riders, and whether the
		// browser takes their member "live" (resourceridelive_test.go).
		LiveRiders []struct {
			Value jsontext.Value `json:"value"`
			Valid bool           `json:"valid"`
		} `json:"liveRiders"`
	} `json:"singleFlight"`
}

func readProcedures(t *testing.T) proceduresTable {
	t.Helper()
	var table proceduresTable
	readShared(t, "procedures.json", &table)
	return table
}

// The wire names are the shared table's valid policies, and no other value
// of the table names a policy.
func TestSharedPolicies(t *testing.T) {
	table := readProcedures(t)
	valid := map[string]bool{}
	for _, c := range table.Policies {
		if c.Valid {
			valid[c.Value] = true
		}
	}
	names := slices.Sorted(maps.Values(policyNames))
	if got := slices.Sorted(maps.Keys(valid)); !slices.Equal(got, names) {
		t.Errorf("valid policies of the table %v, the server's %v", got, names)
	}
	if len(table.Policies) < 10 {
		t.Errorf("%d cases", len(table.Policies))
	}
}
