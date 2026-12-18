package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// submit posts body, URL-encoded, to the order form from the page /, as a
// browser does without JavaScript, or in place (uitest.InPlace).
func submit(t *testing.T, body string, inPlace bool) *uitest.Answer {
	t.Helper()
	values, err := url.ParseQuery(body)
	if err != nil {
		t.Fatal(err)
	}
	var options []uitest.SubmitOption
	if inPlace {
		options = append(options, uitest.InPlace())
	}
	return uitest.New(t, Handler()).Submit("/", order, values, options...)
}

func get(t *testing.T, path string) *uitest.Answer {
	t.Helper()
	return uitest.New(t, Handler()).Get(path)
}

// contains reports each of want that the page, without what the framework
// owns (Clean), lacks, and each of absent that it holds.
func contains(t *testing.T, what string, a *uitest.Answer, status int, want []string, absent ...string) {
	t.Helper()
	page := a.Clean()
	if a.Status != status {
		t.Errorf("%s: status %d, want %d:\n%s", what, a.Status, status, page)
		return
	}
	for _, w := range want {
		if !strings.Contains(page, w) {
			t.Errorf("%s: no %s in\n%s", what, w, page)
		}
	}
	for _, a := range absent {
		if strings.Contains(page, a) {
			t.Errorf("%s: %s in\n%s", what, a, page)
		}
	}
}

// forget empties the last order saved, the example's state shared by the
// tests of this package: a test that reads it, or waits for a save to show,
// starts with it.
func forget(t *testing.T) {
	t.Helper()
	saved.Lock()
	defer saved.Unlock()
	saved.order, saved.total, saved.ok = Order{}, "", false
}

// rows returns the body of rows with keys from 1, descriptions and
// quantities, and the customer Ann.
func rows(descriptions ...string) string {
	body := "Customer=Ann"
	for i, d := range descriptions {
		row := "&Items." + strconv.Itoa(i) + "."
		body += row + "Key=" + strconv.Itoa(i+1) + row + "Description=" + d + row + "Quantity=2" + row + "Price=1.5"
	}
	return body
}

// key and description are the controls of row i as the page writes them.
func key(i, k int) string {
	return `<input type="hidden" name="Items.` + strconv.Itoa(i) + `.Key" value="` + strconv.Itoa(k) + `">`
}

func description(i int, value string) string {
	return `name="Items.` + strconv.Itoa(i) + `.Description" value="` + value + `" class="input" aria-invalid="false"`
}

// errorOf is the error element of field of the row of key k, whose ids
// come from the key.
func errorOf(k int, field, message string) string {
	return `<span id="item-` + strconv.Itoa(k) + "-" + field + `-error" class="error">` + message + `</span>`
}

// TestPage: the page starts with one row, named with index 0, and the
// off-screen default button before every other control.
func TestPage(t *testing.T) {
	forget(t)
	rec := get(t, "/")
	contains(t, "page", rec, 200, []string{
		`<form method="post" action="/?_form=formrows.order"><button type="submit" class="visually-hidden" tabindex="-1" aria-hidden="true"></button>`,
		key(0, 1), description(0, ""),
		`<button type="submit" class="remove" name="Remove" value="1" formnovalidate>Remove</button>`,
		`<button type="submit" class="add" name="Add" value="true" formnovalidate>Add a row</button>`,
		"No order saved yet.",
	}, "Items.1.")
}

// TestAddAndRemove: without JavaScript "Add a row" shows the form again
// with a row added and the rows' text kept, and "Remove" removes the row
// of its key, the rows named again from index 0; neither shows an error.
func TestAddAndRemove(t *testing.T) {
	contains(t, "add", submit(t, rows("Pump", "Hose")+"&Add=true", false), 422,
		[]string{key(0, 1), description(0, "Pump"), key(1, 2), description(1, "Hose"), key(2, 3), description(2, "")},
		`aria-invalid="true"`)
	contains(t, "remove", submit(t, rows("Pump", "Hose", "Valve")+"&Remove=2", false), 422,
		[]string{key(0, 1), description(0, "Pump"), key(1, 3), description(1, "Valve")},
		"Items.2.", "Hose", `aria-invalid="true"`)
}

