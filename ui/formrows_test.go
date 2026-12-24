package ui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
)

// Rows of a form (forms "Row names", "Decoding of rows", "Errors of a
// row's field", "Row names in templates", "Showing the form again").

type rowLine struct {
	Key         int
	Description string
	Quantity    int
	Price       float64
}

type rowOrder struct {
	Case     string
	Customer string
	Address  struct{ City string }
	Items    []rowLine
	Add      bool
	Remove   int
}

var (
	rowRuns int
	rowSeen rowOrder
)

var formRows = NewForm("uiFormRows.order", func(cx *Cx, in rowOrder) error {
	rowRuns++
	rowSeen = in
	switch {
	case in.Add:
		in.Items = append(in.Items, rowLine{Key: len(in.Items) + 1})
		return Again(in)
	case in.Remove > 0:
		in.Items = slices.DeleteFunc(in.Items, func(l rowLine) bool { return l.Key == in.Remove })
		return Again(in)
	}
	switch in.Case {
	case "row error":
		return Invalid("Items.1.Quantity", "must be positive")
	case "not sent":
		return Invalid("Items.7.Quantity", "shows nowhere")
	case "without index":
		return Invalid("Items.Quantity", "x")
	case "placeholder":
		return Invalid("Items.#.Quantity", "x")
	case "row field":
		return Invalid("Items", "x")
	case "row":
		return Invalid("Items.1", "x")
	case "other type":
		return Again(editInput{})
	case "pointer":
		return Again(&in)
	case "again and error":
		return errors.Join(Again(in), Invalid("Items.0.Price", "is required"))
	case "again and other":
		return errors.Join(Again(in), errors.New("db down"))
	case "first wins":
		a, b := in, in
		a.Customer, b.Customer = "a", "b"
		return errors.Join(Again(a), Again(b))
	case "redirect":
		cx.Redirect("/orders")
		return Again(in)
	case "stay":
		cx.Stay()
		return Again(in)
	case "stay keep":
		cx.Stay(KeepValues)
		return Again(in)
	}
	return nil
})

// rowsPage writes the customer, the form's error, and each row: the name
// of its Quantity (Name), its key, description and quantity, and the error
// of that name.
var rowsPage = Page(func(*http.Request) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		v := ref.FormValues(ctx, formRows, rowOrder{Customer: "initial"})
		var b strings.Builder
		fmt.Fprintf(&b, "<p>%s|%s|%d rows</p>", v.Customer, ref.FormError(ctx, formRows, ""), len(v.Items))
		for i, it := range v.Items {
			name := formRows.Name("Items", i, "Quantity")
			fmt.Fprintf(&b, "<li>%s %d %s %d|%s|%s</li>", name, it.Key, it.Description, it.Quantity, ref.FormError(ctx, formRows, name), ref.FormError(ctx, formRows, formRows.Name("Items", i, "Price")))
		}
		_, err := io.WriteString(w, b.String())
		return err
	})
})

const rowsTarget = "/orders/new?_form=uiFormRows.order"

const twoRows = "Customer=Ann&Items.0.Key=1&Items.0.Description=Pump&Items.0.Quantity=2&Items.1.Key=2&Items.1.Description=Hose&Items.1.Quantity=0"

