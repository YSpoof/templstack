package view

// Level is a type of the module with a String method.
type Level int

// String names the level.
func (l Level) String() string {
	switch {
	case l < 0:
		return "low & <below>"
	case l == 0:
		return "none"
	}
	return "high"
}
