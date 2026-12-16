package masks

import "testing"

// cases is what is typed, its CPF and its phone. Digits of other scripts
// are no digits.
var cases = []struct{ Typed, CPF, Phone string }{
	{"", "", ""},
	{"1", "1", "(1"},
	{"123", "123", "(12) 3"},
	{"1234", "123.4", "(12) 34"},
	{"12345678909", "123.456.789-09", "(12) 34567-8909"},
	{"123456789091234", "123.456.789-09", "(12) 34567-8909"},
	{"123.456.789-09", "123.456.789-09", "(12) 34567-8909"},
	{"a1b2c3", "123", "(12) 3"},
	{"١٢٣ 4", "4", "(4"},
}

func TestMasks(t *testing.T) {
	for _, c := range cases {
		if got := CPF(c.Typed); got != c.CPF {
			t.Errorf("CPF(%q) = %q, want %q", c.Typed, got, c.CPF)
		}
		if got := Phone(c.Typed); got != c.Phone {
			t.Errorf("Phone(%q) = %q, want %q", c.Typed, got, c.Phone)
		}
	}
}
