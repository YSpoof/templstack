package view

// Profile is a struct state whose fields the cases of field bindings bind.
type Profile struct {
	Name  string
	Age   int
	Score float64
	Admin bool
	Bio   string
	Color string
}

// Line is a row bound by an int key.
type Line struct {
	Key  int
	Note string
	Qty  int
	Done bool
}

// Tag is a row bound by a string key.
type Tag struct {
	Key   string
	Label string
}
