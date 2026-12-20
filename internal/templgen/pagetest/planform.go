package pagetest

import "github.com/yspoof/templstack/ui"

// Plan is the input of planForm.
type Plan struct{ Plan, Note string }

var planForm = ui.NewForm("pagetest.plan", func(*ui.Cx, Plan) error { return nil })

// Choice is the input of choiceForm: a select over each.
type Choice struct {
	Yes   bool
	Count int
	Plan  string
	Tier  string
}

var choiceForm = ui.NewForm("pagetest.choice", func(*ui.Cx, Choice) error { return nil })
