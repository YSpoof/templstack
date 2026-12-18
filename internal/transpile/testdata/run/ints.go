package run

// Integer types other than int: conversions wrap as Go's do, arithmetic
// wraps at the type's own width, and a called function takes and returns
// them. Each program takes an int and returns ints, so the rows reach every
// width's edges.

// Narrow converts n to every integer type and back to int.
func Narrow(n int) []int {
	return []int{int(int8(n)), int(int16(n)), int(int32(n)), int(int64(n)), int(uint8(n)), int(uint16(n)), int(uint32(n)), int(uint64(n)), int(uint(n))}
}

// Widen converts between sized types through their edges: a narrow value
// widened keeps its value, a signed one made unsigned wraps.
func Widen(n int) []int {
	a := int8(n)
	b := uint8(n)
	return []int{int(int32(a)), int(uint32(a)), int(int16(b)), int(int8(b)), int(uint64(a)), int(int64(uint32(n))), int(uint16(int16(n)))}
}

func arith8(a, b int8) []int8 {
	if b == 0 {
		return []int8{a + b, a - b, a * b, -a}
	}
	return []int8{a + b, a - b, a * b, a / b, a % b, -a}
}

func arithU8(a, b uint8) []uint8 {
	if b == 0 {
		return []uint8{a + b, a - b, a * b, -a}
	}
	return []uint8{a + b, a - b, a * b, a / b, a % b, -a}
}

func arith16(a, b int16) []int16 {
	if b == 0 {
		return []int16{a + b, a - b, a * b, -a}
	}
	return []int16{a + b, a - b, a * b, a / b, a % b, -a}
}

func arithU16(a, b uint16) []uint16 {
	if b == 0 {
		return []uint16{a + b, a - b, a * b, -a}
	}
	return []uint16{a + b, a - b, a * b, a / b, a % b, -a}
}

func arith32(a, b int32) []int32 {
	if b == 0 {
		return []int32{a + b, a - b, a * b, -a}
	}
	return []int32{a + b, a - b, a * b, a / b, a % b, -a}
}

func arithU32(a, b uint32) []uint32 {
	if b == 0 {
		return []uint32{a + b, a - b, a * b, -a}
	}
	return []uint32{a + b, a - b, a * b, a / b, a % b, -a}
}

func arith64(a, b int64) []int64 {
	if b == 0 {
		return []int64{a + b, a - b, a * b, -a}
	}
	return []int64{a + b, a - b, a * b, a / b, a % b, -a}
}

func arithU64(a, b uint64) []uint64 {
	if b == 0 {
		return []uint64{a + b, a - b, a * b, -a}
	}
	return []uint64{a + b, a - b, a * b, a / b, a % b, -a}
}

// Arith8 to ArithU64 run each operator on n and on a second operand made
// from n, both converted to the type, and at the type's edges.
func Arith8(n int) [][]int8 {
	return [][]int8{arith8(int8(n), int8(n/8+1)), arith8(int8(n), -1), arith8(-128, int8(n))}
}

func ArithU8(n int) [][]uint8 {
	return [][]uint8{arithU8(uint8(n), uint8(n/7+3)), arithU8(255, uint8(n))}
}

func Arith16(n int) [][]int16 {
	return [][]int16{arith16(int16(n), int16(n/5+1)), arith16(int16(n), -1), arith16(-32768, int16(n))}
}

func ArithU16(n int) [][]uint16 {
	return [][]uint16{arithU16(uint16(n), uint16(n/7+3)), arithU16(65535, uint16(n))}
}

func Arith32(n int) [][]int32 {
	return [][]int32{arith32(int32(n), int32(n/5+1)), arith32(int32(n), -1), arith32(-2147483648, int32(n))}
}

func ArithU32(n int) [][]uint32 {
	return [][]uint32{arithU32(uint32(n), uint32(n/7+3)), arithU32(4294967295, uint32(n))}
}

func Arith64(n int) [][]int64 {
	return [][]int64{arith64(int64(n), int64(n/5+1)), arith64(int64(n), -1), arith64(-9223372036854775808, int64(n))}
}

func ArithU64(n int) [][]uint64 {
	return [][]uint64{arithU64(uint64(n), uint64(n/7+3)), arithU64(18446744073709551615, uint64(n)), arithU64(uint64(n), 1<<63)}
}

// Compare orders the unsigned and signed views of n and -n.
func Compare(n int) []bool {
	a := uint64(n)
	b := uint64(-n)
	c := int8(n)
	d := int8(-n)
	return []bool{a < b, a == b, a >= b, c < d, c != d, uint8(c) > uint8(d)}
}

// Floats converts each type to float64: the nearest, ties to even.
func FloatOf(n int) []float64 {
	return []float64{float64(uint64(n)), float64(int64(n)), float64(int32(n)), float64(uint32(n)), float64(uint8(n))}
}

// Update runs the assignment operators and ++ and -- on a uint8 and an
// int16.
func Update(n int) []int {
	x := uint8(n)
	x++
	x += 250
	x *= 3
	x -= 7
	x /= 2
	y := int16(n)
	y--
	y *= 300
	y %= 1000
	return []int{int(x), int(y)}
}

// RangeSized counts with a range over an int8: i is an int8.
func RangeSized(n int) int {
	s := 0
	for i := range int8(n) {
		s += int(i) * 2
	}
	return s
}

// SizedConstants uses typed constants beyond the int64 range.
func SizedConstants(n int) []uint64 {
	const top uint64 = 1<<64 - 1
	return []uint64{top, top / 3, uint64(n) + top, top - uint64(n)*2}
}

// Fields keeps sized integers in a struct that the code builds.
type Fields struct {
	Small int8
	Big   uint64
}

func SizedFields(n int) Fields { return bumped(Fields{Small: int8(n)}) }

func bumped(f Fields) Fields {
	f.Small++
	f.Big = uint64(f.Small) * 3
	return f
}
