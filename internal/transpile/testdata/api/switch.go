package api

// Label is a named string type.
type Label string

// grade switches on an int and returns from its cases.
func grade(n int) string {
	switch n {
	case 0:
		return "none"
	case 1, 2:
		return "few"
	}
	return "many"
}

// Switches holds expressions with switch statements.
var Switches = map[string]any{
	"switchTagged": func(v string) int {
		switch v {
		case "a", "b":
			return 1
		default:
			return 0
		case "ab":
			return 2
		}
	},
	"switchTagless": func() string {
		switch {
		case s != "":
			return s
		case t != "":
			return t
		}
		return "none"
	},
	"switchInit": func() int {
		switch v := a * 2; v {
		case 2:
			return v
		}
		return 0
	},
	"switchInitTagless": func() int {
		switch v := a * 2; {
		case v > b:
			return v
		}
		return 0
	},
	"switchFloat": func() int {
		switch x {
		case 1, 0.5:
			return 1
		}
		return 0
	},
	"switchNamed": func(l Label) bool {
		switch l {
		case "x":
			return true
		}
		return false
	},
	"switchStruct": func(p Point) bool {
		switch p {
		case Point{X: 1}:
			return true
		}
		return false
	},
	"switchEmpty": func() {
		switch a {
		}
	},
	"switchNoValue": func() {
		switch {
		}
	},
	"switchBreakInLoop": func() int {
		total := 0
		for i := 0; i < 3; i++ {
			switch i {
			case 1:
				break
			default:
				total++
			}
		}
		return total
	},
	"switchLocals": func() int {
		switch {
		case open:
			v := 1
			return v
		default:
			v := 2
			return v
		}
	},
	"switchFunc": func() string { return grade(n) },
}