func TestFormRowsDocument(t *testing.T) {
	log := captureCallLog(t)
	for _, test := range []struct {
		name, body   string
		status       int
		location     string
		contains     []string
		runs         int
		notContained string
	}{
		// "Row added without JavaScript": three rows, the two rows' text, no error.
		{name: "add", body: twoRows + "&Add=true", status: 422, runs: 1, contains: []string{
			"<p>Ann||3 rows</p>", "<li>Items.0.Quantity 1 Pump 2||</li>", "<li>Items.1.Quantity 2 Hose 0||</li>", "<li>Items.2.Quantity 3  0||</li>",
		}},
		// Removal by key: the rows are written again from index 0.
		{name: "remove", body: twoRows + "&Remove=1", status: 422, runs: 1, contains: []string{"<p>Ann||1 rows</p>", "<li>Items.0.Quantity 2 Hose 0||</li>"}},
		// "Again with an error".
		{name: "again and error", body: twoRows + "&Case=again+and+error", status: 422, runs: 1, contains: []string{"<li>Items.0.Quantity 1 Pump 2||is required</li>"}},
		// "First Again wins".
		{name: "first wins", body: twoRows + "&Case=first+wins", status: 422, runs: 1, contains: []string{"<p>a||2 rows</p>"}},
		// "Redirect before Again".
		{name: "redirect", body: twoRows + "&Case=redirect", status: 303, location: "/orders", runs: 1},
		// "Again after a stay": the failure, for both stays.
		{name: "stay", body: twoRows + "&Case=stay", status: 422, runs: 1, contains: []string{"<p>Ann||2 rows</p>"}},
		{name: "stay keep", body: twoRows + "&Case=stay+keep", status: 422, runs: 1, contains: []string{"<p>Ann||2 rows</p>"}},
		// An error of a row's field, under its full path.
		{name: "row error", body: twoRows + "&Case=row+error", status: 422, runs: 1, contains: []string{"<li>Items.1.Quantity 2 Hose 0|must be positive|</li>"}},
		// An error of a row that was not sent shows nowhere.
		{name: "not sent", body: twoRows + "&Case=not+sent", status: 422, runs: 1, contains: []string{"<p>Ann||2 rows</p>"}, notContained: "shows nowhere"},
		// "Rows after failure": three rows, the second with a number that
		// does not parse; the function does not run.
		{name: "rows after failure", body: "Items.0.Key=1&Items.1.Key=2&Items.1.Description=Hose&Items.1.Quantity=abc&Items.2.Key=3", status: 422, contains: []string{
			"<p>||3 rows</p>", "<li>Items.1.Quantity 2 Hose 0|is not a whole number|</li>",
		}},
		// A gap in the indexes: 400 before the function runs.
		{name: "gap", body: "Items.0.Key=1&Items.2.Key=3&Customer=Ann&Case=row+error", status: 400},
		// Other errors fail closed.
		{name: "without index", body: twoRows + "&Case=without+index", status: 500, runs: 1},
		{name: "placeholder", body: twoRows + "&Case=placeholder", status: 500, runs: 1},
		{name: "row field", body: twoRows + "&Case=row+field", status: 500, runs: 1},
		{name: "row", body: twoRows + "&Case=row", status: 500, runs: 1},
		{name: "other type", body: twoRows + "&Case=other+type", status: 500, runs: 1},
		{name: "pointer", body: twoRows + "&Case=pointer", status: 500, runs: 1},
		{name: "again and other", body: twoRows + "&Case=again+and+other", status: 500, runs: 1},
		// "Row names": 400 before the function runs.
		{name: "leading zero", body: "Items.01.Description=Pump", status: 400},
		{name: "index too high", body: "Items.1000.Description=Pump", status: 400},
		{name: "row field without an index", body: "Items.Description=Pump", status: 400},
		{name: "index after a scalar", body: "Customer.0.Name=Ann", status: 400},
		{name: "index after a struct", body: "Address.0.City=Lisbon", status: 400},
		{name: "placeholder in a name", body: "Items.%23.Price=1", status: 400},
		{name: "row field alone", body: "Items=x", status: 400},
		{name: "row 0 not sent", body: "Items.999.Description=Pump", status: 400},
		{name: "field of a row twice", body: "Items.0.Quantity=1&Items.0.Quantity=2", status: 400},
	} {
		rowRuns = 0
		rw := submit(rowsPage, rowsTarget, test.body, false, nil)
		body := rw.Body.String()
		if rw.Code != test.status || rw.Header().Get("Location") != test.location || rowRuns != test.runs {
			t.Errorf("%s: %d Location %q, %d runs; want %d %q, %d runs: %q", test.name, rw.Code, rw.Header().Get("Location"), rowRuns, test.status, test.location, test.runs, body)
		}
		for _, want := range test.contains {
			if !strings.Contains(body, want) {
				t.Errorf("%s: body %q does not hold %q", test.name, body, want)
			}
		}
		if test.notContained != "" && strings.Contains(body, test.notContained) {
			t.Errorf("%s: body %q holds %q", test.name, body, test.notContained)
		}
	}
	for _, want := range []string{`error="Items.Quantity x"`, `error="Items.#.Quantity x"`, "db down", "form=uiFormRows.order"} {
		if !strings.Contains(log.String(), want) {
			t.Errorf("log does not hold %s: %s", want, log)
		}
	}
	if strings.Contains(log.String(), "level=WARN") {
		t.Errorf("a document submission logged a warning: %s", log)
	}
}

