// Package resources reads resources in every place of a template: the
// reads the browser follows are written with a consumer's context, the
// reads the server alone makes are not.
package resources

import "github.com/yspoof/templstack/ui"

// Row is a view type: a block over a resource's result shows its fields.
type Row struct {
	ID, Title string
}

// Account is a resource's result with a field no block shows: a resource
// read publishes its whole result, by the author's act of reading it where
// the browser follows it.
type Account struct {
	Name, Email string
}

// The resources are never served: the package is generated, not run.
var (
	posts   = ui.NewResource1("templgenTest.posts", func(cx *ui.Cx, page int) ([]Row, error) { return nil, nil })
	stats   = ui.NewResource0("templgenTest.stats", func(cx *ui.Cx) (int, error) { return 0, nil })
	price   = ui.NewResource1("templgenTest.price", func(cx *ui.Cx, id string) (float64, error) { return 0, nil })
	account = ui.NewResource0("templgenTest.account", func(cx *ui.Cx) (Account, error) { return Account{}, nil })
)

// Profile's Bio is read only in a handler: read in the file all the same.
type Profile struct {
	Name, Bio string
}

// Team holds a slice of structs: Member.Email is read nowhere.
type Team struct {
	Name    string
	Members []Member
}

// Member is a member of a team.
type Member struct {
	Name, Email string
}

// Card is handed whole to a procedure in a handler: every field counts.
type Card struct {
	Title, Secret string
}

var (
	profile = ui.NewResource0("templgenTest.profile", func(cx *ui.Cx) (Profile, error) { return Profile{}, nil })
	team    = ui.NewResource0("templgenTest.team", func(cx *ui.Cx) (Team, error) { return Team{}, nil })
	card    = ui.NewResource0("templgenTest.card", func(cx *ui.Cx) (Card, error) { return Card{}, nil })
	keep    = ui.NewProc1("templgenTest.keep", func(cx *ui.Cx, c Card) string { return c.Title })
)
