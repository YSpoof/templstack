package lib

import _ "github.com/yspoof/templstack/internal/routes/testdata/support"

// Card stands for the Go that templ generated from card.templ, which
// registers an expression table through the support package.
func Card() string { return "card" }
