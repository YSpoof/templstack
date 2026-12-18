package view

import (
	"strings"

	"github.com/yspoof/templstack/ui"
)

// RowNames returns the names of q, separated by spaces, which PageRowKeys
// lists.
var RowNames = ui.NewResource1("pages.rowNames", func(cx *ui.Cx, q string) ([]string, error) { return strings.Fields(q), nil })
