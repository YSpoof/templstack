// Package team is the parameter directory /{team}, without middleware.
package team

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:param team string

//templstack:page
func Index(team string) templ.Component { return templ.Text("team.Index " + team) }
