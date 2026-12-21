package inlinequerypos

// first returns n rows.
func first(n int) []string {
	var out []string
	for i := 0; i < n; i++ {
		out = append(out, "r")
	}
	return out
}