// The answers to the runtime: "Error of a row with the runtime", "Again
// with the runtime" and its warning.
func TestFormRowsRuntime(t *testing.T) {
	t.Cleanup(render.SwitchDev(true)) // the warning is a development notice
	local := func(r *http.Request) { r.Host = "localhost" }
	log := captureCallLog(t)
	// The warning is logged once per form in a process: as if none was,
	// so a repeated run (-count=2) sees it too.
	lookupForm("uiFormRows.order").againWarned.Store(false)
	rw := submit(rowsPage, rowsTarget, twoRows+"&Case=row+error", true, local)
	if rw.Code != 422 || rw.Body.String() != `{"errors":{"Items.1.Quantity":"must be positive"}}` {
		t.Errorf("row error: %d %q", rw.Code, rw.Body)
	}
	if strings.Contains(log.String(), "level=WARN") {
		t.Errorf("an error logged a warning: %s", log)
	}
	rw = submit(rowsPage, rowsTarget, twoRows+"&Add=true", true, local)
	if rw.Code != 422 || rw.Body.String() != `{"errors":{}}` || rw.Header().Get("Content-Type") != "application/json" {
		t.Errorf("again: %d %q", rw.Code, rw.Body)
	}
	if !strings.Contains(log.String(), "level=WARN") || !strings.Contains(log.String(), "form=uiFormRows.order") {
		t.Errorf("no warning naming the form: %s", log)
	}
	rw = submit(rowsPage, rowsTarget, twoRows+"&Case=again+and+error", true, local)
	if rw.Code != 422 || rw.Body.String() != `{"errors":{"Items.0.Price":"is required"}}` {
		t.Errorf("again and error: %d %q", rw.Code, rw.Body)
	}
	for _, c := range []string{"stay", "stay+keep"} {
		rw = submit(rowsPage, rowsTarget, twoRows+"&Case="+c, true, local)
		if rw.Code != 422 || rw.Header().Get(stayHeader) != "" {
			t.Errorf("%s: %d %v", c, rw.Code, rw.Header())
		}
	}
	rw = submit(rowsPage, rowsTarget, twoRows+"&Case=redirect", true, local)
	if rw.Code != 204 || rw.Header().Get(redirectHeader) != "/orders" {
		t.Errorf("redirect: %d %v", rw.Code, rw.Header())
	}
}

// "Name of a row's field", "Index out of range" and a path that is no
// row's field.
func TestFormName(t *testing.T) {
	if got := formRows.Name("Items", 2, "Price"); got != "Items.2.Price" {
		t.Errorf("Name = %q", got)
	}
	if got := formRows.Name("Items", 999, "Key"); got != "Items.999.Key" {
		t.Errorf("Name = %q", got)
	}
	for _, test := range []struct {
		name  string
		call  func()
		panic string
	}{
		{"1000", func() { formRows.Name("Items", 1000, "Price") }, `ui: form "uiFormRows.order": Name: row 1000 is outside 0 to 999`},
		{"-1", func() { formRows.Name("Items", -1, "Price") }, `ui: form "uiFormRows.order": Name: row -1 is outside 0 to 999`},
		{"no field", func() { formRows.Name("Items", 0, "Prize") }, `ui: form "uiFormRows.order": Name: "Items.0.Prize" is no row's field of the input`},
		{"no rows", func() { formRows.Name("Customer", 0, "Name") }, `"Customer.0.Name" is no row's field`},
		{"two indexes", func() { formRows.Name("Items.0", 1, "Price") }, `"Items.0.1.Price" is no row's field`},
		// Text that is no identifier never comes back as a name.
		{"markup", func() { formRows.Name(`Items"><script>`, 0, "Price") }, `"Items\"><script>.0.Price" is no row's field`},
		{"markup in the field", func() { formRows.Name("Items", 0, `Price" onfocus="x`) }, `is no row's field`},
		{"no form", func() { Form[rowOrder]{}.Name("Items", 0, "Price") }, `"Items.0.Price" is no row's field`},
	} {
		mustPanic(t, test.name, test.call, test.panic)
	}
	// A page that renders Name with index 1000 fails: a 500, logged with
	// the form and the index.
	log := captureCallLog(t)
	page := Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			_, err := io.WriteString(w, formRows.Name("Items", 1000, "Price"))
			return err
		})
	})
	rw := httptest.NewRecorder()
	page.ServeHTTP(rw, httptest.NewRequest(http.MethodGet, "/orders/new", nil))
	if rw.Code != http.StatusInternalServerError || !strings.Contains(log.String(), "uiFormRows.order") || !strings.Contains(log.String(), "row 1000") {
		t.Errorf("render of Name 1000: %d, log %s", rw.Code, log)
	}
}

