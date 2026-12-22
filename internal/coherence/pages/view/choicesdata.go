package view

import "github.com/yspoof/templstack/ui"

// Choice is the input of the choices page: choices that must be made,
// nil until made, one of them sensitive.
type Choice struct {
	Title string
	News  *bool
	Seats *int
	Rate  *float64
	Pin   *int
}

// Choices always fails, so that every submission shows the page again
// with the input the visitor sent.
var Choices = ui.NewForm("pages.choices", func(cx *ui.Cx, in Choice) error {
	if in.News == nil {
		return ui.Invalid("News", "choose one")
	}
	return ui.Invalid("", "try again")
}, ui.Sensitive("Pin"))

// ChoicePlan is a resource's result with optional values.
type ChoicePlan struct {
	Name  string
	Trial *bool
	Seats *int
	Note  *string
	Picks []*int
}

// ChoicePlans gives a plan with every optional value set for n > 0, none for 0.
var ChoicePlans = ui.NewResource1("pages.plans", func(cx *ui.Cx, n int) (ChoicePlan, error) {
	if n == 0 {
		return ChoicePlan{Name: "none", Picks: []*int{nil}}, nil
	}
	return ChoicePlan{Name: "some", Trial: new(n > 1), Seats: new(-n), Note: new("<b>&"), Picks: []*int{new(0), nil, new(n)}}, nil
})
