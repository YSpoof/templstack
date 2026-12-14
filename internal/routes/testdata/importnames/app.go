// Package importnames takes parameter types from imports whose package
// names differ from the last element of their paths. It is generated only,
// not compiled: the imported modules do not exist.
package importnames

import (
	"example.com/go-shortid"
	"example.com/gofrs/uuid/v5"
	"example.com/sqids-go"
	"gopkg.in/yaml.v3"

	"github.com/a-h/templ"
)

//templstack:page
func Home() templ.Component { return nil }