type rowsUpload struct {
	Title  string
	Avatar *multipart.FileHeader
	Items  []rowLine
}

var formRowsUpload = NewForm("uiFormRows.upload", func(cx *Cx, in rowsUpload) error {
	if in.Avatar == nil {
		return errors.New("no file")
	}
	in.Items = append(in.Items, rowLine{Key: 9})
	return Again(in)
})

// "File field in the input of Again", and rows in a multipart submission:
// its text parts name rows beside a file field.
func TestFormRowsUpload(t *testing.T) {
	page := Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			v := ref.FormValues(ctx, formRowsUpload, rowsUpload{})
			_, err := fmt.Fprintf(w, "<p>%s|%v|%d|%+v</p>", v.Title, v.Avatar == nil, len(v.Items), v.Items)
			return err
		})
	})
	body, contentType := multipartBody(t, field("Title", "T"), field("Items.0.Key", "1"), field("Items.0.Description", "Pump"), attach("Avatar", "me.png", 3))
	rw := submit(page, "/up?_form=uiFormRows.upload", body.String(), false, func(r *http.Request) { r.Header.Set("Content-Type", contentType) })
	if want := "<p>T|true|2|[{Key:1 Description:Pump Quantity:0 Price:0} {Key:9 Description: Quantity:0 Price:0}]</p>"; rw.Code != 422 || !strings.Contains(rw.Body.String(), want) {
		t.Errorf("%d %q, want %q", rw.Code, rw.Body, want)
	}
	// A gap in a multipart body is a 400 too.
	body, contentType = multipartBody(t, field("Items.2.Key", "3"), attach("Avatar", "me.png", 3))
	if rw := submit(page, "/up?_form=uiFormRows.upload", body.String(), false, func(r *http.Request) { r.Header.Set("Content-Type", contentType) }); rw.Code != 400 {
		t.Errorf("a gap: %d", rw.Code)
	}
}

// "Again with the runtime, repeated": a visitor chooses the header that
// makes a submission the runtime's, so the warning is one line per form,
// not one per request. It tells the author of a mistake in a template, so
// production does not log it.
func TestFormRowsRuntimeWarnsOnce(t *testing.T) {
	const notice = `level=WARN msg="ui: form shown again to a submission in place, where only what the browser renders from f.Values and f.Field shows the new input: if the server writes the controls, give the buttons formmethod=\"post\", or handle them in place" form=uiFormRows.order`
	for _, dev := range []bool{false, true} {
		t.Cleanup(render.SwitchDev(dev))
		log := captureCallLog(t)
		lookupForm("uiFormRows.order").againWarned.Store(false)
		for range 100 {
			if rw := submit(rowsPage, rowsTarget, twoRows+"&Add=true", true, func(r *http.Request) { r.Host = "localhost" }); rw.Code != 422 || rw.Body.String() != `{"errors":{}}` {
				t.Fatalf("again: %d %q", rw.Code, rw.Body)
			}
		}
		want := 0
		if dev {
			want = 1
		}
		if got := log.String(); strings.Count(got, "level=WARN") != want || strings.Count(got, notice) != want {
			t.Errorf("dev %v: want %d of the warning %s: %.600s", dev, want, notice, got)
		}
	}
}
