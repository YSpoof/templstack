package uitest

import (
	"net/http"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// Cookie reads the flash's cookie as the server does: a value sealed by
// this process for the cookie's own name reads as kind:text, an unsealed
// one or one sealed for the other form of the name as "".
func TestFlashCookieAsTheServerReadsIt(t *testing.T) {
	defer render.SwitchDev(false)()
	c := New(t, fixture.App())
	c.SetCookie("flash", "success:Hi")
	if got := c.Cookie("flash"); got != "success:Hi" {
		t.Errorf("sealed: %q", got)
	}
	other, err := link.TestCookie("flash", "success:Hi", true)
	if err != nil || other.Name != "flash" {
		t.Fatalf("the plain form: %v %v", other, err)
	}
	for name, value := range map[string]string{"unsealed": "success%3AHi", "sealed for flash": other.Value} {
		c.jar.SetCookies(c.pageURL("/"), []*http.Cookie{{Name: "__Host-flash", Value: value, Path: "/", Secure: true}})
		if got := c.Cookie("flash"); got != "" {
			t.Errorf("%s: %q", name, got)
		}
	}
}
