package view

// Named types based on the scalars, which text and attributes write as
// their underlying values.
type (
	Label string
	Count int
	Ratio float64
	Flag  bool
)

// count takes the length of a list of members, reading none of their fields.
func count(members []Member) int { return len(members) }
