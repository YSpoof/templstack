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

// Must is the input of mustForm: a choice that must be made.
type Must struct {
	Buy          *bool
	Keep, Locked bool
	Picks        []string
}

var mustForm = ui.NewForm("pagetest.must", func(*ui.Cx, Must) error { return nil })

// Multi is the input of multiForm: multiple selects over slices, and a
// single one over Pick.
type Multi struct {
	Tags []string
	Nums []int
	Pick string
}

var multiForm = ui.NewForm("pagetest.multi", func(*ui.Cx, Multi) error { return nil })
