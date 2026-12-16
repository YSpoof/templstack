package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestPages renders both pages: the server masks the profile's values with
// the same functions the browser runs as they are edited.
func TestPages(t *testing.T) {
	client := uitest.New(t, Handler())
	for path, wants := range map[string][]string{
		"/signup": {`<input type="text" class="cpf" inputmode="numeric" value="">`, `<input type="tel" class="phone" value="">`},
		"/profile": {
			`<input type="text" class="cpf" inputmode="numeric" value="123.456.789-09">`,
			`<input type="tel" class="phone" value="(11) 98765-4321">`,
			`<output class="saved">123.456.789-09, (11) 98765-4321</output>`,
		},
	} {
		answer := client.Get(path)
		if answer.Status != http.StatusOK {
			t.Fatalf("GET %s: status %d", path, answer.Status)
		}
		page := answer.Clean()
		for _, want := range wants {
			if !strings.Contains(page, want) {
				t.Errorf("GET %s lacks %s:\n%s", path, want, page)
			}
		}
	}
}
