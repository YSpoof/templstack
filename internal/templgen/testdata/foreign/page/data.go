package page

import "github.com/yspoof/templstack/ui"

// favorite is the procedure Favs passes to kit.Fav.
var favorite = ui.NewProc1("foreignpage.favorite", func(cx *ui.Cx, id string) string { return id })
