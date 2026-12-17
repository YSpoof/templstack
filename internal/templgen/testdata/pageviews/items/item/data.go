package item

import "github.com/yspoof/templstack/ui"

// Tagged is how many items have the id's tags.
var Tagged = ui.NewResource2("pageviews.tagged", func(cx *ui.Cx, id int, tags []string) (int, error) { return id + len(tags), nil })
