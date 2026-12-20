package genericbindat

import . "github.com/yspoof/templstack/rx"

type Row struct {
	Key  int
	Note string
	Tags []string
	Done bool
}

type Keyless struct{ Note string }

type Tag struct {
	Key  string
	Done bool
}

// Options is a shared component's options, generic over its row type.
type Options[T any, R any] struct {
	Rows  Signal[[]R]
	Key   int
	Label T
}
