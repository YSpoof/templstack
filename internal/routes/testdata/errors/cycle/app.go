package cycle

import "github.com/a-h/templ"

// Card is shared, but in the root package.
func Card() templ.Component { return nil }
