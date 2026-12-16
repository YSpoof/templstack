// Package inner is a module of its own below the page's module: the build
// would link the version the page's module requires, not this source, so
// its functions are not translated.
package inner

// Shout adds an exclamation mark.
func Shout(s string) string { return s + "!" }
