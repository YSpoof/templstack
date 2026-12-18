package run

import "strconv"

// Function values given to a called function: a function of the package
// by its name, a literal capturing a local, and a parameter passed on.

func pager(n int, link func(page int) string) []string {
	out := []string{}
	for p := 1; p <= n; p++ {
		out = append(out, link(p))
	}
	return out
}

func pagerOf(n int, link func(page int) string) []string { return pager(n, link) }

// PageLink is the address of a page.
func PageLink(p int) string { return "/posts?page=" + strconv.Itoa(p) }

// FuncValues passes each kind of function value.
func FuncValues(n int) [][]string {
	base := "/x/"
	return [][]string{pager(n, PageLink), pager(n, func(p int) string { return base + strconv.Itoa(p*n) }), pagerOf(n, PageLink)}
}

func at(s []int, pick func(i int) int) int { return s[pick(len(s))] }

// FuncValuePanics calls a value that indexes out of range for some rows:
// the panic comes from the value, on both sides.
func FuncValuePanics(n int) int {
	return at([]int{4, 5, 6}, func(i int) int { return i - n })
}
