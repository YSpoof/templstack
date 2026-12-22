package view

import "github.com/yspoof/templstack/ui"

// Signup is the input of the form of the Forms case.
type Signup struct {
	Email string
	Agree bool
	Tags  []string
	Items []SignupItem
}

// SignupItem is a row of a signup.
type SignupItem struct{ Title string }

// Signups is the form of the Forms case.
var Signups = ui.NewForm("blocks.signup", func(cx *ui.Cx, in Signup) error { return nil }, ui.Sensitive("Email"))

// Choice is the input of the form of the FormSelects case: a select over
// each field, and radios over Must, a choice that must be made; Secret is
// sensitive.
type Choice struct {
	Yes     bool
	Count   int
	Plan    string
	Tier    string
	Late    string
	Note    string
	Must    *bool
	Tags    []string
	Nums    []int
	Rows    []ChoiceRow
	Keep    bool
	Lock    bool
	Picks   []string
	Secret  []string
	Weights []float64
}

// ChoiceRow is a row of a Choice: a choice that must be made.
type ChoiceRow struct{ Pick *bool }

// Choices is the form of the FormSelects case.
var Choices = ui.NewForm("blocks.choice", func(cx *ui.Cx, in Choice) error { return nil }, ui.Sensitive("Secret"))

// Settings is what the FormLocks case is given: whether its box is
// editable.
type Settings struct{ Editable bool }
