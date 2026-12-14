package user

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Settings asks for the directory's parameter.
//
//templstack:page
func Settings(name string) templ.Component { return templ.Text("user.Settings" + " " + name) }
