package render

import "testing"

func TestSwitchDev(t *testing.T) {
	start := Dev
	restore := SwitchDev(!start)
	if Dev == start {
		t.Fatal("not switched")
	}
	restore()
	if Dev != start {
		t.Fatal("not restored")
	}
}
