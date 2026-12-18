// Package run holds the programs of TestStatementsRun, which runs each in Go
// and, translated by transpile.Statements, transpile.Expr and
// transpile.Range, in Node, and compares the results. A program's body is
// template-level statements and one final return. The test translates the
// body once as one {{ }} and once statement by statement, as a template's
// successive {{ }}, if and for nodes, the way the generator does. A
// parameter may be a struct, given to Node as an object: a field path of
// it, as c.Money, is read from the parameter.
//
// A program that creates handlers declares `var handlers []func() int`,
// appends function literals to it, and returns calls(handlers): the test
// creates each as a closure over the loop's JavaScript variables, called
// only after the loop, as a handler is.
package run

import "strconv"

func calls(handlers []func() int) []int {
	out := []int{}
	for _, h := range handlers {
		out = append(out, h())
	}
	return out
}

func Sum(n int) int {
	s := 0
	for i := 0; i < n; i++ {
		s += i
	}
	return s
}

// Overflow wraps at 64 bits as Go's int does.
func Overflow(n int) int {
	x := n
	for i := 0; i < 3; i++ {
		x *= x
		x++
	}
	return x
}

func CountDown(n int) int {
	k := n
	steps := 0
	for k > 1 {
		k /= 2
		steps++
	}
	return steps
}

// RangeBound evaluates the bound of `range m` once.
func RangeBound(n int) int {
	s := 0
	m := n
	for i := range m {
		m = 0
		s += i
	}
	return s + m
}

// ConditionEachTime evaluates a three-clause condition before every
// iteration.
func ConditionEachTime(n int) int {
	m := n
	s := 0
	for i := 0; i < m; i++ {
		if i == 1 {
			m = 3
		}
		s += i
	}
	return s
}

// RangeCopy changes its iteration variable, which the next iteration does
// not see.
func RangeCopy(n int) int {
	s := 0
	for i := range n {
		i += 10
		s += i
	}
	for range 2 {
		s++
	}
	return s
}

// ThreeClauseChange changes its loop variable, which the post statement
// and the next iteration see.
func ThreeClauseChange(n int) int {
	s := 0
	for i := 0; i < n; i++ {
		if i%3 == 0 {
			i++
		}
		s += i
	}
	return s
}

func IfInit(n int) string {
	r := "none"
	if v := n * 2; v > 4 {
		r = "big"
	} else if w := v + 1; w > 3 {
		r = "mid" + strconv.Itoa(w)
	} else {
		r = strconv.Itoa(v)
	}
	return r
}

func SwitchInit(n int) string {
	out := ""
	switch q := n % 4; {
	case q == 0:
		out = "zero"
	case q < 0:
		out = "negative" + strconv.Itoa(q)
	default:
		out = strconv.Itoa(q)
	}
	return out
}

func SwitchTag(n int) string {
	out := "other"
	switch n {
	case 1, 2:
		out = "small"
	case 3:
		out = "three"
	}
	return out
}

func Names(names []string) string {
	all := ""
	for i, name := range names {
		all += strconv.Itoa(i) + "=" + name + ";"
	}
	return all
}

// DivLoop panics when the divisor reaches zero.
func DivLoop(n int) int {
	s := 100
	for i := range 3 {
		s = s / (n - i)
	}
	return s
}

func Floats(n int) float64 {
	f := 0.1
	for range n {
		f = f + 0.2
	}
	return f / 3
}

func BreakContinue(n int) int {
	s := 0
	for i := 0; i < n; i++ {
		if i == 2 {
			continue
		}
		if i > 5 {
			break
		}
		for j := range i {
			s += j * 10
		}
		s++
	}
	return s
}

func Zeros(n int) string {
	var s string
	var b bool
	var x int
	var f float64
	if n > 0 {
		b = true
		x = n
		f = 1.5
		s = "set"
	}
	out := s + strconv.Itoa(x)
	if b {
		out += "!"
	}
	if f > 1 {
		out += "f"
	}
	return out
}

// Shadow declares a second x in an inner block; the outer one stays.
func Shadow(n int) int {
	x := 1
	r := n
	if n > 0 {
		x := x + 10
		r = x
	}
	return x*1000 + r
}

func Text(n int) string {
	s := ""
	for i := 0; i < n; i++ {
		s += strconv.Itoa(i) + ","
	}
	return s
}

// Handlers creates one handler per iteration of a three-clause loop: Go
// 1.22 gives each iteration its own i, so each handler keeps its value.
func Handlers(n int) []int {
	var handlers []func() int
	for i := 0; i < n; i++ {
		handlers = append(handlers, func() int { return i * 10 })
		i++
	}
	return calls(handlers)
}

// RangeHandlers creates one handler per iteration of a range over an int.
func RangeHandlers(n int) []int {
	var handlers []func() int
	for i := range n {
		handlers = append(handlers, func() int { return i + 1 })
	}
	return calls(handlers)
}

// RangeInLiteral ranges over an int inside a function literal, as a
// handler's body does, and changes the loop variable: the next iteration
// still counts from 0.
func RangeInLiteral(n int) int {
	total := 1
	return total + func() int {
		s := 0
		for i := range n {
			i += 10
			s += i
		}
		return s
	}()
}

// RangeNoVarInLiteral ranges without a variable inside a function literal.
func RangeNoVarInLiteral(n int) int {
	total := 1
	return total + func() int {
		c := 0
		for range n {
			c += 2
		}
		return c
	}()
}
