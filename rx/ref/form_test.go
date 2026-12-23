package ref_test

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"mime/multipart"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

var refSignup = ui.NewForm("refForm.signup", func(*ui.Cx, struct{ Email string }) error { return nil })

// renderCtx returns the context of a render for a request to target, or
// outside HTTP for "".
func renderCtx(target string) context.Context {
	rc := &render.Context{}
	ctx := render.With(context.Background(), rc)
	if target != "" {
		rc.Request = httptest.NewRequest("GET", target, nil).WithContext(ctx)
	}
	return ctx
}

func formAttrs(ctx context.Context) map[string]string {
	out := map[string]string{}
	for _, kv := range ref.FormRef(ctx, refSignup).Items() {
		out[kv.Key], _ = kv.Value.(string)
	}
	return out
}

func TestFormRefAction(t *testing.T) {
	for target, want := range map[string]string{
		"/search?q=go":                     "/search?q=go&_form=refForm.signup",
		"/signup":                          "/signup?_form=refForm.signup",
		"/a%20b/c?x=1&_form=old&y=2":       "/a%20b/c?x=1&y=2&_form=refForm.signup",
		"/_templstack/shard/account.thing": "?_form=refForm.signup",
		"":                                 "?_form=refForm.signup",
		// A path a mux would have cleaned, served without one: never an
		// action of another host.
		"//evil.example/x?q=1": "?_form=refForm.signup",
		"/%5Cevil.example/x":   "/%5Cevil.example/x?_form=refForm.signup", // an escaped backslash is a segment
	} {
		a := formAttrs(renderCtx(target))
		if a["method"] != "post" || a["action"] != want {
			t.Errorf("%q: %v, want action %q", target, a, want)
		}
		if marker := a["data-ts-form"]; !strings.HasSuffix(marker, ` ["refForm.signup"]`) && marker != `["refForm.signup"]` {
			t.Errorf("%q: marker %q", target, marker)
		}
	}
	if recoverText(func() { ref.FormRef(renderCtx(""), "refForm.signup") }) == "" {
		t.Error("FormRef of a string did not panic")
	}
}

func TestFormCapture(t *testing.T) {
	text := func(ctx context.Context) string {
		var buf bytes.Buffer
		var c templ.Component = ref.TextRef("0000000b.0", "x", refSignup)
		if err := c.Render(ctx, &buf); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}
	ctx := renderCtx("/signup")
	if got := text(ctx); !strings.Contains(got, ` [["refForm.signup",{}]]`) {
		t.Errorf("without a submission: %q", got)
	}
	failed := render.WithFormOutcome(ctx, &render.FormOutcome{Name: "refForm.signup", Errors: map[string]string{"Email": "is taken"}})
	if got := text(failed); !strings.Contains(got, ` [["refForm.signup",{"Email":"is taken"}]]`) {
		t.Errorf("after a failure: %q", got)
	}
	other := render.WithFormOutcome(ctx, &render.FormOutcome{Name: "refForm.other", Errors: map[string]string{"Email": "x"}})
	if got := text(other); !strings.Contains(got, ` [["refForm.signup",{}]]`) {
		t.Errorf("after another form's failure: %q", got)
	}
}

// TestDerivedFormCapture: a derived value over a form, or over an instance,
// carries it as a marker does, with the errors the render shows, also
// through a second derived value.
func TestDerivedFormCapture(t *testing.T) {
	outcome := func(key string) *render.FormOutcome {
		return &render.FormOutcome{Name: "refForm.signup", Key: key, Errors: map[string]string{"Email": "is taken"}}
	}
	for _, c := range []struct {
		form any
		key  string // of the failed submission
		want string
	}{
		{refSignup, "none", `["refForm.signup",{}]`},
		{refSignup, "", `["refForm.signup",{"Email":"is taken"}]`},
		{refSignup.At("7"), "", `["refForm.signup","7",{}]`},
		{refSignup.At("7"), "7", `["refForm.signup","7",{"Email":"is taken"}]`},
	} {
		ctx := render.WithFormOutcome(renderCtx("/signup"), outcome(c.key))
		d := ref.DerivedRef(ctx, "0000000b.1", ref.FormError(ctx, c.form, "Email"), c.form)
		twice := ref.DerivedRef(ctx, "0000000b.2", d.Get()+d.Get(), d)
		var buf bytes.Buffer
		if err := ref.TextRef("0000000b.0", twice.Get(), twice).Render(ctx, &buf); err != nil {
			t.Errorf("%s: %v", c.want, err)
			continue
		}
		if got := buf.String(); !strings.Contains(got, `"=","0000000b.1",[`+c.want+`]`) {
			t.Errorf("%q, want the capture %s", got, c.want)
		}
	}
}

// TestFormErrorUnknownField: a field name the form does not have, as a
// shared component may pass in a variable, reads "" like a field without
// an error; browser/test/form.test.mjs checks the browser's side.
func TestFormErrorUnknownField(t *testing.T) {
	failed := render.WithFormOutcome(renderCtx("/signup"), &render.FormOutcome{Name: "refForm.signup", Errors: map[string]string{"Email": "is taken"}})
	for _, name := range []string{"Emial", "toString", "__proto__", "Email.City"} {
		if got := ref.FormError(failed, refSignup, name); got != "" {
			t.Errorf("FormError(%q) = %q, want \"\"", name, got)
		}
	}
}

type refUploadInput struct {
	Title  string
	Avatar *multipart.FileHeader
}

var (
	refUpload    = ui.NewForm("refForm.upload", func(*ui.Cx, refUploadInput) error { return nil })
	refUploadBig = ui.NewForm("refForm.uploadBig", func(*ui.Cx, refUploadInput) error { return nil }, ui.UploadLimit(64<<20))
)

// attrsHTML writes the attributes of form in a render outside HTTP as a
// page shows them, without the marker's token, which changes each render.
func attrsHTML(t *testing.T, form any) string {
	t.Helper()
	var out strings.Builder
	for _, kv := range ref.FormRef(renderCtx(""), form).Items() {
		fmt.Fprintf(&out, ` %s="%s"`, kv.Key, html.EscapeString(fmt.Sprint(kv.Value)))
	}
	return markerToken.ReplaceAllString(out.String(), `data-ts-form="`)
}

var markerToken = regexp.MustCompile(`data-ts-form="[A-Z0-9]+ `)

// Requirement "A form with a file field is a multipart form".
func TestFormRefMultipart(t *testing.T) {
	// Scenario "Form without a file field": as before uploads.
	if got, want := attrsHTML(t, refSignup), ` method="post" action="?_form=refForm.signup" data-ts-form="[&#34;refForm.signup&#34;]"`; got != want {
		t.Errorf("text form:\n%s\nwant\n%s", got, want)
	}
	// Scenario "Attributes of an upload form": the marker holds the limit.
	for form, want := range map[any]string{
		refUpload:    ` method="post" action="?_form=refForm.upload" enctype="multipart/form-data" data-ts-form="[&#34;refForm.upload&#34;,8388608]"`,
		refUploadBig: ` method="post" action="?_form=refForm.uploadBig" enctype="multipart/form-data" data-ts-form="[&#34;refForm.uploadBig&#34;,67108864]"`,
	} {
		if got := attrsHTML(t, form); got != want {
			t.Errorf("upload form:\n%s\nwant\n%s", got, want)
		}
	}
}
