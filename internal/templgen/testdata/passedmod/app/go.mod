module example.com/passedapp

go 1.27

require (
	example.org/widgets v0.0.0
	github.com/a-h/templ v0.3.1118
	github.com/yspoof/templstack v0.0.0
)

replace (
	example.org/widgets => ../widgets
	github.com/yspoof/templstack => ../../../../..
)
