package ui

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/rx/ref"
)

// The limits of a request body and of a shard's scope, and the attribute
// names a reactive attribute may have, checked against the tables the
// browser's runtime reads too (browser/testdata/limits.json, names.json).
// Unknown keys fail the decoding, so a key one side ignores is noticed.

func readShared(t *testing.T, name string, into any) {
	t.Helper()
	data, err := os.ReadFile("../browser/testdata/" + name)
	if err != nil {
		t.Fatalf("the shared table is missing: %v", err)
	}
	if err := json.Unmarshal(data, into, json.RejectUnknownMembers(true)); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
}

func TestSharedLimits(t *testing.T) {
	var limits struct {
		BodyBytes        int `json:"bodyBytes"`
		ElementsPerValue int `json:"elementsPerValue"`
		SignalsPerScope  int `json:"signalsPerScope"`
		ValueDepth       int `json:"valueDepth"`
		FieldsPerStruct  int `json:"fieldsPerStruct"`
		DescriptorBytes  int `json:"descriptorBytes"`
		// Checked by internal/render's test.
		QueryValueBytes int `json:"queryValueBytes"`
		StoredBytes     int `json:"storedBytes"`
		// The browser's alone (browser/snapshot.js).
		SnapshotBytes   int `json:"snapshotBytes"`
		SnapshotEntries int `json:"snapshotEntries"`
	}
	readShared(t, "limits.json", &limits)
	if maxBody != limits.BodyBytes {
		t.Errorf("bodyBytes: the server has %d, the table %d", maxBody, limits.BodyBytes)
	}
	if maxScopedSignals != limits.SignalsPerScope {
		t.Errorf("signalsPerScope: the server has %d, the table %d", maxScopedSignals, limits.SignalsPerScope)
	}
}

type sharedCase struct {
	Value string `json:"value"`
	Valid bool   `json:"valid"`
}

// mayBind reports whether ref accepts name for a reactive attribute: it
// panics on a refused one.
func mayBind(name string) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	ref.StaticAttr(name, "x")
	return true
}

func TestSharedBoundAttributes(t *testing.T) {
	var names struct {
		ClassNames       []sharedCase `json:"classNames"`
		StyleProperties  []sharedCase `json:"styleProperties"`
		StyleValues      []sharedCase `json:"styleValues"`
		EventNames       []sharedCase `json:"eventNames"`
		URLAttributes    []sharedCase `json:"urlAttributes"`
		URLSchemes       []sharedCase `json:"urlSchemes"`
		SafeURLs         []sharedCase `json:"safeUrls"`
		BoundAttributes  []sharedCase `json:"boundAttributes"`
		FieldNames       []sharedCase `json:"fieldNames"`
		References       []sharedCase `json:"references"`
		SignalIdentities []sharedCase `json:"signalIdentities"`
		ShardInstances   []sharedCase `json:"shardInstances"`
		InScope          []sharedCase `json:"inScope"`
		PagePatterns     []sharedCase `json:"pagePatterns"`
		IntTexts         []sharedCase `json:"intTexts"`
		FloatTexts       []sharedCase `json:"floatTexts"`
		// Checked by internal/render's test.
		StateKeys    []sharedCase `json:"stateKeys"`
		KeepNames    []sharedCase `json:"keepNames"`    // checked in internal/render
		StoredKeys   []sharedCase `json:"storedKeys"`   // checked in internal/render
		StaticStyles []sharedCase `json:"staticStyles"` // checked in internal/render
	}
	readShared(t, "names.json", &names)
	for _, rule := range []struct {
		name  string
		cases []sharedCase
		valid func(string) bool
	}{
		{"boundAttributes", names.BoundAttributes, mayBind},
		{"references", names.References, validReference},
		// The JSON text of an identity as a payload carries it.
		{"signalIdentities", names.SignalIdentities, func(text string) bool {
			_, err := parseSignalID(jsontext.Value(text))
			return err == nil
		}},
		{"shardInstances", names.ShardInstances, instanceForm.MatchString},
		// "IDENTITY INSTANCE": whether the identity belongs to the scope.
		{"inScope", names.InScope, func(pair string) bool {
			id, instance, _ := strings.Cut(pair, " ")
			parsed, ok := parseScopedID(id)
			return ok && parsed.in(instance)
		}},
		{"pagePatterns", names.PagePatterns, func(p string) bool { return checkPagePattern(p) == nil }},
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

// validReference reports whether ref accepts r as an expression reference:
// it panics naming the reference otherwise.
func validReference(r string) (ok bool) {
	defer func() {
		if p := recover(); p != nil {
			ok = !strings.Contains(fmt.Sprint(p), "is not an expression reference")
		}
	}()
	ref.AttrRef(context.Background(), "title", r, "x")
	return true
}

// Every header and attribute name of the protocol the server's sources
// write (ui and internal/render) is in browser/testdata/protocol.json,
// spelled the same, and so is the kind of the head region's marker
// comments; the browser's test checks its sources against it.
func TestSharedProtocolNames(t *testing.T) {
	var protocol struct {
		Headers    []string `json:"headers"`
		HeadMarker string   `json:"headMarker"`
		// The page region's kind, which the runtime has too (region.js).
		RegionMarker string   `json:"regionMarker"`
		Attributes   []string `json:"attributes"`
		// Checked by TestSharedFailureAnswers.
		Failures []failureRow `json:"failures"`
		// Checked by TestStaleSharedAnswer.
		Stale failureRow `json:"stale"`
		// Checked by TestVisitorSharedAnswer.
		Visitor failureRow `json:"visitor"`
		// Read by the runtime's tests only (browser/transition.js).
		TransitionTypes []string `json:"transitionTypes"`
	}
	readShared(t, "protocol.json", &protocol)
	if headMarker != protocol.HeadMarker {
		t.Errorf("headMarker: the server has %q, the table %q", headMarker, protocol.HeadMarker)
	}
	if regionMarker != protocol.RegionMarker {
		t.Errorf("regionMarker: the server has %q, the table %q", regionMarker, protocol.RegionMarker)
	}
	names := map[string]bool{}
	for _, n := range append(protocol.Headers, protocol.Attributes...) {
		names[n] = true
	}
	pattern := regexp.MustCompile(`(?i)\bx-templstack(-[a-z]+)+|\bdata-templstack(-[a-z]+)*`)
	used := map[string]bool{}
	for _, dir := range []string{".", "../internal/render"} {
		files, err := filepath.Glob(filepath.Join(dir, "*.go"))
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range files {
			if strings.HasSuffix(file, "_test.go") {
				continue
			}
			source, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			for _, name := range pattern.FindAllString(string(source), -1) {
				used[name] = true
			}
		}
	}
	if len(used) < 4 {
		t.Fatalf("found only %v", used)
	}
	for name := range used {
		if !names[name] {
			t.Errorf("%s is not in protocol.json", name)
		}
	}
}
