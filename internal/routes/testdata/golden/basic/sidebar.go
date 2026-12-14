package basic

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Sidebar is a component, not a page: its file adds no URL.
func Sidebar() templ.Component { return nil }
