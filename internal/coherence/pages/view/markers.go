package view

// Editor is the struct state the markers page binds field by field.
type Editor struct {
	Name  string
	Age   int
	Score float64
	Admin bool
	Bio   string
	Color string
}

// Line is a row of the markers page, bound by key.
type Line struct {
	Key  int
	Note string
	Qty  int
	Done bool
}
