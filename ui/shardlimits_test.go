package ui

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

// decodeAllocs returns the allocations of decoding body for the shard name
// and the error the decoding gave.
func decodeAllocs(t *testing.T, name, body string) (float64, error) {
	t.Helper()
	sh := lookupShard(name)
	var err error
	allocs := testing.AllocsPerRun(3, func() {
		_, err = sh.decodeRequest(bytes.NewReader([]byte(body)))
	})
	return allocs, err
}

// A request is refused at the first argument beyond the shard's
// parameters: 500 thousand arguments cost what two do.
func TestShardArgumentsStreamed(t *testing.T) {
	args := func(n int) string {
		return `{"instance":"1","args":[` + strings.Repeat(`"0",`, n-1) + `"0"],"signals":{}}`
	}
	few, err := decodeAllocs(t, "uiShardTest.none", args(2))
	if err == nil || !strings.Contains(err.Error(), "more than 0 arguments") {
		t.Fatalf("two arguments for none: %v", err)
	}
	many, err := decodeAllocs(t, "uiShardTest.none", args(500_000))
	if err == nil || !strings.Contains(err.Error(), "more than 0 arguments") {
		t.Fatalf("500 thousand arguments for none: %v", err)
	}
	t.Logf("allocations: %.0f for two arguments, %.0f for 500 thousand", few, many)
	if many > few+20 || many > 200 {
		t.Errorf("%.0f allocations for 500 thousand arguments, %.0f for two", many, few)
	}
}

// A request is refused at signal entry 4097: 100 thousand entries cost
// what 5000 do.
func TestShardSignalsStreamed(t *testing.T) {
	signals := func(n int) string {
		var b strings.Builder
		b.WriteString(`{"instance":"1","args":[],"signals":{`)
		for i := range n {
			if i > 0 {
				b.WriteByte(',')
			}
			fmt.Fprintf(&b, `"1:%d":["i","0"]`, i)
		}
		b.WriteString(`}}`)
		return b.String()
	}
	few, err := decodeAllocs(t, "uiShardTest.none", signals(5000))
	if err == nil || !strings.Contains(err.Error(), "more than 4096 signals") {
		t.Fatalf("5000 signals: %v", err)
	}
	many, err := decodeAllocs(t, "uiShardTest.none", signals(100_000))
	if err == nil || !strings.Contains(err.Error(), "more than 4096 signals") {
		t.Fatalf("100 thousand signals: %v", err)
	}
	t.Logf("allocations: %.0f for 5000 signals, %.0f for 100 thousand", few, many)
	if many > few*1.05+50 {
		t.Errorf("%.0f allocations for 100 thousand signals, %.0f for 5000", many, few)
	}
	if _, err := lookupShard("uiShardTest.none").decodeRequest(strings.NewReader(signals(maxScopedSignals))); err != nil {
		t.Errorf("%d signals: %v", maxScopedSignals, err)
	}
}

// A signal argument is read element by element and refused at its fourth:
// 500 thousand elements cost what five do.
func TestShardSignalArgumentStreamed(t *testing.T) {
	arg := func(n int) string {
		return `{"instance":"1","args":[[0,"t","go"` + strings.Repeat(`,0`, n-3) + `],"10"],"signals":{}}`
	}
	few, err := decodeAllocs(t, "uiShardTest.signal", arg(5))
	if err == nil || !strings.Contains(err.Error(), "the end of [id, TYPE, value]") {
		t.Fatalf("five elements: %v", err)
	}
	many, err := decodeAllocs(t, "uiShardTest.signal", arg(500_000))
	if err == nil || !strings.Contains(err.Error(), "the end of [id, TYPE, value]") {
		t.Fatalf("500 thousand elements: %v", err)
	}
	t.Logf("allocations: %.0f for five elements, %.0f for 500 thousand", few, many)
	if many > few+20 || many > 200 {
		t.Errorf("%.0f allocations for 500 thousand elements, %.0f for five", many, few)
	}
}

// An error names the client's instance with at most 40 characters of it.
func TestShardErrorBoundsInstance(t *testing.T) {
	instance := strings.Repeat("999999.", 7) + "999999"
	body := `{"instance":"` + instance + `","args":[],"signals":{"1:0":["i","0"]}}`
	_, err := lookupShard("uiShardTest.none").decodeRequest(strings.NewReader(body))
	if err == nil || strings.Contains(err.Error(), instance) {
		t.Errorf("error %v, want one without the whole instance %s", err, instance)
	}
}
