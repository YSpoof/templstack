package srv

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// T is in a //templstack:server package through another file.
//
//templstack:page csr=false
func T() templ.Component { return nil }
