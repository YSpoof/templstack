package switchstmt

// firstSet returns the first non-empty of two texts, from a switch.
func firstSet(a, b string) string {
	switch {
	case a != "":
		return a
	case b != "":
		return b
	}
	return "none"
}
