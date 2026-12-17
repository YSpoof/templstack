package number

import (
	"strconv"
	"strings"

	"github.com/yspoof/templstack/ui"
)

// Joined writes a page's parameters back.
var Joined = ui.NewResource3("pages.joined", func(cx *ui.Cx, s string, n int, tags []string) (string, error) {
	return s + "|" + strconv.Itoa(n) + "|" + strings.Join(tags, ","), nil
})
