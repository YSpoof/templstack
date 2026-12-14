package main

// todo is one item of the list: a struct with exported fields, so that it
// can live in state.
type todo struct {
	Title string
	Done  bool
}
