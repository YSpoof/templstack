package ui

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
)

// A form written by a render in the browser (browser/formRender.js) is the
// server's: browser/testdata/formrender.json holds each case's input and the
// server's bytes, which this test checks (UPDATE_GOLDEN=1 writes them) and
// browser/test/formRender.test.mjs compares the browser's with.

type formRenderInput struct {
	Title string
	Agree bool
	Tags  []string
	Items []struct{ Name string }
}

func formRenderOK[T any](*Cx, T) error { return nil }

var (
	formRenderPlain  = NewForm("uiFormRender.plain", formRenderOK[formRenderInput])
	formRenderUpload = NewForm("uiFormRender.upload", formRenderOK[struct {
		Title string
		Cover *multipart.FileHeader
	}], UploadLimit(1<<20))
	formRenderSecret = NewForm("uiFormRender.secret", formRenderOK[signInInput], Sensitive("Password"))
	formRenderShards = NewForm("uiFormRender.shards", formRenderOK[formRenderInput], Refreshes(refreshesList))
	formRenderRes    = NewForm("uiFormRender.res", formRenderOK[formRenderInput], Refreshes(refreshesPosts))
)

// formRenderInstance returns the instance key ("" for the form itself) of
// the form name of the table.
func formRenderInstance(t *testing.T, name, key string) any {
	switch name {
	case "uiFormRender.plain":
		return instanceOf(formRenderPlain, key)
	case "uiFormRender.upload":
		return instanceOf(formRenderUpload, key)
	case "uiFormRender.secret":
		return instanceOf(formRenderSecret, key)
	case "uiFormRender.shards":
		return instanceOf(formRenderShards, key)
	case "uiFormRender.res":
		return instanceOf(formRenderRes, key)
	case "formsDirect":
		return instanceOf(formDirect, key)
	case "uiAction.save": // formaction_test.go: a fixed action
		return instanceOf(actionSave, key)
	case "uiAction.quoted": // formactionslash_test.go: quotes in its query
		return instanceOf(actionQuoted, key)
	}
	t.Fatalf("no form %q", name)
	return nil
}

// instanceOf returns f's instance key, f itself for "".
func instanceOf[T any](f Form[T], key string) any {
	if key == "" {
		return f
	}
	return f.At(key)
}

type formRenderTable struct {
	About string `json:"about"`
	Token string `json:"token"`
	Forms []struct {
		Name       string         `json:"name"`
		Descriptor jsontext.Value `json:"descriptor"`
	} `json:"forms"`
	Attrs []struct {
		Form   string `json:"form"`
		Key    string `json:"key"`
		Target string `json:"target"`
		HTML   string `json:"html"`
	} `json:"attrs"`
	Fields []struct {
		Form string `json:"form"`
		Key  string `json:"key"`
		Path string `json:"path"`
		Kind string `json:"kind"`
		// Hints are the ids of ui.DescribedBy; Errors, when set, those of
		// a failed submission of the instance the page shows, which sent
		// nothing (uiFormRender.plain only).
		Hints  []string          `json:"hints,omitzero"`
		Errors map[string]string `json:"errors,omitzero"`
		HTML   string            `json:"html"`
	} `json:"fields"`
	ErrorFor []struct {
		Form  string `json:"form"`
		Key   string `json:"key"`
		Path  string `json:"path"`
		Quiet bool   `json:"quiet"`
		HTML  string `json:"html"`
	} `json:"errorFor"`
}

func TestFormRenderTable(t *testing.T) {
	const file = "../browser/testdata/formrender.json"
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var table formRenderTable
	if err := json.Unmarshal(data, &table, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	update := os.Getenv("UPDATE_GOLDEN") == "1"
	// check compares got, with the render's token as the table's, with
	// *want, which an update sets.
	check := func(label, got string, want *string) {
		t.Helper()
		if update {
			*want = got
		} else if got != *want {
			t.Errorf("%s:\n got %q\nwant %q", label, got, *want)
		}
	}
	for i, f := range table.Forms {
		raw, err := json.Marshal(render.DescribeForm(f.Name).Wire(), json.FormatNilSliceAsNull(true))
		if err != nil {
			t.Fatal(err)
		}
		got := string(raw)
		written := f.Descriptor.Clone()
		_ = written.Compact() // the multiline form an update writes
		want := string(written)
		check(f.Name, got, &want)
		table.Forms[i].Descriptor = jsontext.Value(want)
	}
	for i, c := range table.Attrs {
		got := renderSpread(t, c.Target, "form", table.Token, func(ctx context.Context) templ.Attributer {
			return ref.FormRef(ctx, formRenderInstance(t, c.Form, c.Key))
		})
		check(c.Form+" "+c.Key, got, &table.Attrs[i].HTML)
	}
	for i, c := range table.Fields {
		got := renderSpread(t, "/", "input", table.Token, func(ctx context.Context) templ.Attributer {
			if c.Errors != nil {
				ctx = render.WithFormOutcome(ctx, &render.FormOutcome{Name: c.Form, Key: c.Key, Input: reflect.ValueOf(formRenderInput{}), Errors: c.Errors, Texts: map[string][]string{}})
			}
			return ref.FormField(ctx, formRenderInstance(t, c.Form, c.Key), c.Path, c.Kind, "", c.Hints...)
		})
		check(c.Form+" "+c.Key+" "+c.Path, got, &table.Fields[i].HTML)
	}
	for i, c := range table.ErrorFor {
		got := renderSpread(t, "/", "p", table.Token, func(context.Context) templ.Attributer {
			attrs := formRenderInstance(t, c.Form, c.Key).(interface{ ErrorFor(string) templ.Attributes }).ErrorFor(c.Path)
			if c.Quiet {
				// As templstack generate writes it beside a role.
				return templ.Attributes{"id": attrs["id"]}
			}
			return attrs
		})
		check(c.Form+" "+c.Path, got, &table.ErrorFor[i].HTML)
	}
	if update {
		out, err := json.Marshal(table, jsontext.Multiline(true), jsontext.WithIndent(" "))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, append(out, '\n'), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// renderSpread renders the attributes attrs returns on element, in a render
// of the page at target, with the render's token written as token.
func renderSpread(t *testing.T, target, element, token string, attrs func(ctx context.Context) templ.Attributer) string {
	t.Helper()
	r := httptest.NewRequest("GET", "http://example.test"+target, nil)
	rc := &render.Context{}
	ctx := render.With(r.Context(), rc)
	rc.Request = r.WithContext(ctx)
	var b strings.Builder
	if err := templruntime.RenderAttributes(ctx, &b, &b, element, attrs(ctx)); err != nil {
		t.Fatal(err)
	}
	return strings.ReplaceAll(b.String(), rc.Token(), token)
}
