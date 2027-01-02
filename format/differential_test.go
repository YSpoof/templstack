package format

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/yspoof/templstack/internal/testscale"
)

// perCall is the number of generated cases of each call.
const perCall = 2000

// diffCase is a generated case as browser/test/formatCheck.mjs reads it.
// Lone, "high" or "low", tells the browser side to hold a lone surrogate
// where the text has U+FFFD.
type diffCase struct {
	twinCase
	Lone string `json:"lone,omitzero"`
}

// TestDifferential sends Go's results for generated calls of every twin,
// and the code points Go's case mapping changes, to browser/format.js in
// node (browser/test/formatCheck.mjs), which checks all of them and every
// other code point. FORMAT_SEED chooses another seed; a failure names it.
func TestDifferential(t *testing.T) {
	seed := uint64(1)
	if s := os.Getenv("FORMAT_SEED"); s != "" {
		var err error
		if seed, err = strconv.ParseUint(s, 10, 64); err != nil {
			t.Fatal(err)
		}
	}
	r := rand.New(rand.NewPCG(seed, seed))
	var cases []diffCase
	for _, name := range sortedCalls() {
		gen, ok := generators[name]
		if !ok {
			t.Fatalf("no generator for %s", name)
		}
		for range perCall {
			c := diffCase{twinCase: twinCase{Call: name, Args: gen(r)}}
			got, err := result(c.twinCase)
			if err != nil {
				t.Fatalf("seed %d: %s%q: %v", seed, name, c.Args, err)
			}
			c.Want = got
			if strings.Contains(strings.Join(c.Args, ""), "�") {
				c.Lone = []string{"", "high", "low"}[r.IntN(3)]
			}
			cases = append(cases, c)
		}
	}
	plan, err := json.Marshal(map[string]any{"cases": cases, "caseChanges": caseChanges()})
	if err != nil {
		t.Fatal(err)
	}
	lines := runCheck(t, plan)
	var summary struct {
		Checked    int `json:"checked"`
		Mismatches int `json:"mismatches"`
	}
	if err := json.Unmarshal([]byte(lines[len(lines)-1]), &summary); err != nil {
		t.Fatalf("summary %q: %v", lines[len(lines)-1], err)
	}
	for _, line := range lines[:len(lines)-1] {
		t.Errorf("seed %d: %s", seed, line)
	}
	if summary.Mismatches > 0 || summary.Checked < len(cases)+0x10F800 {
		t.Errorf("seed %d: %d mismatches in %d checks of %d cases and every code point", seed, summary.Mismatches, summary.Checked, len(cases))
	}
}

// runCheck runs formatCheck.mjs on the plan and returns its output lines.
// Node is required: the test never skips.
func runCheck(t *testing.T, plan []byte) []string {
	t.Helper()
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatalf("node is not installed or not on PATH; the differential needs it and never skips: %v", err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), testscale.Limit(120*time.Second))
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "../browser/test/formatCheck.mjs")
	cmd.Stdin = bytes.NewReader(plan)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.WaitDelay = 5 * time.Second
	if err := cmd.Run(); err != nil {
		t.Fatalf("node: %v\n%.4000s", err, stderr.String())
	}
	var lines []string
	for line := range strings.Lines(stdout.String()) {
		// A JavaScript result may hold a lone surrogate: show it as U+FFFD.
		var v jsontext.Value
		if err := json.Unmarshal([]byte(line), &v, jsontext.AllowInvalidUTF8(true)); err != nil {
			t.Fatalf("node output %.200q: %v", line, err)
		}
		lines = append(lines, strings.TrimSpace(line))
	}
	if len(lines) == 0 {
		t.Fatalf("node wrote nothing\n%.4000s", stderr.String())
	}
	return lines
}

func sortedCalls() []string { return slices.Sorted(maps.Keys(calls)) }

// generators give random arguments of each call, as text, mixing boundary
// values in.
var generators = map[string]func(r *rand.Rand) args{
	"date": func(r *rand.Rand) args {
		return args{itoa(randomMs(r)), oneOf(r, layouts), itoa(randomOffset(r))}
	},
	"number":  func(r *rand.Rand) args { return args{itoa(randomInt(r)), oneOf(r, styles)} },
	"decimal": func(r *rand.Rand) args { return args{itoa(randomInt(r)), itoa(randomPlaces(r)), oneOf(r, styles)} },
	"money":   func(r *rand.Rand) args { return args{itoa(randomInt(r)), oneOf(r, currencies)} },
	"fixed": func(r *rand.Rand) args {
		return args{floatBits(randomFloat(r)), itoa(randomPlaces(r)), oneOf(r, styles)}
	},
	"plural":      func(r *rand.Rand) args { return args{itoa(randomInt(r)), randomText(r, 4), randomText(r, 4)} },
	"upperFirst":  func(r *rand.Rand) args { return args{randomText(r, 6)} },
	"toUpper":     func(r *rand.Rand) args { return args{randomText(r, 12)} },
	"toLower":     func(r *rand.Rand) args { return args{randomText(r, 12)} },
	"queryEscape": func(r *rand.Rand) args { return args{randomURLText(r)} },
	"pathEscape":  func(r *rand.Rand) args { return args{randomURLText(r)} },
	"url":         func(r *rand.Rand) args { return args{randomURL(r)} },
}

var (
	layouts    = []string{"isoDate", "isoDateTime", "dmy", "dmyHM", "mdy", "hm", "hms", "dateLongPT", "dateShortPT", "monthYearPT", "weekdayPT", "dateLongEN", "dateShortEN", "monthYearEN", "weekdayEN", "", "DMY", "toString"}
	styles     = []string{"pt", "en", "plain", "pt", "en", "plain", "", "PT", "toString"}
	currencies = []string{"brl", "usd", "brl", "usd", "eur", "", "BRL", "__proto__"}
)

