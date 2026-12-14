package pkgfuncs

var rate = 3

// lineTotal reads a package variable.
func lineTotal(cents, milli int) int {
	return (cents*milli*rate + 500) / 1000
}
