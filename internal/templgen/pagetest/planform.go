package pagetest

import "github.com/yspoof/templstack/ui"

// Plan is the input of planForm.
type Plan struct{ Plan, Note string }

var planForm = ui.NewForm("pagetest.plan", func(*ui.Cx, Plan) error { return nil })
