// Package bindreads has views that bind fields of resource results by
// name: the browser reads and writes those fields.
package bindreads

import "github.com/yspoof/templstack/ui"

// Task is a row of the list.
type Task struct {
	Key  int
	Name string
	Done bool
}

// Profile is a visitor's profile.
type Profile struct {
	Name  string
	Email string
}

var tasks = ui.NewResource0("bindreads.tasks", func(cx *ui.Cx) ([]Task, error) { return nil, nil })

var profile = ui.NewResource0("bindreads.profile", func(cx *ui.Cx) (Profile, error) { return Profile{}, nil })

// Note is read whole by nothing but a binding of one field.
type Note struct {
	Text  string
	Extra string
}

var note = ui.NewResource0("bindreads.note", func(cx *ui.Cx) (Note, error) { return Note{}, nil })
