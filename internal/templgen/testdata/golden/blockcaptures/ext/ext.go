// Package ext is another package of the module, whose function bodies a
// block's read check does not follow.
package ext

type Contact struct {
	Name  string
	Email string
}

// Mail reads the contact's email.
func Mail(c Contact) string { return c.Email }
