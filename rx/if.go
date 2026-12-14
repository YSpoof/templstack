package rx

// If returns then when cond is true and otherwise when it is false.
//
// Both values are always evaluated, on the server and in the browser, because
// they are ordinary function arguments. If(n != 0, total/n, 0) therefore
// panics when n is zero.
func If[T any](cond bool, then, otherwise T) T {
	if cond {
		return then
	}
	return otherwise
}
