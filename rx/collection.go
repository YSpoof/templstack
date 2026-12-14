package rx

// Reactive expressions cannot change a slice: after append, whether two
// slices share their elements depends on capacity, whose growth Go does not
// specify, so the browser could not match it. These helpers return a new
// slice instead, which shares nothing with its input, and the browser
// implements them in the same way.

// Append returns a new slice holding the elements of s followed by values.
func Append[S ~[]E, E any](s S, values ...E) S {
	out := make(S, 0, len(s)+len(values))
	out = append(out, s...)
	return append(out, values...)
}

// With returns a new slice equal to s except that the element at index is
// value. It panics like s[index] when index is out of range.
func With[S ~[]E, E any](s S, index int, value E) S {
	_ = s[index]
	out := Append(s)
	out[index] = value
	return out
}

// Without returns a new slice holding the elements of s except the one at
// index. It panics like s[index] when index is out of range.
func Without[S ~[]E, E any](s S, index int) S {
	_ = s[index]
	return Append(s[:index], s[index+1:]...)
}