// TestCap: "Add a row" at 50 rows adds none and says why.
func TestCap(t *testing.T) {
	fifty := make([]string, maxRows)
	for i := range fifty {
		fifty[i] = "Part"
	}
	contains(t, "cap", submit(t, rows(fifty...)+"&Add=true", false), 422,
		[]string{"An order holds at most 50 rows.", key(49, 50)}, "Items.50.")
}

// TestCapOnSave: the cap holds for a save too, which a crafted body reaches
// without "Add a row": 51 valid rows are refused and nothing is saved.
func TestCapOnSave(t *testing.T) {
	forget(t)
	over := make([]string, maxRows+1)
	for i := range over {
		over[i] = "Part"
	}
	a := submit(t, rows(over...), true)
	if errs := a.FormErrors(); a.Status != http.StatusUnprocessableEntity || errs[""] != "An order holds at most 50 rows." {
		t.Errorf("save of %d rows: %d %v", len(over), a.Status, errs)
	}
	if _, _, ok := lastSaved(); ok {
		t.Errorf("an order of %d rows was saved", len(over))
	}
	if a := submit(t, rows(over[:maxRows]...), true); a.Status != http.StatusNoContent {
		t.Errorf("save of %d rows: %d", maxRows, a.Status)
	}
}

// TestRowError: a row's error comes back next to its field, without
// JavaScript and to the runtime, under the field's full name.
func TestRowError(t *testing.T) {
	body := strings.Replace(rows("Pump", "Hose"), "Items.1.Quantity=2", "Items.1.Quantity=0", 1)
	contains(t, "document", submit(t, body, false), 422, []string{
		`id="item-2-quantity" name="Items.1.Quantity" value="0" class="input input-error" aria-invalid="true" aria-describedby="item-2-quantity-error">` + errorOf(2, "quantity", "must be positive"),
		`name="Items.0.Quantity" value="2" class="input" aria-invalid="false"`,
	})
	if a := submit(t, body, true); a.Status != 422 || a.Body != `{"errors":{"Items.1.Quantity":"must be positive"}}` || !reflect.DeepEqual(a.FormErrors(), map[string]string{"Items.1.Quantity": "must be positive"}) {
		t.Errorf("runtime: %d %q", a.Status, a.Body)
	}
	// The price, written in the page, its error read by name.
	body = strings.Replace(rows("Pump"), "Items.0.Price=1.5", "Items.0.Price=-1", 1)
	contains(t, "price", submit(t, body, false), 422, []string{`<span class="error">must not be negative</span>`})
}

// TestSubmittedValuesInBoundInputs: a page shown again after a failed save
// writes each row's submitted quantity and price in its bound input: the
// page seeds the amounts, which the inputs are bound to, from the form's
// values, and the signal's value is the one that shows.
func TestSubmittedValuesInBoundInputs(t *testing.T) {
	body := rows("Pump", "Hose")
	body = strings.Replace(body, "Items.0.Quantity=2", "Items.0.Quantity=7", 1)
	body = strings.Replace(body, "Items.1.Quantity=2", "Items.1.Quantity=0", 1)
	body = strings.Replace(body, "Items.1.Price=1.5", "Items.1.Price=2.25", 1)
	contains(t, "failed save", submit(t, body, false), 422, []string{
		`name="Items.0.Quantity" value="7" class="input"`, `name="Items.0.Price" value="1.5" aria-invalid`,
		`name="Items.1.Quantity" value="0" class="input input-error"`, `name="Items.1.Price" value="2.25" aria-invalid`,
		`<td class="line">10.50</td>`, `<td class="line">0.00</td>`,
	})
}

