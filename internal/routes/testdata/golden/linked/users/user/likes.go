package user

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Likes(user string) templ.Component { return templ.Text("user.Likes " + user) }
