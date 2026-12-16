// Package kit holds helpers and declares nothing: its code is public.
package kit

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Badge is a helper the pages render.
func Badge() templ.Component { return templ.Text("kit.Badge") }
