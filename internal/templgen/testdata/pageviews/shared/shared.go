// Package shared holds a resource of another package than the pages'.
package shared

import "github.com/yspoof/templstack/ui"

// Items is the count of items.
var Items = ui.NewResource0("pageviews.shared.items", func(cx *ui.Cx) (int, error) { return 2, nil })
