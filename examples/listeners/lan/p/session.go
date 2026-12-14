package p

import (
	"context"

	"github.com/yspoof/templstack/ui"
)

// sessionState says whether the request carries a session: one the site
// started on the same host name is read here, whatever the port.
func sessionState(ctx context.Context) string {
	if ui.Session(ctx) != "" {
		return "A session is here."
	}
	return "No session."
}
