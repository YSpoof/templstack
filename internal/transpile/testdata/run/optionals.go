package run

// Optional values: *bool, *int, *float64 and *string anywhere a value
// goes, a struct field, a slice element, a parameter and a result.
// Translated code holds one as null or its scalar; it compares it with nil,
// dereferences it, panicking for nil as Go does, and passes it on.

// Choice is a form's input whose choices must be made: nil until made.
type Choice struct {
	Title string
	News  *bool
	Count *int
	Rate  *float64
	Note  *string
}

// ChoiceRead reads every field after a nil check.
func ChoiceRead(c Choice) []bool {
	return []bool{
		c.News == nil, c.News != nil && *c.News,
		c.Count != nil && *c.Count == 3, c.Count != nil && *c.Count < 0,
		c.Rate != nil && *c.Rate > 1, c.Note != nil && *c.Note == "",
	}
}

// ChoiceBack returns the struct, a copy of it and one built from its
// fields: the optional fields travel as they are.
func ChoiceBack(c Choice) []Choice {
	d := c
	e := Choice{Title: "e", News: c.News, Count: c.Count}
	return []Choice{c, d, e}
}

// ChoiceZero builds structs whose optional fields are left out or
// declared: the zero value is nil.
func ChoiceZero(c Choice) []Choice {
	var z Choice
	w := Choice{Title: c.Title}
	return []Choice{z, w, {}}
}

// ChoiceAssign gives locals optional values: nil, another's, a result.
func ChoiceAssign(c Choice) []Choice {
	var news *bool
	count := c.Count
	note := c.Note
	note = optionalNote(c)
	news = nil
	return []Choice{{Title: "d", News: news, Count: count}, {Note: note, News: nil}}
}

// ChoiceDeref dereferences News without a check: nil panics.
func ChoiceDeref(c Choice) bool { return *c.News }

// ChoiceDerefInt dereferences Count without a check: nil panics.
func ChoiceDerefInt(c Choice) int { return *c.Count + 1 }

// ChoiceText shows each field as a text, "-" for nil.
func ChoiceText(c Choice) string {
	s := c.Title
	if c.News != nil {
		if *c.News {
			s += "|yes"
		} else {
			s += "|no"
		}
	} else {
		s += "|-"
	}
	if c.Note != nil {
		s += "|" + *c.Note
	}
	return s
}

// OptionalInts walks a slice of optional ints: its length, how many are
// nil and the sum of the others.
func OptionalInts(ps []*int) []int {
	nils := 0
	sum := 0
	for _, p := range ps {
		if p == nil {
			nils++
			continue
		}
		sum += *p
	}
	return []int{len(ps), nils, sum}
}

// OptionalIntsBack returns the slice, its first element twice, nil and a
// grown slice: elements travel as they are, a new one is nil.
func OptionalIntsBack(ps []*int) [][]*int {
	grown := make([]*int, 2)
	if len(ps) > 0 {
		grown = append(grown, ps[0], ps[0])
	}
	grown = append(grown, nil)
	return [][]*int{ps, grown}
}

// OptionalFloats is a slice of optional float64s read element by element.
func OptionalFloats(ps []*float64) []float64 {
	out := []float64{}
	for i := range ps {
		if ps[i] != nil {
			out = append(out, *ps[i])
		}
	}
	return out
}

// OptionalBoolPass passes an optional bool to a function and gets one
// back.
func OptionalBoolPass(c Choice) []bool {
	same := optionalBool(c.News)
	return []bool{same == nil, same != nil && *same, optionalBool(nil) == nil}
}

func optionalBool(p *bool) *bool { return p }

func optionalNote(c Choice) *string {
	if c.Note == nil {
		return nil
	}
	return c.Note
}

// ChoiceSwitch switches on optional values with case nil, which Go
// compares with nil, beside a default and a tagless switch.
func ChoiceSwitch(c Choice) string {
	s := ""
	switch c.News {
	case nil:
		s = "none"
	default:
		s = "some"
	}
	switch c.Count {
	case nil:
		s += "|no count"
	}
	switch {
	case c.Rate == nil:
		s += "|no rate"
	case *c.Rate > 1:
		s += "|high"
	}
	return s
}
