package ui

import (
	"slices"
	"strings"
	"testing"
)

// RegisterUses records the tables of other packages by the entry of the
// block that uses them, and refuses, at start-up, a table whose source is
// not the one the file was generated against, or one not registered.
func TestRegisterUses(t *testing.T) {
	registerScript("05e50001", `[[() => "kit", []]]`)
	registerUses("05e50002", map[int][]string{3: {"05e50001"}}, map[string]string{"05e50001": tableFingerprint(`[[() => "kit", []]]`)})
	if got := scriptUses("05e50002.3"); !slices.Equal(got, []string{"05e50001"}) {
		t.Errorf("uses of the block 05e50002.3: %v", got)
	}
	if got := scriptUses("05e50002.2"); got != nil {
		t.Errorf("uses of the entry 05e50002.2, no block's: %v", got)
	}
	for name, fingerprints := range map[string]map[string]string{
		"changed": {"05e50001": tableFingerprint(`[[() => "kit as it was", []]]`)},
		"missing": {"05e50009": "00000000"},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				msg, _ := recover().(string)
				if !strings.Contains(msg, "ui/gen: RegisterUses: the blocks and views of ") || !strings.Contains(msg, "generate both packages in one run (templstack generate ./...)") {
					t.Errorf("panic %q", msg)
				}
			}()
			registerUses("05e50003", nil, fingerprints)
		})
	}
}

// RegisterUses refuses, at start-up, a component of another package whose
// browser forms have another fingerprint than the one the file copied, or
// that registers none; a component whose forms are as copied passes, and so
// does a change of a component the file did not copy.
func TestRegisterUsesForms(t *testing.T) {
	registerForms(map[string]string{"example.com/kit.Badge": "0000000b", "example.com/kit.Row": "0000000a"})
	registerUses("05e50004", nil, map[string]string{"example.com/kit.Badge": "0000000b"})
	for name, fingerprints := range map[string]map[string]string{
		"changed": {"example.com/kit.Row": "000000ff"},
		"missing": {"example.com/kit.Gone": "0000000c"},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				msg, _ := recover().(string)
				if !strings.Contains(msg, "ui/gen: RegisterUses: the blocks and views of ") || !strings.Contains(msg, "against example.com/kit.") ||
					!strings.Contains(msg, "generate both packages in one run (templstack generate ./...)") {
					t.Errorf("panic %q", msg)
				}
			}()
			registerUses("05e50005", nil, fingerprints)
		})
	}
}
