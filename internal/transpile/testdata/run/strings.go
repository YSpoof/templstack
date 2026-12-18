package run

// Strings ranged by runes: the byte offset where each starts and the rune,
// an int32, and string of an integer.

func runesOf(s string) []int {
	out := []int{}
	for i, r := range s {
		out = append(out, i, int(r))
	}
	for i := range s {
		out = append(out, -i)
	}
	n := 0
	for range s {
		n++
	}
	return append(out, n, len(s))
}

// Runes ranges over ASCII, two-, three- and four-byte characters, U+FFFD
// itself and an empty string.
func Runes(n int) [][]int {
	return [][]int{runesOf(""), runesOf("aé€😀�z"), runesOf("héllo😀"), runesOf(string(rune(n)))}
}

func rebuild(s string) string {
	out := ""
	for _, r := range s {
		if r != 'l' {
			out += string(r)
		}
	}
	return out
}

// FromRune converts integers to text: a rune, a surrogate, a value out of
// Unicode and a negative one are U+FFFD, as in Go.
func FromRune(n int) []string {
	return []string{string(rune(n)), string(rune(0xd800)), string(rune(0x110000)), string(rune(-1)), string(int32(n) + 0x41), rebuild("hello😀")}
}

func cubes(s string, n int) []int {
	out := []int{}
	for _, r := range s {
		out = append(out, int(r*r*r*int32(n)))
	}
	return out
}

// RuneType keeps r an int32: it wraps at 32 bits.
func RuneType(n int) []int { return cubes("a😀", n) }
