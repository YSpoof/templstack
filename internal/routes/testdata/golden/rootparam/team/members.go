// Package team is a directory parameter at the top of the tree.
package team

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:param team string

// Members is not in conflict with posts.Members: that one is more specific.
//
//templstack:page
func Members(team string) templ.Component { return templ.Text("team.Members " + team) }