// TestGap: the row indexes of a body run from 0 without a gap, else 400.
func TestGap(t *testing.T) {
	for _, body := range []string{
		"Customer=Ann&Items.0.Key=1&Items.0.Description=Pump&Items.0.Quantity=1&Items.2.Key=3&Items.2.Description=Hose&Items.2.Quantity=1",
		"Items.999.Description=Pump",
		"Items.1.Key=2",
	} {
		if a := submit(t, body, false); a.Status != http.StatusBadRequest {
			t.Errorf("%.50s: %d, want 400", body, a.Status)
		}
	}
}

// formValues are the names and values of the inputs of a page, as a
// browser sends them.
var formValues = regexp.MustCompile(`<input [^>]*name="([^"]+)"[^>]*value="([^"]*)"`)

// TestRemoveInTheMiddle: without JavaScript a row removed in the middle
// comes back as a page whose rows are named from 0 again, so sending that
// page's fields saves.
func TestRemoveInTheMiddle(t *testing.T) {
	page := submit(t, rows("Pump", "Hose", "Valve")+"&Remove=2", false)
	var body []string
	for _, m := range formValues.FindAllStringSubmatch(page.Clean(), -1) {
		body = append(body, url.QueryEscape(m[1])+"="+url.QueryEscape(m[2]))
	}
	got := strings.Join(body, "&")
	values, _ := url.ParseQuery(got)
	if len(values) != 9 || values.Get("Items.1.Key") != "3" || values.Get("Items.1.Description") != "Valve" || values.Has("Items.2.Key") {
		t.Fatalf("the page's fields: %v", values)
	}
	if a := submit(t, got, false); a.Status != http.StatusSeeOther {
		t.Errorf("the page's fields sent again: %d\n%s", a.Status, a.Clean())
	}
}

// ids are the id attributes of a page.
var ids = regexp.MustCompile(` id="([^"]+)"`)

// TestUniqueIDs: a key a crafted body repeats, or the key 0, gives no
// element id twice.
func TestUniqueIDs(t *testing.T) {
	body := "Customer=Ann&Items.0.Key=1&Items.0.Description=Pump&Items.1.Key=1&Items.1.Description=Hose&Items.2.Key=0&Items.3.Key=0&Add=true"
	page := submit(t, body, false)
	seen := map[string]bool{}
	for _, m := range ids.FindAllStringSubmatch(page.Clean(), -1) {
		if seen[m[1]] {
			t.Errorf("id %s twice in\n%s", m[1], page.Clean())
		}
		seen[m[1]] = true
	}
	if page.Status != 422 || !seen["item-1-description"] || !seen["item-1x1-description"] || !seen["item-0x3-description"] {
		t.Errorf("%d, ids %v", page.Status, seen)
	}
}

