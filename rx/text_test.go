package rx_test

import (
	"math"
	"testing"

	"github.com/yspoof/templstack/rx"
)

type celsius float64

func TestFormatOfFloats(t *testing.T) {
	// The expected texts are what JavaScript prints for the same numbers.
	cases := map[float64]string{
		0:                       "0",
		math.Copysign(0, -1):    "0",
		1:                       "1",
		-1.5:                    "-1.5",
		0.1:                     "0.1",
		100:                     "100",
		123456789012345680000:   "123456789012345680000",
		1e21:                    "1e+21",
		1.5e21:                  "1.5e+21",
		0.000001:                "0.000001",
		0.0000015:               "0.0000015",
		1e-7:                    "1e-7",
		1.5e-7:                  "1.5e-7",
		5e-324:                  "5e-324",
		math.MaxFloat64:         "1.7976931348623157e+308",
		9007199254740993:        "9007199254740992",
		math.NaN():              "NaN",
		math.Inf(1):             "Infinity",
		math.Inf(-1):            "-Infinity",
		float64(math.MaxInt64):  "9223372036854776000",
		0.30000000000000004:     "0.30000000000000004",
		-123.456:                "-123.456",
		1234567890123456789012.: "1.2345678901234568e+21",
	}
	for input, want := range cases {
		if got := rx.Format(input); got != want {
			t.Errorf("Format(%g) = %q, want %q", input, got, want)
		}
	}
}

func TestFormatOfOtherScalars(t *testing.T) {
	if got := rx.Format(-9007199254740993); got != "-9007199254740993" {
		t.Errorf("int: %q", got)
	}
	if got := rx.Format(int64(math.MinInt64)); got != "-9223372036854775808" {
		t.Errorf("int64: %q", got)
	}
	if got := rx.Format(true); got != "true" {
		t.Errorf("bool: %q", got)
	}
	if got := rx.Format("a<b"); got != "a<b" {
		t.Errorf("string: %q", got)
	}
	if got := rx.Format(celsius(21.5)); got != "21.5" {
		t.Errorf("named float: %q", got)
	}
}
