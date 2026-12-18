module example.com/staledeclapp

go 1.27

require (
	example.org/staledeclwidgets v0.0.0
	github.com/a-h/templ v0.3.1118
	github.com/yspoof/templstack v0.0.0
)

replace (
	example.org/staledeclwidgets => ../widgets
	github.com/yspoof/templstack => ../../../../..
)
