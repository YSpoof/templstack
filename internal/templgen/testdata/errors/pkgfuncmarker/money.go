package pkgfuncmarker

var rate = 3

func lineTotal(cents, milli int) int {
	return (cents*milli*rate + 500) / 1000
}
