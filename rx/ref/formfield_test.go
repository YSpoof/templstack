package ref_test

import (
	"context"
	"fmt"
	"html"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

type refFieldInput struct {
	Name     string
	Age      int
	Terms    bool
	Plan     string
	Password string
	Address  struct{ City string }
	Items    []struct{ Qty int }
}

var refField = ui.NewForm("refForm.field", func(*ui.Cx, refFieldInput) error { return nil }, ui.Sensitive("Password"))

// fieldHTML writes the attributes of the field path of form as a page shows
// them, without the marker's token, which changes each render.
func fieldHTML(ctx context.Context, form any, path, kind string, own any) string {
	var out strings.Builder
	for _, kv := range ref.FormField(ctx, form, path, kind, own).Items() {
		switch v := kv.Value.(type) {
		case bool:
			if v {
				fmt.Fprintf(&out, " %s", kv.Key)
			}
		default:
			fmt.Fprintf(&out, ` %s="%s"`, kv.Key, html.EscapeString(fmt.Sprint(v)))
		}
	}
	return fieldToken.ReplaceAllString(out.String(), `data-ts-field="`)
}

var fieldToken = regexp.MustCompile(`data-ts-field="[A-Z0-9]+ `)

// failedField returns ctx carrying a failed submission of the instance key
// of refField with input in and errs.
func failedField(t *testing.T, key string, in refFieldInput, errs map[string]string) context.Context {
	t.Helper()
	fields, _ := render.FormSpec("refForm.field")
	return render.WithFormOutcome(renderCtx("/signup"), &render.FormOutcome{Name: "refForm.field", Key: key, Input: render.Shown(reflect.ValueOf(in), fields), Errors: errs})
}

// Requirements "Field attributes" and "Values written by Field".
func TestFormField(t *testing.T) {
	// marker is the field marker of path whose form capture is capture,
	// the instance key's.
	marker := func(capture, key, path string) string {
		id := render.FormErrorID("refForm.field", key, path)
		return ` data-ts-field="` + html.EscapeString(`[`+capture+`,"`+path+`","`+id+`"]`) + `"`
	}
	none := `["refForm.field",{}]`
	shown := `["refForm.field",{"Items.0.Qty":"too many","Name":"is taken"}]`
	in := refFieldInput{Name: "Ann", Age: 42, Terms: true, Plan: "pro", Password: "hunter2"}
	in.Address.City = "Lisbon"
	in.Items = append(in.Items, struct{ Qty int }{3})
	failed := failedField(t, "", in, map[string]string{"Name": "is taken", "Items.0.Qty": "too many"})
	invalid := func(path string) string {
		return ` aria-invalid="true" aria-describedby="` + render.FormErrorID("refForm.field", "", path) + `"`
	}
	for _, test := range []struct {
		what string
		ctx  context.Context
		path string
		kind string
		own  any
		want string
	}{
		{"no submission", renderCtx("/signup"), "Name", "value", "", ` name="Name"` + marker(none, "", "Name")},
		{"no submission, checkbox", renderCtx("/signup"), "Terms", "checked", "on", ` name="Terms"` + marker(none, "", "Terms")},
		{"text with an error", failed, "Name", "value", "", ` name="Name" value="Ann"` + invalid("Name") + marker(shown, "", "Name")},
		{"number without an error", failed, "Age", "value", "", ` name="Age" value="42"` + marker(shown, "", "Age")},
		{"nested", failed, "Address.City", "value", "", ` name="Address.City" value="Lisbon"` + marker(shown, "", "Address.City")},
		{"row", failed, "Items.0.Qty", "value", "", ` name="Items.0.Qty" value="3"` + invalid("Items.0.Qty") + marker(shown, "", "Items.0.Qty")},
		{"checkbox", failed, "Terms", "checked", "on", ` name="Terms" checked` + marker(shown, "", "Terms")},
		{"radio chosen", failed, "Plan", "checked", "pro", ` name="Plan" checked` + marker(shown, "", "Plan")},
		{"radio not chosen", failed, "Plan", "checked", "free", ` name="Plan"` + marker(shown, "", "Plan")},
		{"own value wins", failed, "Name", "", "", ` name="Name"` + invalid("Name") + marker(shown, "", "Name")},
		{"sensitive", failed, "Password", "value", "", ` name="Password"` + marker(shown, "", "Password")},
		{"another instance", failed, "Name", "value", "", ""},
	} {
		form := any(refField)
		if test.what == "another instance" {
			form, test.want = refField.At("7"), ` name="Name"`+marker(`["refForm.field","7",{}]`, "7", "Name")
		}
		if got := fieldHTML(test.ctx, form, test.path, test.kind, test.own); got != test.want {
			t.Errorf("%s:\n%s\nwant\n%s", test.what, got, test.want)
		}
	}
	// An instance's own failure.
	got := fieldHTML(failedField(t, "7", in, map[string]string{"Name": "x"}), refField.At("7"), "Name", "value", "")
	if want := ` name="Name" value="Ann" aria-invalid="true" aria-describedby="ts:refForm.field:7:Name"` + marker(`["refForm.field","7",{"Name":"x"}]`, "7", "Name"); got != want {
		t.Errorf("instance:\n%s\nwant\n%s", got, want)
	}
	if got := attrsHTML(t, refField); !strings.Contains(got, `data-ts-form="[&#34;refForm.field&#34;,0,&#34;&#34;,[],[&#34;Password&#34;]]"`) {
		t.Errorf("FormRef of a form with a sensitive field: %s", got)
	}
}

// A computed path that names no field panics, naming the form, as ErrorFor
// and Name do, rather than writing a name the server refuses.
func TestFormFieldUnknownPath(t *testing.T) {
	for _, path := range []string{"Nme", "Items", "Items.Qty", "Items.1000.Qty", ""} {
		func() {
			defer func() {
				if got := fmt.Sprint(recover()); !strings.Contains(got, `form "refForm.field": Field: `+strconv.Quote(path)+" is no field of the input") {
					t.Errorf("%q: %s", path, got)
				}
			}()
			ref.FormField(renderCtx("/signup"), refField, path, "value", "")
		}()
	}
}
