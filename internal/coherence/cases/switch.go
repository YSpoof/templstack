package cases

import "github.com/yspoof/templstack/rx"

// size returns from the cases of a switch on an int.
func size(n int) string {
	switch n {
	case 0:
		return "zero"
	case 1, 2, 3:
		return "small"
	case -1:
		return "minus one"
	}
	return "other"
}

// Switch covers the expression switch: with and without a tag, default in
// any position, the order cases are tried in, and break and continue in a
// loop.
var Switch = map[string]any{
	// "ab" and "" come after default and still win over it.
	"switchStringDefaultMiddle": func(s string) int {
		switch s {
		case "a", "b":
			return 1
		default:
			return 0
		case "ab", "":
			return 2
		}
	},
	"switchTagless": func(a, b string) string {
		switch {
		case a != "":
			return a
		case b != "":
			return b
		default:
			return "none"
		}
	},
	"switchInt": func(n int) int {
		switch n {
		case -1, 1:
			return 1
		case 1 << 53:
			return 53
		case 1<<53 + 1:
			return 54
		}
		return 0
	},
	"switchFloat": func(x float64) string {
		switch x {
		case 0:
			return "zero"
		case 1, 0.5:
			return "small"
		case x:
			return "itself"
		}
		return "NaN"
	},
	"switchNamedString": func(l Label) int {
		switch l + "!" {
		case "a!", Label("b") + "!":
			return 1
		case "!":
			return 2
		}
		return 0
	},
	"switchStruct": func(p Point) int {
		switch p {
		case Point{}:
			return 0
		case Point{X: 1, Y: 1}:
			return 1
		}
		return 2
	},
	// The tag is evaluated once, and the values only until one matches.
	"switchEvaluationOrder": func(n int) string {
		log := ""
		tag := func() int { log += "t"; return n }
		one := func() int { log += "1"; return 1 }
		two := func() int { log += "2"; return 2 }
		three := func() int { log += "3"; return 3 }
		switch tag() {
		case one(), two():
			log += "A"
		case three():
			log += "B"
		default:
			log += "D"
		}
		return log
	},
	// break ends the switch, so total++ still runs; continue skips it.
	"switchLoopBreakContinue": func(n int) int {
		total := 0
		for i := 0; i < 6; i++ {
			switch i % 3 {
			case 0:
				continue
			case 1:
				if i > n {
					break
				}
				total += 10
			default:
				break
			}
			total++
		}
		return total
	},
	"switchInit": func(a, b int) int {
		switch d := a - b; {
		case d < 0:
			return -1
		case d > 0:
			return 1
		}
		return 0
	},
	// The tag is evaluated before any case: the change set makes is not
	// seen by the comparison.
	"switchTagBeforeCases": func(n int) int {
		x := n
		set := func() int { x = 5; return 5 }
		switch x {
		case set():
			return 1
		}
		return x
	},
	// The inner switch's break ends the inner switch only.
	"switchNested": func(a, b int) int {
		total := 0
		switch a % 3 {
		case 0:
			switch b % 2 {
			case 0:
				break
			default:
				total += 10
			}
			total++
		case 1:
			switch {
			case b > a:
				total += 100
			}
		default:
			total = -1
		}
		return total
	},
	// continue in a switch goes to the range loop's next element.
	"switchRangeContinue": func(s []string) string {
		out := ""
		for _, v := range s {
			switch v {
			case "":
				continue
			case "x", "y":
				out += "!"
			}
			out += v + ","
		}
		return out
	},
	"switchPackageFunc": func(n int) string { return size(n) },
	"switchInHandler": func(s rx.Signal[string]) {
		switch v := s.Get(); v {
		case "":
			s.Set("empty")
		default:
			s.Set(v + "!")
		}
	},
}
