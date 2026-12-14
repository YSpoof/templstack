// Package bindat binds the fields of the rows of a slice signal by key.
package bindat

// Row is a row of an order: Key keys it.
type Row struct {
	Key   int
	Note  string
	Cost  string
	Qty   int
	Price float64
	Done  bool
}

// Tag is a row with a string key.
type Tag struct {
	Key  string
	Name string
}
