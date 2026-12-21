package rx_test

import (
	"encoding/json/v2"
	"math"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"

	wire "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
)

func TestParseInt(t *testing.T) {
	for s, want := range map[string]rx.ParsedInt{
		"-007":                 {Value: -7, OK: true},
		"+5":                   {Value: 5, OK: true},
		"0":                    {Value: 0, OK: true},
		"9223372036854775807":  {Value: 9223372036854775807, OK: true},
		"-9223372036854775808": {Value: -9223372036854775808, OK: true},
		"9223372036854775808":  {},
		"-9223372036854775809": {},
		"":                     {},
		"+":                    {},
		"-":                    {},
		" 1":                   {},
		"1 ":                   {},
		"1_000":                {},
		"0x10":                 {},
		"١":                    {},
		"1.5":                  {},
	} {
		if got := rx.ParseInt(s); got != want {
			t.Errorf("ParseInt(%q) = %+v, want %+v", s, got, want)
		}
	}
}

// decimalCase is a row of browser/testdata/decimals.json, which the
// browser's expr.test.mjs reads too.
type decimalCase struct {
	Text   string `json:"text"`
	Places int    `json:"places"`
	Value  string `json:"value"`
	OK     bool   `json:"ok"`
}

func readDecimals(t *testing.T) []decimalCase {
	t.Helper()
	data, err := os.ReadFile("../browser/testdata/decimals.json")
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		Cases []decimalCase `json:"cases"`
	}
	if err := json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	return table.Cases
}

func TestParseDecimal(t *testing.T) {
	type key struct {
		text   string
		places int
	}
	seen := map[key]bool{}
	cases := readDecimals(t)
	for _, c := range cases {
		if seen[key{c.Text, c.Places}] {
			t.Errorf("duplicate row %q, %d", c.Text, c.Places)
		}
		seen[key{c.Text, c.Places}] = true
		want := rx.ParsedInt{}
		if c.OK {
			n, err := strconv.ParseInt(c.Value, 10, 64)
			if err != nil {
				t.Fatalf("row %q: %v", c.Text, err)
			}
			want = rx.ParsedInt{Value: int(n), OK: true}
		} else if c.Value != "0" {
			t.Errorf("row %q, %d is not OK and has value %s", c.Text, c.Places, c.Value)
		}
		if got := rx.ParseDecimal(c.Text, c.Places); got != want {
			t.Errorf("ParseDecimal(%q, %d) = %+v, want %+v", c.Text, c.Places, got, want)
		}
	}
	if len(cases) < 100 {
		t.Errorf("%d rows", len(cases))
	}
}

// TestParseDecimalAgreesWithFormDecoding: when ParseDecimal(s, 18) is OK
// the decoding of a float64 field accepts s; for a row that is OK the
// decoding gives the float64 nearest to Value times 10^-places; a text the
// decoding refuses is refused for every places.
func TestParseDecimalAgreesWithFormDecoding(t *testing.T) {
	type form struct{ Price float64 }
	typ := reflect.TypeFor[form]()
	fields, err := wire.FormFields(typ)
	if err != nil {
		t.Fatal(err)
	}
	decode := func(text string) (float64, bool) {
		out, err := wire.DecodeForm(strings.NewReader("Price="+url.QueryEscape(text)), typ, fields)
		if err != nil {
			t.Fatalf("decode %q: %v", text, err)
		}
		return out.Input.Interface().(form).Price, len(out.Problems) == 0
	}
	for _, c := range readDecimals(t) {
		price, decoded := decode(c.Text)
		if rx.ParseDecimal(c.Text, 18).OK && !decoded {
			t.Errorf("ParseDecimal(%q, 18) is OK, the form decoding refuses it", c.Text)
		}
		if !decoded && c.OK {
			t.Errorf("row %q, %d is OK, the form decoding refuses it", c.Text, c.Places)
		}
		if !decoded {
			for places := -1; places <= 19; places++ {
				if got := rx.ParseDecimal(c.Text, places); got.OK {
					t.Errorf("ParseDecimal(%q, %d) is OK, the form decoding refuses it", c.Text, places)
				}
			}
			continue
		}
		if !c.OK {
			continue
		}
		n, _ := strconv.ParseInt(c.Value, 10, 64)
		if want := atPoint(n, c.Places); price != want {
			t.Errorf("%q: the form gives %v, the value %s with %d places is %v", c.Text, price, c.Value, c.Places, want)
		}
	}
}

// atPoint is the float64 nearest to n times 10^-places, from the text of n
// with the point inserted.
func atPoint(n int64, places int) float64 {
	digits := strconv.FormatUint(uint64(max(n, -n)), 10)
	if n == math.MinInt64 {
		digits = "9223372036854775808"
	}
	digits = strings.Repeat("0", max(0, places+1-len(digits))) + digits
	text := digits[:len(digits)-places] + "." + digits[len(digits)-places:]
	if n < 0 {
		text = "-" + text
	}
	f, err := strconv.ParseFloat(text, 64)
	if err != nil {
		panic(err)
	}
	return f
}
