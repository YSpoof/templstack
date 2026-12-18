package rejected

// SizedStrings lists string conversions of sized integers: refused as of
// int, with the same hint. byte (uint8) and rune (int32) convert as a
// character.
var SizedStrings = []any{
	func(n int) string { return string(int64(n)) }, // want "conversion from int64 to string is not supported in a reactive expression; write string(rune(n)) for the character, or strconv.Itoa(n) for the digits"
	func(n int) string { return string(int16(n)) }, // want "conversion from int16 to string is not supported in a reactive expression; write string(rune(n)) for the character, or strconv.Itoa(n) for the digits"
	func(n int) string { return string(uint(n)) },  // want "conversion from uint to string is not supported in a reactive expression; write string(rune(n)) for the character, or strconv.Itoa(n) for the digits"
}
