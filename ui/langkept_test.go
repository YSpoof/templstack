package ui

import (
	"context"
	"strings"
	"testing"
)

// A tag Lang refuses panics with the whole message and leaves the
// language set before it: the document keeps lang="pt-BR".
func TestLangKeptAfterInvalid(t *testing.T) {
	setStyles(t, "")
	setLang(t, "pt-BR")
	func() {
		defer func() {
			want := `ui.Lang: "pt_BR" is not a BCP 47 language tag: subtags of 1 to 8 letters or digits joined by hyphens, at most 35 characters`
			if r := recover(); r != want {
				t.Errorf("panic %v, want %q", r, want)
			}
		}()
		Lang("pt_BR")
	}()
	var b strings.Builder
	if err := Document(text("")).Render(context.Background(), &b); err != nil || !strings.HasPrefix(b.String(), `<!DOCTYPE html><html lang="pt-BR"><head>`) {
		t.Errorf("%v\n%s", err, b.String())
	}
}
