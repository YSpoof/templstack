package run

// append in called functions, in the forms whose result does not depend on
// a slice's capacity, make, nil slices, min and max, and assignments of
// several values: a paginator builds its entries this way.

// pageEntry is one entry of a paginator: a page number, or a gap (0).
type pageEntry int

const gapEntry pageEntry = 0

// pageEntries is an application's paginator: every page up to five,
// otherwise the first, the last and three around the current one, with
// gaps.
func pageEntries(page, total int) []pageEntry {
	var items []pageEntry
	if total <= 5 {
		for p := 1; p <= total; p++ {
			items = append(items, pageEntry(p))
		}
		return items
	}
	current := min(max(page, 1), total)
	start, end := current-1, current+1
	switch {
	case current <= 3:
		start, end = 2, 4
	case current >= total-2:
		start, end = total-3, total-1
	}
	items = append(items, 1)
	if start > 2 {
		items = append(items, gapEntry)
	}
	for p := start; p <= end; p++ {
		items = append(items, pageEntry(p))
	}
	if end < total-1 {
		items = append(items, gapEntry)
	}
	return append(items, pageEntry(total))
}

// Paginate runs the paginator.
func Paginate(page, total int) []pageEntry { return pageEntries(page, total) }

func grow(n int) []int {
	s := []int{}
	t := make([]int, 0, n+2)
	for i := range n {
		s = append(s, i, -i)
		t = append(t, s[i])
	}
	held := s
	s = append(s, held...)
	s = append(s)
	s = append(s, len(held), len(t))
	return append(s, t...)
}

// Grow appends one value, several and a spread slice, keeps a copy taken
// before an append (it does not see the values appended later), and
// appends to a slice made with a capacity.
func Grow(n int) []int { return grow(n) }

func closureCopies(n int) []int {
	s := make([]int, 0, 8)
	s = append(s, n)
	more := func(x int) []int {
		c := []int{}
		c = append(c, s...)
		return append(c, x)
	}
	push := func(x int) []int {
		s = append(s, x)
		return s
	}
	a := more(1)
	b := more(2)
	c := push(3)
	d := push(4)
	return []int{len(a), a[1], len(b), b[1], len(c), c[1], len(d), d[2], len(s)}
}

// ClosureCopies appends in a function literal to a slice of the function
// around it: to a copy, which each call returns, and to the variable
// itself, which grows. Returning append(s, x) there is refused
// (testdata/rejected/appends.go): each call would write the same array.
func ClosureCopies(n int) []int { return closureCopies(n) }

func copyThenGrow(xs []int) []int {
	s := append([]int{}, xs...)
	s = append(s, len(xs))
	held := s
	s = append(s, -1)
	return append(s, len(held))
}

// CopyThenGrow grows the copy the refusals advise, s := append([]T{},
// xs...): a fresh slice, as the literal it starts from.
func CopyThenGrow(n int) []int { return copyThenGrow([]int{n, n}) }

func made(n int) [][]string {
	a := make([]string, n)
	var b []string
	if n > 2 {
		b = nil
	}
	return [][]string{a, b, nil, append([]string(nil), "x"), append([]string{}, a...)}
}

// Made makes slices of a length, which panics with Go's message when it is
// negative, and nil slices.
func Made(n int) [][]string { return made(n) }

func madeCap(n int) int {
	s := make([]int, 2, n)
	return len(s)
}

// MadeCap panics when the capacity is below the length.
func MadeCap(n int) int { return madeCap(n) }

func swap(a, b int) []int {
	a, b = b, a
	c, d := a*2, b*2
	c, a = a, c
	return []int{a, b, c, d, min(a, b, c), max(a, b, c, d)}
}

// Swap assigns several values at once: every value is computed before any
// variable changes.
func Swap(n int) []int { return swap(n, n/2+1) }

// MinMax takes the smallest and largest of floats and strings, Go's rules
// for not-a-number and negative zero included.
func MinMax(n int) []float64 {
	z := 0.0
	f := float64(n)
	nan := z / z
	return []float64{min(f, 1.5), max(f, -z), min(-z, z), max(-z, z), min(f, nan), max(nan, f)}
}

func minText(a, b string) string { return min(a, b, "😀") + max(a, b) }

// MinText orders strings by bytes: U+E000 after U+FFFF in UTF-16, before
// it in UTF-8.
func MinText(n int) string { return minText("\ue000", "\U0001F600") + minText("é", "e") }

// TemplateAppend grows a template's own local in the template's loop,
// statement by statement.
func TemplateAppend(n int) []int {
	out := []int{}
	for i := range n {
		out = append(out, i*i)
	}
	return out
}
