package ownedup

import (
	"net/http"
	"time"

	"github.com/yspoof/templstack/ui"
)

// Items is a stream of the owner's items, one, two and three; any other
// viewer gets 404 from the function's own check, before the first value.
var Items = ui.NewStream0("ownedup.items", func(cx *ui.Cx, send func(string) error) error {
	if !Owns(cx) {
		cx.Fail(http.StatusNotFound)
		return nil
	}
	for _, item := range []string{"one", "two", "three"} {
		if err := send(item); err != nil {
			return err
		}
	}
	return nil
})

// Writer is a resource that writes where a read may not: its function sets
// a cookie, which a resource's function never does.
var Writer = ui.NewResource0("ownedup.writer", func(cx *ui.Cx) (string, error) {
	ui.SetCookie(cx, "seen", "1", time.Hour)
	return "wrote", nil
})
