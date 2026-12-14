package api

// Line is one line of an order: a price in cents and a quantity in
// thousandths.
type Line struct{ Cents, Milli int }

var lines []Line

// lineTotal rounds half up, for amounts that are not negative.
func lineTotal(cents, milli int) int {
	p := cents * milli
	return (p + 500) / 1000
}

// orderTotal calls lineTotal for each line.
func orderTotal(ls []Line) int {
	sum := 0
	for _, l := range ls {
		sum += lineTotal(l.Cents, l.Milli)
	}
	return sum
}

// hostile is text that would end a script element, a template literal or
// a line of JavaScript if it were written as it is.
const hostile = "</script><!--`${alert(1)}`\u2028\u2029\x00\r'\\"

// tagged returns hostile text around s, from a function's body.
func tagged(s string) string {
	return "</script>`${" + s + "}`\u2028\x00" + hostile
}

// Funcs calls package functions.
var Funcs = map[string]any{
	"hostileLiteral": s + "</script><!--`${alert(1)}`\u2028\u2029\x00\r'\\",
	"hostileConst":   hostile + s,
	"hostileInFunc":  tagged(s),
	"funcCall":       lineTotal(a, b),
	"funcTwice":      lineTotal(a, b) + lineTotal(b, a),
	"funcChain":      orderTotal(lines),
	"funcSignal":     lineTotal(count.Get(), 3),
	"funcInHandler": func() {
		count.Set(orderTotal(lines) + lineTotal(n, 1))
	},
}

func twice(n int) int { return n * 2 }

// quad calls twice, which an expression below also names a local.
func quad(n int) int { return twice(twice(n)) }

// clash holds an expression that captures a local named twice, like the
// function quad calls.
func clash() map[string]any {
	twice := count
	return map[string]any{"funcNameClash": twice.Get() + quad(1)}
}
