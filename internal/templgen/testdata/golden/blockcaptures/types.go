// Package blockcaptures holds blocks over values that are not state: a block
// puts every value it captures into the page, so one whose struct fields it
// does not show stops.
package blockcaptures

import (
	"github.com/yspoof/templstack/internal/templgen/testdata/golden/blockcaptures/ext"
	"github.com/yspoof/templstack/rx"
)

type User struct {
	Name   string
	Email  string
	Admin  bool
	Team   string
	Phone  string
	Office string
	Desk   int
}

// Card is a view type: only what a list shows.
type Card struct {
	Name string
}

type Owner struct {
	Name  string
	Email string
}

type Project struct {
	Title string
	Owner Owner
}

type secret struct {
	Name  string
	token string
}

type tagged struct {
	Name string `json:"name"`
}

var (
	users    = []User{{Name: "ann", Email: "ann@example.com", Admin: true}}
	cards    = []Card{{Name: "ann"}}
	projects = []Project{{Title: "x", Owner: Owner{Name: "ann", Email: "ann@example.com"}}}
	byName   = map[string]Card{"ann": {Name: "ann"}}
	secrets  = []secret{{Name: "a", token: "t"}}
	tags     = []tagged{{Name: "a"}}
)

func names(list []User) int { return len(list) }

var (
	owners   = []Owner{{Name: "ann", Email: "ann@example.com"}}
	first    = Owner{Name: "ann"}
	contacts = []ext.Contact{{Name: "ann", Email: "ann@example.com"}}
)

// filter returns the users whose name is q; it reads Name only.
func filter(list []User, q string) []User {
	var out []User
	for _, u := range list {
		if u.Name == q {
			out = rx.Append(out, u)
		}
	}
	return out
}

// filterCards is filter over the view type.
func filterCards(list []Card, q string) []Card {
	var out []Card
	for _, c := range list {
		if c.Name == q {
			out = rx.Append(out, c)
		}
	}
	return out
}

// contact reads the owner's email in its body.
func contact(o Owner) string { return o.Email }

// score reads the user's name only.
func score(u User) int { return len(u.Name) }

type Resident struct {
	Name  string
	Email string
	Home  Address
}

type Address struct {
	Street string
	City   string
}

var residents = []Resident{{Name: "ann", Email: "ann@example.com", Home: Address{Street: "x", City: "y"}}}
