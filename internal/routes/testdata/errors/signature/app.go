package signature

import "github.com/a-h/templ"

//templstack:page
func Home() string { return "" }

//templstack:layout
func Layout() (templ.Component, error) { return nil, nil }

//templstack:error
func Missing(path string) templ.Component { return nil }

//templstack:page
func Unnamed(int) templ.Component { return nil }

//templstack:layout
func Generic[T any]() templ.Component { return nil }

//templstack:error
func NoStatus() templ.Component { return nil }
