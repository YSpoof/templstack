package ref_test

import (
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// The forms of the marker of a form that declares the shards it refreshes
// (ui.Refreshes).
var (
	refRefreshList = ui.NewShard0("refForm.list", func() templ.Component { return templ.Raw("") })
	refRefreshes   = ui.NewForm("refForm.refreshes", func(*ui.Cx, struct{ Name string }) error { return nil }, ui.Refreshes(refRefreshList))
	refRefreshesS  = ui.NewForm("refForm.refreshesSensitive", func(*ui.Cx, struct{ Name, Password string }) error { return nil },
		ui.Sensitive("Password"), ui.Refreshes(refRefreshList))
)

// Scenario "Form marker": [NAME, LIMIT, KEY, FIELDS, SENSITIVE, SHARDS],
// FIELDS and SENSITIVE [] when the form has none.
func TestFormRefMarkerWithRefreshes(t *testing.T) {
	for _, c := range []struct {
		form any
		want string
	}{
		{refRefreshes, `["refForm.refreshes",0,"",[],[],["refForm.list"]]`},
		{refRefreshes.At("k"), `["refForm.refreshes",0,"k",[],[],["refForm.list"]]`},
		{refRefreshesS, `["refForm.refreshesSensitive",0,"",[],["Password"],["refForm.list"]]`},
	} {
		var marker string
		for _, kv := range ref.FormRef(renderCtx("/items"), c.form).Items() {
			if kv.Key == "data-ts-form" {
				marker, _ = kv.Value.(string)
			}
		}
		if !strings.HasSuffix(marker, " "+c.want) && marker != c.want {
			t.Errorf("marker %q, want %s", marker, c.want)
		}
	}
}
