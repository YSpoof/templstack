package view

import "github.com/yspoof/templstack/ui"

// Secret is the input of the form of the FormSecretKinds case: every field
// is sensitive, a row's too (SecretRowPasswords), each written as another
// kind of control.
type Secret struct {
	Text, Pass, Note string
	Agree            bool
	Mode, Plan       string
	Tags             []string
	Users            []SecretRow
}

// SecretRow is a row of a Secret.
type SecretRow struct {
	Text, Pass, Note string
	Agree            bool
	Mode, Plan, Tags string
}

// Secrets is the form of the FormSecretKinds case: it always fails.
var Secrets = ui.NewForm("blocks.secrets", func(cx *ui.Cx, in Secret) error { return ui.Invalid("", "x") },
	ui.Sensitive("Text", "Note", "Agree", "Mode", "Plan", "Tags"))
