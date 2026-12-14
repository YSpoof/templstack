package pkgfuncs

// lineTotal is declared in a Go file of the package.
func lineTotal(cents, milli int) int { return (cents*milli + 500) / 1000 }