func itoa(n int) string { return strconv.Itoa(n) }

func floatBits(f float64) string { return fmt.Sprintf("0x%016X", math.Float64bits(f)) }

func oneOf(r *rand.Rand, list []string) string { return list[r.IntN(len(list))] }

// randomInt is a boundary value a quarter of the time, else a random int of
// random magnitude and sign.
func randomInt(r *rand.Rand) int {
	if r.IntN(4) == 0 {
		edges := []int{0, 1, -1, 2, 999, 1000, -1000, math.MaxInt64, math.MinInt64, math.MaxInt64 - 1, math.MinInt64 + 1, 1e18, -1e18}
		return edges[r.IntN(len(edges))]
	}
	return int(r.Uint64() >> r.IntN(64))
}

// randomMs is near an edge of the date domain, near a day boundary, inside
// the domain or anywhere.
func randomMs(r *rand.Rand) int {
	const day = 86_400_000
	edges := []int{minLocal, maxLocal, minLocal - offsetMs, maxLocal + offsetMs, 0, 951782400000, 1709208000000}
	switch r.IntN(5) {
	case 0:
		return edges[r.IntN(len(edges))] + r.IntN(5) - 2
	case 1:
		return (r.IntN(2*400*366)-400*366)*day + r.IntN(3) - 1
	case 2:
		return randomInt(r)
	}
	return minLocal - offsetMs - 1000 + r.IntN(maxLocal-minLocal+2*offsetMs+2000)
}

func randomOffset(r *rand.Rand) int {
	switch r.IntN(6) {
	case 0:
		return []int{840, -840, 841, -841, 0, math.MinInt64, math.MaxInt64}[r.IntN(7)]
	case 1:
		return r.IntN(2000) - 1000
	}
	return r.IntN(1681) - 840
}

func randomPlaces(r *rand.Rand) int {
	if r.IntN(10) == 0 {
		return []int{-1, 19, math.MaxInt64, math.MinInt64}[r.IntN(4)]
	}
	return r.IntN(19)
}

// randomFloat mixes ties (k + 0.5, k / 8), values close to a decimal, the
// 1e21 edge, subnormals, specials and random bit patterns.
func randomFloat(r *rand.Rand) float64 {
	sign := float64(1 - 2*r.IntN(2))
	switch r.IntN(8) {
	case 0:
		return sign * (float64(r.Int64N(1<<52)>>r.IntN(52)) + 0.5)
	case 1:
		return sign * float64(r.Int64N(1<<40)) / float64(int(1)<<r.IntN(30))
	case 2:
		return sign * float64(r.Int64N(1e15)) / math.Pow10(r.IntN(19))
	case 3:
		return sign * math.Nextafter(1e21, []float64{0, math.Inf(1)}[r.IntN(2)])
	case 4:
		return sign * math.Float64frombits(r.Uint64N(1<<52))
	case 5:
		return []float64{math.NaN(), math.Inf(1), math.Inf(-1), 0, math.Copysign(0, -1), 1e21, math.MaxFloat64, math.SmallestNonzeroFloat64}[r.IntN(8)]
	}
	return math.Float64frombits(r.Uint64())
}

// scripts are ranges of code points with case, and some without.
var scripts = [][2]rune{
	{0x20, 0x7E}, {0xA0, 0x24F}, {0x370, 0x3FF}, {0x400, 0x52F}, {0x531, 0x587},
	{0x10A0, 0x10FF}, {0x1C90, 0x1CBF}, {0x13A0, 0x13FF}, {0xAB70, 0xABBF},
	{0x1E00, 0x1FFF}, {0x2C00, 0x2D2F}, {0xA640, 0xA7FF}, {0xFB00, 0xFB17},
	{0x10400, 0x1044F}, {0x1E900, 0x1E95F}, {0x16E40, 0x16E7F}, {0x4E00, 0x4E20},
	{0x1F600, 0x1F64F}, {0xFFFD, 0xFFFD}, {0x130, 0x131}, {0x212A, 0x212B},
}

// randomText is up to n code points from one or two scripts, or from
// anywhere outside the surrogates.
func randomText(r *rand.Rand, n int) string {
	var b strings.Builder
	a, c := scripts[r.IntN(len(scripts))], scripts[r.IntN(len(scripts))]
	for range r.IntN(n + 1) {
		var cp rune
		switch r.IntN(6) {
		case 0:
			cp = r.Int32N(utf8.MaxRune + 1)
			if cp >= 0xD800 && cp <= 0xDFFF {
				cp = 0xFFFD
			}
		case 1, 2:
			cp = c[0] + r.Int32N(c[1]-c[0]+1)
		default:
			cp = a[0] + r.Int32N(a[1]-a[0]+1)
		}
		b.WriteRune(cp)
	}
	return b.String()
}

// randomURLText is mostly ASCII, every byte value of it, with some text of
// other scripts.
func randomURLText(r *rand.Rand) string {
	var b strings.Builder
	for range r.IntN(10) {
		if r.IntN(4) == 0 {
			b.WriteString(randomText(r, 2))
		} else {
			b.WriteByte(byte(r.IntN(128)))
		}
	}
	return b.String()
}

// randomURL is a scheme, spelled with cases and folds, or none, then text.
func randomURL(r *rand.Rand) string {
	schemes := []string{"http", "HTTPS", "mailto", "tel", "ftp", "ftps", "javascript", "data", "httpſ", "maİlto", "maılto", "", "a/b", "/x", "Tel", "Kftp", "ht tp"}
	return oneOf(r, schemes) + []string{":", "", "/:"}[r.IntN(3)] + randomURLText(r)
}
