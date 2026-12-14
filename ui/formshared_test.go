package ui

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
)

// sharedAnswer is an answer of browser/testdata/forms.json: what the server
// writes for a case of the form below, by request kind, and what the
// runtime does with it (browser/test/form.test.mjs).
type sharedAnswer struct {
	Case     string             `json:"case"`
	Request  string             `json:"request"`
	Server   *bool              `json:"server"`
	Status   int                `json:"status"`
	Headers  map[string]*string `json:"headers"`
	Body     *string            `json:"body"`
	Reaction jsontext.Value     `json:"reaction"`
}

type sharedFormTable struct {
	Limits    map[string]int `json:"limits"`
	ErrorKeys []struct {
		Value string `json:"value"`
		Valid bool   `json:"valid"`
	} `json:"errorKeys"`
	Entries []struct {
		Typed string `json:"typed"`
		File  bool   `json:"file"`
		Sent  string `json:"sent"`
	} `json:"entries"`
	Answers   []sharedAnswer    `json:"answers"`
	Multipart []sharedMultipart `json:"multipart"`
}

// sharedMultipart is a case of a multipart submission: its parts, a file
// when File is set ("" for an empty file input), else text (Value, or Size
// bytes of x), Count times; the server's answer to the runtime, and the
// runtime's reaction (ui/formupload_test.go, browser/test/form.upload.test.mjs).
type sharedMultipart struct {
	Case  string `json:"case"`
	Parts []struct {
		Name  string  `json:"name"`
		Value string  `json:"value"`
		File  *string `json:"file"`
		Size  int     `json:"size"`
		Count int     `json:"count"`
	} `json:"parts"`
	Status   int            `json:"status"`
	Reaction jsontext.Value `json:"reaction"`
}

func readFormTable(t *testing.T) sharedFormTable {
	t.Helper()
	var table sharedFormTable
	readShared(t, "forms.json", &table)
	return table
}

type tableInput struct {
	Case  string
	Email string
	Age   int
	Items []struct{ Quantity int }
}

// formTable answers by its Case as the shared table says.
var formTable = NewForm("formsTable", func(cx *Cx, in tableInput) error {
	switch in.Case {
	case "redirect":
		cx.Redirect("/welcome")
	case "invalid":
		return errors.Join(Invalid("", "try again"), Invalid("Email", "is taken"))
	case "fail":
		cx.Fail(http.StatusForbidden)
	case "error":
		return errors.New("db down")
	case "stay":
		cx.Stay()
	case "stay keep":
		cx.Stay(KeepValues)
	case "stay with events":
		cx.Emit("app:added", "Ann")
		cx.Stay()
	case "stay with refresh":
		cx.Refresh(tableItems)
		cx.Stay()
	case "shown again":
		in.Email = "shown@example.com"
		return Again(in)
	case "row error":
		return Invalid("Items.1.Quantity", "must be positive")
	}
	return nil
})

// tableItems is the shard the table's stay with refresh names.
var tableItems = NewShard0("items", func() templ.Component { return text("items") })

// tablePage shows the table form's errors and the submitted email.
var tablePage = Page(func(*http.Request) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		v := ref.FormValues(ctx, formTable, tableInput{Email: "initial"})
		_, err := io.WriteString(w, "<p>"+ref.FormError(ctx, formTable, "")+"|"+ref.FormError(ctx, formTable, "Email")+"|"+v.Email+"</p>")
		return err
	})
})

// submit posts body to target through h as a same-origin form submission;
// runtime adds the runtime's header.
func submit(h http.Handler, target, body string, runtime bool, edit func(r *http.Request)) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, target, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	if runtime {
		r.Header.Set("X-Templstack-Request", "1")
	}
	if edit != nil {
		edit(r)
	}
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, r)
	return rw
}

func TestFormAnswersFollowTheSharedTable(t *testing.T) {
	captureCallLog(t)
	bodies := map[string]string{
		"number":            "Case=number&Age=abc",
		"unknown field":     "Case=x&Emial=x",
		"stay keep":         "Case=stay+keep",
		"stay with events":  "Case=stay+with+events",
		"stay with refresh": "Case=stay+with+refresh",
		"shown again":       "Case=shown+again&Email=ann%40example.com",
		"row error":         "Case=row+error",
	}
	for _, a := range readFormTable(t).Answers {
		if a.Server != nil && !*a.Server {
			continue
		}
		body, ok := bodies[a.Case]
		if !ok {
			body = "Case=" + a.Case + "&Email=ann%40example.com"
		}
		rw := submit(tablePage, "/forms/table?_form=formsTable", body, a.Request == "runtime", nil)
		what := a.Request + " " + a.Case
		if rw.Code != a.Status {
			t.Errorf("%s: status %d, want %d", what, rw.Code, a.Status)
		}
		for name, want := range a.Headers {
			got, present := rw.Header()[http.CanonicalHeaderKey(name)]
			switch {
			case want == nil && present:
				t.Errorf("%s: %s %q, want none", what, name, got)
			case want != nil && (len(got) != 1 || got[0] != *want):
				t.Errorf("%s: %s %q, want %q", what, name, got, *want)
			}
		}
		if a.Body != nil && rw.Body.String() != *a.Body {
			t.Errorf("%s: body %q, want %q", what, rw.Body, *a.Body)
		}
	}
}

// Scenario "Both sides read the limit": the server's default upload limit
// is the table's.
func TestSharedUploadLimit(t *testing.T) {
	if got := readFormTable(t).Limits["uploadBytes"]; got != render.FormUploadBytes {
		t.Errorf("uploadBytes %d, want %d", got, render.FormUploadBytes)
	}
}
