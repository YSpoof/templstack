package view

import "github.com/yspoof/templstack/ui"

// Team is the input of the form of the FormRowSecrets case: Pin, a field of
// a row, is written as a password input (TeamPasswords), which makes it
// sensitive in every row.
type Team struct{ Users []TeamUser }

// TeamUser is a row of a Team.
type TeamUser struct{ Name, Pin string }

// Teams is the form of the FormRowSecrets case.
var Teams = ui.NewForm("blocks.team", func(cx *ui.Cx, in Team) error { return nil })
