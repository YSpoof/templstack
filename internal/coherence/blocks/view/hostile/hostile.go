package hostile

// Hostile constants of the hostile cases (cases.templ): what ends a
// JavaScript string, a template literal, a comment or a script element.
const (
	Hostile = "\" ' \\ </script> <!-- --> ${x} `t` */ // \u2028\u2029 \x00 \n\r\t é😀"
	key     = "k\"'\\</li>"
)
