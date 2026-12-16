package render

import (
	"encoding/json/v2"
	"os"
	"testing"
)

// The rules and limits the server shares with the browser's runtime, checked
// against the tables both sides read: browser/testdata/names.json and
// limits.json (the browser side: browser/test/shared.test.mjs).

// sharedCase is one case: the value and whether the rule accepts it, on
// both sides.
type sharedCase struct {
	Value string `json:"value"`
	Valid bool   `json:"valid"`
}

// sharedNames holds every key of names.json: an unknown key fails the
// decoding, so a key one side ignores is noticed. boundAttributes is checked
// in ui/shared_test.go, where the rule's package can be reached.
type sharedNames struct {
	ClassNames      []sharedCase `json:"classNames"`
	StyleProperties []sharedCase `json:"styleProperties"`
	StyleValues     []sharedCase `json:"styleValues"`
	EventNames      []sharedCase `json:"eventNames"`
	URLAttributes   []sharedCase `json:"urlAttributes"`
	URLSchemes      []sharedCase `json:"urlSchemes"`
	SafeURLs        []sharedCase `json:"safeUrls"`
	BoundAttributes []sharedCase `json:"boundAttributes"`
	// Checked here: fieldNames, intTexts, floatTexts. In ui/shared_test.go:
	// references, signalIdentities, shardInstances, inScope, pagePatterns.
	FieldNames       []sharedCase `json:"fieldNames"`
	References       []sharedCase `json:"references"`
	SignalIdentities []sharedCase `json:"signalIdentities"`
	ShardInstances   []sharedCase `json:"shardInstances"`
	InScope          []sharedCase `json:"inScope"`
	PagePatterns     []sharedCase `json:"pagePatterns"`
	IntTexts         []sharedCase `json:"intTexts"`
	FloatTexts       []sharedCase `json:"floatTexts"`
	StateKeys        []sharedCase `json:"stateKeys"`
	KeepNames        []sharedCase `json:"keepNames"`
	StoredKeys       []sharedCase `json:"storedKeys"`
	StaticStyles     []sharedCase `json:"staticStyles"`
}

type sharedLimits struct {
	BodyBytes        int `json:"bodyBytes"`
	ElementsPerValue int `json:"elementsPerValue"`
	SignalsPerScope  int `json:"signalsPerScope"`
	ValueDepth       int `json:"valueDepth"`
	FieldsPerStruct  int `json:"fieldsPerStruct"`
	DescriptorBytes  int `json:"descriptorBytes"`
	QueryValueBytes  int `json:"queryValueBytes"`
	StoredBytes      int `json:"storedBytes"`
	// The browser's alone (browser/snapshot.js): read by its test.
	SnapshotBytes   int `json:"snapshotBytes"`
	SnapshotEntries int `json:"snapshotEntries"`
}

func readShared(t *testing.T, name string, into any) {
	t.Helper()
	data, err := os.ReadFile("../../browser/testdata/" + name)
	if err != nil {
		t.Fatalf("the shared table is missing: %v", err)
	}
	if err := json.Unmarshal(data, into, json.RejectUnknownMembers(true)); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

func TestSharedNames(t *testing.T) {
	var names sharedNames
	readShared(t, "names.json", &names)
	for _, rule := range []struct {
		name  string
		cases []sharedCase
		valid func(string) bool
	}{
		{"classNames", names.ClassNames, ValidClassName},
		{"styleProperties", names.StyleProperties, ValidProperty},
		{"styleValues", names.StyleValues, ValidStyleValue},
		{"eventNames", names.EventNames, ValidEventName},
		{"urlAttributes", names.URLAttributes, URLAttr},
		{"urlSchemes", names.URLSchemes, func(scheme string) bool { return SafeURL(scheme + ":x") }},
		{"safeUrls", names.SafeURLs, SafeURL},
		{"keepNames", names.KeepNames, KeepName},
		// A field name inside a struct descriptor.
		{"fieldNames", names.FieldNames, func(name string) bool {
			_, rest, err := parseDescriptor("{"+name+":i}", 0)
			return err == nil && rest == ""
		}},
		{"intTexts", names.IntTexts, func(s string) bool { _, err := parseInt(s, 64); return err == nil }},
		{"floatTexts", names.FloatTexts, func(s string) bool { _, err := parseFloat(s); return err == nil }},
		{"stateKeys", names.StateKeys, ValidStateKey},
		{"storedKeys", names.StoredKeys, ValidStorageKey},
		// A style attribute in the server's form, which the server writes
		// from the static part as it is and the runtime parses.
		{"staticStyles", names.StaticStyles, func(s string) bool { css, bad := StaticDeclarations(s); return bad == "" && css == s }},
	} {
		if len(rule.cases) < 10 {
			t.Errorf("%s: %d cases", rule.name, len(rule.cases))
		}
		for _, c := range rule.cases {
			if got := rule.valid(c.Value); got != c.Valid {
				t.Errorf("%s %q: server says %v, the table %v", rule.name, c.Value, got, c.Valid)
			}
		}
	}
}

func TestSharedLimits(t *testing.T) {
	var limits sharedLimits
	readShared(t, "limits.json", &limits)
	for _, c := range []struct {
		name        string
		got, wanted int
	}{
		{"elementsPerValue", maxValueElements, limits.ElementsPerValue},
		{"signalsPerScope", MaxScopedSignals, limits.SignalsPerScope},
		{"valueDepth", maxValueDepth, limits.ValueDepth},
		{"fieldsPerStruct", maxStructFields, limits.FieldsPerStruct},
		{"descriptorBytes", maxDescriptorLength, limits.DescriptorBytes},
		{"queryValueBytes", QueryValueBytes, limits.QueryValueBytes},
		{"storedBytes", StoredBytes, limits.StoredBytes},
	} {
		if c.got != c.wanted {
			t.Errorf("%s: the server has %d, the table %d", c.name, c.got, c.wanted)
		}
	}
}
