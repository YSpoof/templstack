package run

// Optional strings: a page's *string parameter, nil when the address leaves
// it out. Translated code holds one as null or its string; it compares it
// with nil, dereferences it, panicking for nil as Go does, and passes it on.

// OptionalText gives the value after a nil check, or a default.
func OptionalText(p *string) string {
	s := "none"
	if p != nil {
		s = "some " + *p
	}
	return s
}

// OptionalPresent compares with nil, nil on either side.
func OptionalPresent(p *string) []bool { return []bool{p != nil, nil != p, p == nil, nil == p} }

// OptionalDeref dereferences without a check: nil panics.
func OptionalDeref(p *string) string { return *p }

// OptionalPass passes the value and nil to a function that takes an
// optional string.
func OptionalPass(p *string) string { return optionalOr(p, "a") + "|" + optionalOr(nil, "b") }

// OptionalLocal holds the value in variables: the zero value is nil.
func OptionalLocal(p *string) string {
	var q *string
	before := OptionalText(q)
	q = p
	r := q
	return before + "|" + OptionalText(r)
}

// OptionalBack returns an optional string from a function.
func OptionalBack(p *string) string {
	return OptionalText(optionalSame(p)) + "|" + OptionalText(optionalNone())
}

func optionalOr(p *string, def string) string {
	if p != nil {
		return *p
	}
	return def
}

func optionalSame(p *string) *string { return p }

func optionalNone() *string { return nil }
