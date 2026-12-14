package c

import (
	"example.com/go-shortid"
	"example.com/gofrs/uuid/v5"
	"example.com/sqids-go"
	"gopkg.in/yaml.v3"

	"github.com/a-h/templ"
)

var _ = uuid.UUID{}
var _ = yaml.Node{}
var _ shortid.ID
var _ sqids.ID

//templstack:page
func Page(v shortid.ID) templ.Component { return nil }