// TestTotals: typing writes the amounts, which the totals read, and never
// the keys, the rows shard's one argument, so it causes no shard request;
// the browser runs the same functions, and the server's saved total is
// theirs too. A key removed loses its amount at the shard's next answer
// (amountsFor), so a row added again under it counts nothing.
func TestTotals(t *testing.T) {
	// A price counts as the form decoding reads it: plain decimals and the
	// exponent form (1e3) with at most two places by value; any other text
	// counts 0.
	for price, want := range map[string]int{"12": 1200, "12.5": 1250, "12.50": 1250, "-1.5": -150, "0.05": 5, ".5": 50, "-.5": -50, "-0.25": -25, "007.1": 710,
		"1e3": 100000, "1.5e1": 1500, "1234567890123456": 123456789012345600,
		"": 0, "-": 0, ".": 0, "12.": 0, "+1": 0, "1.555": 0, "1.005": 0, "1.-5": 0, "1.2.3": 0, "a": 0} {
		if got := lineCents(Amount{Quantity: "1", Price: price}); got != want {
			t.Errorf("lineCents(1, %q) = %d, want %d", price, got, want)
		}
	}
	keys := []int{1, 2, 3}
	amounts := []Amount{{1, "2", "0.25"}, {2, "3", "1.5"}, {3, "1", "4"}}
	if got := []string{totalText(keys, amounts), totalText(without(keys, 2), amounts), money(-5)}; !reflect.DeepEqual(got, []string{"9.00", "4.50", "-0.05"}) {
		t.Errorf("totals, a middle row removed: %v", got)
	}
	// The last row typed in, removed, added again under its key: the answer
	// to the removal completed the amounts to the keys.
	keys = without(keys, 3)
	amounts = amountsFor(keys, amounts)
	keys = append(keys, nextKey(keys))
	amounts = amountsFor(keys, amounts)
	if got := []string{money(lineCents(amountOf(amounts, 3))), totalText(keys, amounts)}; !reflect.DeepEqual(keys, []int{1, 2, 3}) || !reflect.DeepEqual(got, []string{"0.00", "5.00"}) {
		t.Errorf("a row added again under key 3: keys %v, line and total %v", keys, got)
	}
	contains(t, "shown again", submit(t, rows("Pump", "Hose")+"&Add=true", false), 422,
		[]string{`<td class="line">3.00</td>`, `<td class="line">0.00</td>`, `<output class="total">6.00</output>`})
	c := uitest.New(t, Handler())
	contains(t, "rows rendered again", c.Refresh(c.Get("/").Shard(orderRows, 1), []int{1, 4}), 200,
		[]string{key(0, 1), key(1, 4), `<output class="total">0.00</output>`})
}

