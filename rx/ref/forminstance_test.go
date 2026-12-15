package ref_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
)

// Requirements "The key of a submission" and "Wire forms of an instance":
// an instance's action carries _key after _form, its marker is
// [NAME, LIMIT, KEY], and an action never keeps a _key of the page's URL.
func TestFormRefInstance(t *testing.T) {
	for form, want := range map[any]string{
		refSignup.At("7"):      ` method="post" action="?_form=refForm.signup&amp;_key=7" data-ts-form="[&#34;refForm.signup&#34;,0,&#34;7&#34;]"`,
		refSignup.At("a b&c"):  ` method="post" action="?_form=refForm.signup&amp;_key=a+b%26c" data-ts-form="[&#34;refForm.signup&#34;,0,&#34;a b&amp;c&#34;]"`,
		refUpload.At("7"):      ` method="post" action="?_form=refForm.upload&amp;_key=7" enctype="multipart/form-data" data-ts-form="[&#34;refForm.upload&#34;,8388608,&#34;7&#34;]"`,
		refUploadBig.At("ü-1"): ` method="post" action="?_form=refForm.uploadBig&amp;_key=%C3%BC-1" enctype="multipart/form-data" data-ts-form="[&#34;refForm.uploadBig&#34;,67108864,&#34;ü-1&#34;]"`,
	} {
		if got := attrsHTML(t, form); got != want {
			t.Errorf("instance:\n%s\nwant\n%s", got, want)
		}
	}
	for target, want := range map[string]string{
		"/list?page=2":                      "/list?page=2&_form=refForm.signup&_key=7",
		"/list?_form=refForm.signup&_key=2": "/list?_form=refForm.signup&_key=7",
	} {
		if got := actionOf(renderCtx(target), refSignup.At("7")); got != want {
			t.Errorf("%q: action %q, want %q", target, got, want)
		}
	}
	// The page rendered again for a keyed submission: a keyless form's
	// action drops the submission's _key.
	if got := actionOf(renderCtx("/list?_form=refForm.signup&_key=2"), refSignup); got != "/list?_form=refForm.signup" {
		t.Errorf("keyless action %q", got)
	}
}

func actionOf(ctx context.Context, form any) string {
	for _, kv := range ref.FormRef(ctx, form).Items() {
		if kv.Key == "action" {
			return kv.Value.(string)
		}
	}
	return ""
}

// Requirement "Failure per instance without JavaScript": the outcome of a
// keyed submission is read on that instance only, in Go and in a capture
// ([NAME, KEY, ERRORS]).
func TestFormInstanceOutcome(t *testing.T) {
	failed := render.WithFormOutcome(renderCtx("/list"), &render.FormOutcome{Name: "refForm.signup", Key: "2", Errors: map[string]string{"Email": "is taken"}})
	for form, want := range map[any]string{refSignup: "", refSignup.At("1"): "", refSignup.At("2"): "is taken"} {
		if got := ref.FormError(failed, form, "Email"); got != want {
			t.Errorf("FormError(%v) = %q, want %q", form, got, want)
		}
	}
	if v := ref.FormValues(failed, refSignup.At("1"), struct{ Email string }{"init"}); v.Email != "init" {
		t.Errorf("another instance's values: %+v", v)
	}
	capture := func(ctx context.Context, form any) string {
		var buf bytes.Buffer
		var c templ.Component = ref.TextRef("0000000b.0", "x", form)
		if err := c.Render(ctx, &buf); err != nil {
			t.Fatal(err)
		}
		return buf.String()
	}
	for form, want := range map[any]string{
		refSignup:         ` [["refForm.signup",{}]]`,
		refSignup.At("1"): ` [["refForm.signup","1",{}]]`,
		refSignup.At("2"): ` [["refForm.signup","2",{"Email":"is taken"}]]`,
	} {
		if got := capture(failed, form); !strings.Contains(got, want) {
			t.Errorf("capture %q, want %q", got, want)
		}
	}
}
