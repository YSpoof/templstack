// Package shared has no pages but imports the links.
package shared

import "github.com/yspoof/templstack/internal/routes/testdata/errors/linkcycle/links"

// Code is a parameter type.
type Code string

var _ = links.Home