// TestAmountsFor: the amounts the shard declares, one per key in the keys'
// order: the one held for a key kept, an empty one for a new key, none for a
// key removed, and the first for a key the keys repeat.
func TestAmountsFor(t *testing.T) {
	held := []Amount{{1, "2", "0.25"}, {2, "3", "1.5"}, {3, "1", "4"}}
	for name, c := range map[string]struct {
		keys []int
		want []Amount
	}{
		"kept":     {[]int{1, 2, 3}, held},
		"new key":  {[]int{1, 2, 3, 4}, append(slices.Clone(held), Amount{Key: 4})},
		"removed":  {[]int{1, 3}, []Amount{held[0], held[2]}},
		"order":    {[]int{3, 1}, []Amount{held[2], held[0]}},
		"repeated": {[]int{2, 2}, []Amount{held[1], held[1]}},
		"none":     {[]int{}, []Amount{}},
	} {
		if got := amountsFor(c.keys, held); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
	if got := amountsFor([]int{1}, nil); !reflect.DeepEqual(got, []Amount{{Key: 1}}) {
		t.Errorf("no amounts: %v", got)
	}
}

// TestRowsBounded: the rows shard's keys and amounts come from the
// visitor; a forged request with more than maxRows of either is refused
// before any work, and one at the bound renders its rows, the total
// reading only the amounts of those rows.
func TestRowsBounded(t *testing.T) {
	quoted := func(from, to int, format string) string {
		var parts []string
		for k := from; k <= to; k++ {
			parts = append(parts, strings.ReplaceAll(format, "#", strconv.Itoa(k)))
		}
		return strings.Join(parts, ",")
	}
	forge := func(keys, amounts string) *uitest.Answer {
		body := `{"instance":"2","args":[[1,"[i]",[` + keys + `]]],"signals":{"2:0":["[{Key:i,Quantity:t,Price:t}]",[` + amounts + `]]}}`
		r := httptest.NewRequest(http.MethodPost, "/_templstack/shard/formrows.rows", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		r.Header.Set("Origin", "https://localhost")
		r.Header.Set("X-Templstack-Request", "1")
		return uitest.New(t, Handler()).Do(r)
	}
	const amount = `{"Key":"#","Quantity":"1","Price":"1"}`
	for what, a := range map[string]*uitest.Answer{
		"keys":    forge(quoted(1, 100*maxRows, `"#"`), quoted(1, 1, amount)),
		"amounts": forge(quoted(1, 1, `"#"`), quoted(1, 100*maxRows, amount)),
		// A text over the application's bound is refused before any use.
		"a long quantity": forge(quoted(1, 1, `"#"`), `{"Key":"1","Quantity":"`+strings.Repeat("9", maxText+1)+`","Price":"1"}`),
		"a long price":    forge(quoted(1, 1, `"#"`), `{"Key":"1","Quantity":"1","Price":"`+strings.Repeat("9", maxText+1)+`"}`),
	} {
		// The framework's own 400 names what it refused; the shard's is bare.
		if a.Status != http.StatusBadRequest || strings.Contains(a.Body, "bad request:") {
			t.Errorf("forged %s: %d %.100s, want the shard's 400", what, a.Status, a.Body)
		}
	}
	// Keys 1 to 50, amounts of keys 26 to 75, their prices texts of the
	// longest size, which reads as 1: the rows 26 to 50 count.
	a := forge(quoted(1, maxRows, `"#"`), quoted(26, 25+maxRows, strings.Replace(amount, `"Price":"1"`, `"Price":"`+strings.Repeat("0", maxText-1)+`1"`, 1)))
	if page := a.Clean(); a.Status != http.StatusOK || strings.Count(page, `.Key"`) != maxRows || !strings.Contains(page, `<output class="total">25.00</output>`) {
		t.Errorf("at the bound: %d, %d rows:\n%.300s", a.Status, strings.Count(page, `.Key"`), page)
	}
	c := uitest.New(t, Handler())
	if a := c.Refresh(c.Get("/").Shard(orderRows, 1), make([]int, maxRows+1)); a.Status != http.StatusBadRequest {
		t.Errorf("a refresh with %d keys: %d, want 400", maxRows+1, a.Status)
	}
}

// TestNumberBlocksRemove: a row holding a number that does not parse stops
// the function, so "Remove" changes nothing and the field says why (design
// decision 8: a number input never sends such text).
func TestNumberBlocksRemove(t *testing.T) {
	body := strings.Replace(rows("Pump", "Hose"), "Items.1.Quantity=2", "Items.1.Quantity=abc", 1) + "&Remove=1"
	contains(t, "remove", submit(t, body, false), 422, []string{
		description(0, "Pump"), errorOf(2, "quantity", "is not a whole number"),
	})
}

// TestSave: a valid order is saved; the page then shows its total. In
// place the answer is a stay that emits formrows:saved and renders the
// last order again.
func TestSave(t *testing.T) {
	forget(t)
	a := submit(t, rows("Pump", "Hose"), false)
	if a.Status != http.StatusSeeOther || a.Redirect() != "/" {
		t.Fatalf("save: %d %v", a.Status, a.Header)
	}
	contains(t, "saved", get(t, "/"), 200, []string{"Saved for Ann: 2 rows, total 6.00."})
	a = submit(t, rows("Pump"), true)
	stayed, kept := a.Stayed()
	if a.Status != http.StatusNoContent || !stayed || kept || !a.Refreshes(lastOrder) || !reflect.DeepEqual(a.Emitted(), []uitest.Event{{Name: "formrows:saved", Detail: "Ann"}}) {
		t.Errorf("save in place: %d %v %v %v", a.Status, stayed, kept, a.Header)
	}
	contains(t, "nothing", submit(t, "Customer=Ann", false), 422, []string{"Add a row at least."})
}

// TestSaveBoundsAmounts: a quantity or price that would wrap the total's
// 64 bits is a field error, and nothing is saved: 2^62 times 4 cents is 0.
func TestSaveBoundsAmounts(t *testing.T) {
	forget(t)
	for field, value := range map[string]string{"Quantity": "4611686018427387904", "Price": "1000000.01"} {
		body := strings.Replace(rows("Pump"), "Items.0.Quantity=2", "Items.0.Quantity=1", 1)
		body = strings.Replace(body, "Items.0.Price=1.5", "Items.0.Price=0.04", 1)
		body = regexp.MustCompile("Items.0."+field+"=[0-9.]+").ReplaceAllString(body, "Items.0."+field+"="+value)
		a := submit(t, body, true)
		if errs := a.FormErrors(); a.Status != http.StatusUnprocessableEntity || errs["Items.0."+field] != "must be at most 1000000" {
			t.Errorf("%s %s: %d %v", field, value, a.Status, errs)
		}
	}
	if _, total, ok := lastSaved(); ok {
		t.Errorf("saved with the total %s", total)
	}
	body := strings.Replace(rows("Pump"), "Items.0.Quantity=2", "Items.0.Quantity=1000000", 1)
	if a := submit(t, strings.Replace(body, "Items.0.Price=1.5", "Items.0.Price=1000000", 1), true); a.Status != http.StatusNoContent {
		t.Errorf("at the bounds: %d", a.Status)
	}
	if _, total, _ := lastSaved(); total != "1000000000000.00" {
		t.Errorf("total at the bounds: %s", total)
	}
}

// TestAgainInPlace: a button that reached the server in place is shown
// again with no error: 422 {"errors":{}}, whose FormErrors is an empty map,
// not nil.
func TestAgainInPlace(t *testing.T) {
	a := submit(t, rows("Pump")+"&Add=true", true)
	if errs := a.FormErrors(); a.Status != 422 || a.Body != `{"errors":{}}` || errs == nil || len(errs) != 0 {
		t.Errorf("%d %q %#v", a.Status, a.Body, errs)
	}
}

// TestRowsLinear: the rows shard's answer grows with its rows, not with
// their square: each row's bound inputs and handlers refer to the amounts
// in the answer's signal table, which holds them once.
func TestRowsLinear(t *testing.T) {
	size := func(n int) string {
		var keys, amounts []string
		for k := 1; k <= n; k++ {
			keys = append(keys, `"`+strconv.Itoa(k)+`"`)
			amounts = append(amounts, `{"Key":"`+strconv.Itoa(k)+`","Quantity":"2","Price":"1.5"}`)
		}
		body := `{"instance":"2","args":[[1,"[i]",[` + strings.Join(keys, ",") + `]]],"signals":{"2:0":["[{Key:i,Quantity:t,Price:t}]",[` + strings.Join(amounts, ",") + `]]}}`
		r := httptest.NewRequest(http.MethodPost, "/_templstack/shard/formrows.rows", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		r.Header.Set("Origin", "https://localhost")
		r.Header.Set("X-Templstack-Request", "1")
		a := uitest.New(t, Handler()).Do(r)
		if a.Status != http.StatusOK {
			t.Fatalf("%d rows: status %d", n, a.Status)
		}
		return a.Body
	}
	half, full := size(maxRows/2), size(maxRows)
	if len(full) > 21*len(half)/10 {
		t.Errorf("%d rows: %d bytes, %d rows: %d bytes: more than linear", maxRows/2, len(half), maxRows, len(full))
	}
	if n := strings.Count(full, `{"Key":"37",`); n != 1 {
		t.Errorf("the amount of key 37 occurs %d times, want once", n)
	}
}

// TestSaveBoundsTexts: the customer's name is the detail of formrows:saved,
// which holds at most 256 bytes, and it and each description are kept and
// shown to every visitor: a text over maxName is a field error, never a
// failed call (500), and nothing is saved.
func TestSaveBoundsTexts(t *testing.T) {
	forget(t)
	long := strings.Repeat("a", maxName+1)
	for field, body := range map[string]string{
		"Customer":            strings.Replace(rows("Pump"), "Customer=Ann", "Customer="+long, 1),
		"Items.0.Description": rows(long),
	} {
		a := submit(t, body, true)
		if errs := a.FormErrors(); a.Status != http.StatusUnprocessableEntity || errs[field] != "is at most 80 characters" {
			t.Errorf("%s: %d %v", field, a.Status, errs)
		}
	}
	if _, _, ok := lastSaved(); ok {
		t.Error("saved")
	}
}
