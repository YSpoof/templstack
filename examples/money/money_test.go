package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// orders is one table for every test of the example: a price and a
// quantity as typed, the text of the total and the cents.
var orders = []struct {
	price, qty, total string
	cents             int
}{
	{"1.234,56", "1,5", "R$ 1.851,84", 185184},
	{"19,99", "3", "R$ 59,97", 5997},
	{"19,99", "1,5", "R$ 29,99", 2999},
	{"1.234,56", "1", "R$ 1.234,56", 123456},
	{"  2,5 ", "4", "R$ 10,00", 1000},
	{"0,01", "0,5", "R$ 0,01", 1},      // half a cent rounds up
	{"-0,01", "0,5", "-R$ 0,01", -1},   // a negative half away from zero
	{"0,01", "0,499", "R$ 0,00", 0},    // below half
	{"1,555", "1", "R$ 1,56", 156},     // decimals past the second
	{"-1,555", "1", "-R$ 1,56", -156},  //
	{"0,333", "3", "R$ 0,99", 99},      //
	{"10", "1,0005", "R$ 10,01", 1001}, // a quantity past thousandths
	{"1.000.000,00", "2", "R$ 2.000.000,00", 200000000},
	{"9.999.999,99", "1000", "R$ 9.999.999.990,00", 999999999000},
	{"10.000.000,00", "1", "the price is no amount such as 1.234,56", 0},
	{"1.5", "1", "the price is no amount such as 1.234,56", 0},
	{"1,", "1", "the price is no amount such as 1.234,56", 0},
	{"1,-5", "1", "the price is no amount such as 1.234,56", 0},
	{"abc", "1", "the price is no amount such as 1.234,56", 0},
	{"+1,5", "1", "R$ 1,50", 150},
	{",5", "1", "the price is no amount such as 1.234,56", 0},
	{"1.2.3", "1", "the price is no amount such as 1.234,56", 0},
	{"1234567890123456", "1", "the price is no amount such as 1.234,56", 0}, // 16 digits
	{"1", "1234567890123456", "the quantity is no number such as 1,5", 0},
	{"10", "x", "the quantity is no number such as 1,5", 0},
	{"10", "", "the quantity is no number such as 1,5", 0},
}

// TestFunctions runs the table through the Go functions directly.
func TestFunctions(t *testing.T) {
	for _, o := range orders {
		if got := totalText(o.price, o.qty); got != o.total {
			t.Errorf("totalText(%q, %q) = %q, want %q", o.price, o.qty, got, o.total)
		}
		if got := lineCents(o.price, o.qty); got != o.cents {
			t.Errorf("lineCents(%q, %q) = %d, want %d", o.price, o.qty, got, o.cents)
		}
	}
}

// TestStart renders the page: the server computes the total of the
// starting price and quantity with the same functions.
func TestStart(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	page := answer.Clean()
	for _, want := range []string{`<output class="total">R$ 1.851,84</output>`, `<span class="cents">185184</span> cents`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
}

// TestConfirm calls the procedure as the browser does: the server's answer
// is the table's total.
func TestConfirm(t *testing.T) {
	c := uitest.New(t, Handler())
	for _, o := range orders {
		if got := uitest.Value[string](c.Call(confirm, o.price, o.qty)); got != o.total {
			t.Errorf("%q %q: %s, want %s", o.price, o.qty, got, o.total)
		}
	}
}

// TestLang: the pages are in the default document, whose html element
// carries the language main.go sets.
func TestLang(t *testing.T) {
	page := uitest.New(t, Handler()).Get("/").Clean()
	if !strings.Contains(page, `<html lang="pt-BR">`) {
		t.Errorf("no lang in the document:\n%s", page)
	}
}
