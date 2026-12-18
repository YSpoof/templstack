package ui

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
)

type renameInput struct{ Title string }

var (
	renameMu   sync.Mutex
	renameKeys []string // the keys the function read, in order
	formRename = NewForm("uiFormInstance.rename", func(cx *Cx, in renameInput) error {
		renameMu.Lock()
		renameKeys = append(renameKeys, cx.FormKey())
		renameMu.Unlock()
		if in.Title == "" {
			return Invalid("Title", "is required")
		}
		return nil
	})
)

// lastRenameKey returns the key the function read last, and how many runs
// there were.
func lastRenameKey() (string, int) {
	renameMu.Lock()
	defer renameMu.Unlock()
	if len(renameKeys) == 0 {
		return "", 0
	}
	return renameKeys[len(renameKeys)-1], len(renameKeys)
}

// Requirement "Keys of instances".
func TestFormAt(t *testing.T) {
	for what, key := range map[string]string{
		"empty":   "",
		"control": "a\nb",
	} {
		mustPanic(t, what, func() { formRename.At(key) }, `form "uiFormInstance.rename": At: the key`)
	}
	if msg := mustPanic(t, "a long key", func() { formRename.At(strings.Repeat("k", 1<<20)) }); len(msg) > 200 {
		t.Errorf("the panic for a 1 MiB key is %d bytes", len(msg))
	}
	mustPanic(t, "At twice", func() { formRename.At("1").At("2") }, `form "uiFormInstance.rename": At on the instance "1"`)
	for _, key := range []string{"1", "a b", "ü", strings.Repeat("k", 128), "<x>&\"'"} {
		f := formRename.At(key)
		if name, got, ok := render.FormOf(f); !ok || name != "uiFormInstance.rename" || got != key {
			t.Errorf("At(%q): %q %v %q", key, name, ok, got)
		}
	}
	if _, key, _ := render.FormOf(formRename); key != "" {
		t.Error("a keyless form has a key")
	}
	if formRename.At("1") != formRename.At("1") || formRename.At("1") == formRename.At("2") || formRename.At("1") == formRename {
		t.Error("instances compare by name and key")
	}
}

// renamePage shows the error and the value of three instances: the form
// itself and those of the keys 1 and 2.
func renamePage() http.Handler {
	return Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			for _, f := range []Form[renameInput]{formRename, formRename.At("1"), formRename.At("2")} {
				v := ref.FormValues(ctx, f, renameInput{Title: "init"})
				if _, err := fmt.Fprintf(w, "<p>%s|%s</p>", ref.FormError(ctx, f, "Title"), v.Title); err != nil {
					return err
				}
			}
			return nil
		})
	})
}

// Requirements "The key of a submission", "The key is input" and "Failure
// per instance without JavaScript".
func TestFormInstanceSubmission(t *testing.T) {
	page := renamePage()
	// Without JavaScript: the page rendered again shows the error and the
	// input on the submitting instance only.
	rw := submit(page, "/list?_form=uiFormInstance.rename&_key=2", "Title=", false, nil)
	if want := "<p>|init</p><p>|init</p><p>is required|</p>"; rw.Code != 422 || !strings.Contains(rw.Body.String(), want) {
		t.Errorf("keyed failure: %d %q, want %q", rw.Code, rw.Body, want)
	}
	if key, _ := lastRenameKey(); key != "2" {
		t.Errorf("cx.FormKey() = %q", key)
	}
	rw = submit(page, "/list?_form=uiFormInstance.rename", "Title=", false, nil)
	if want := "<p>is required|</p><p>|init</p><p>|init</p>"; rw.Code != 422 || !strings.Contains(rw.Body.String(), want) {
		t.Errorf("keyless failure: %d %q, want %q", rw.Code, rw.Body, want)
	}
	if key, _ := lastRenameKey(); key != "" {
		t.Errorf("keyless cx.FormKey() = %q", key)
	}
	// In place: the answer is the one submission's.
	rw = submit(page, "/list?_form=uiFormInstance.rename&_key=1", "Title=", true, nil)
	if rw.Code != 422 || rw.Body.String() != `{"errors":{"Title":"is required"}}` {
		t.Errorf("in place: %d %q", rw.Code, rw.Body)
	}
	// The default destination drops _key with _form.
	rw = submit(page, "/list?page=2&_form=uiFormInstance.rename&_key=%C3%BC", "Title=x", false, nil)
	if key, _ := lastRenameKey(); rw.Code != http.StatusSeeOther || rw.Header().Get("Location") != "/list?page=2" || key != "ü" {
		t.Errorf("success: %d %q, key %q", rw.Code, rw.Header().Get("Location"), key)
	}
	// A _key no instance can have is a 400, before the function.
	_, runs := lastRenameKey()
	for _, query := range []string{"&_key=", "&_key=1&_key=2", "&_key=%00", "&_key=%FF", "&_key=a%0Ab", "&_key=" + strings.Repeat("k", 129)} {
		for _, runtime := range []bool{false, true} {
			if rw := submit(page, "/list?_form=uiFormInstance.rename"+query, "Title=x", runtime, nil); rw.Code != http.StatusBadRequest {
				t.Errorf("%s (runtime %v): %d", query, runtime, rw.Code)
			}
		}
	}
	if _, after := lastRenameKey(); after != runs {
		t.Errorf("the function ran %d times for a bad key", after-runs)
	}
}
