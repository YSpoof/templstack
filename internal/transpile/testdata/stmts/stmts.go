// Package stmts holds template-level statement lists for transpile.Statements.
// Each case is a function whose body holds one block: the block's statements
// are the list, as one {{ }} of a template. The locals the body declares
// before the block are the template's own (the owns predicate of the test),
// except those whose names begin with "captured", which stand for captures
// from outside a block; the parameters are the component's. A rejected case
// has a `want` comment on the line of the block's opening brace that gives
// part of the expected error message.
package stmts

import (
	"strconv"

	"github.com/yspoof/templstack/rx"
)

type item struct {
	Name  string
	Count int
}

var counter int

func effect(n int) int { return n }

// Accepted lists.

func Declarations(p int) {
	{
		a := p + 1
		var b int
		b = a * 2
		const c = 3
		var d = "x" + strconv.Itoa(c)
		_ = b
		_ = d
	}
}

func OwnedUpdates(p int) {
	n := 1
	label := "a"
	{
		n += p
		n++
		n--
		label = label + "!"
	}
	_ = n
	_ = label
}

func IfElse(p int) {
	label := ""
	{
		if p > 0 {
			label = "positive"
		} else if p < 0 {
			label = "negative"
		} else {
			label = "zero"
		}
	}
	_ = label
}

func IfInit(p int) {
	{
		r := 0
		if v := p * 2; v > 3 {
			r = v
		}
		_ = r
	}
}

func Switch(p int) {
	{
		size := "s"
		switch q := p % 3; q {
		case 0:
			size = "m"
		case 1, 2:
			size = "l"
		}
		_ = size
	}
}

func ThreeClause(p int) {
	{
		s := 0
		for i := 0; i < p; i++ {
			s += i
		}
		_ = s
	}
}

func ForCond(p int) {
	{
		k := p
		for k > 1 {
			k /= 2
		}
		_ = k
	}
}

func RangeInt(p int) {
	{
		s := 0
		for i := range p {
			s += i
		}
		for range 3 {
			s++
		}
		_ = s
	}
}

func RangeSlice(names []string) {
	{
		all := ""
		for i, name := range names {
			all += strconv.Itoa(i) + name
		}
		_ = all
	}
}

// Scoped declares y in an inner block: only x leaves the list.
func Scoped(p int) {
	n := 0
	{
		x := 1
		if p > 0 {
			y := 2
			x = y
			n = y
		}
		_ = x
	}
	_ = n
}

// Order lists an assigned local before a declared one, by first appearance.
func Order(p int) {
	n := 0
	{
		n = p
		m := n
		_ = m
	}
	_ = n
}

func Calls(p int, it item) {
	{
		v := effect(p)
		name := it.Name
		_ = v
		_ = name
	}
}

func Struct(p int) {
	it := item{}
	{
		it = item{Name: "a", Count: p}
	}
	_ = it
}

func ReadsState(s rx.Signal[int]) {
	{
		v := s.Get() + 1
		_ = v
	}
}

// Rejected lists.

func FloatTimes(f float64) {
	{ // want "x *= on float64 is not supported in a reactive expression: Go may fuse the product with an addition after it; write x = x * f"
		x := f
		x *= f
		_ = x
	}
}

func TwoValues(s string) {
	{ // want "a, err := strconv.Atoi(s) takes two values from one expression, which a template cannot: load the data in a resource, whose errors are cx.Fail"
		a, err := strconv.Atoi(s)
		_, _ = a, err
	}
}

func MapIndex(m map[string]int) {
	{ // want "v, ok := m[\"k\"] takes two values from one expression"
		v, ok := m["k"]
		_, _ = v, ok
	}
}

func TwoValuesVar(s string) {
	{ // want "var a, err = strconv.Atoi(s) takes two values from one expression"
		var a, err = strconv.Atoi(s)
		_, _ = a, err
	}
}

func Parallel(p int) {
	{ // want "a, b := p, 2 assigns several values in one statement: write one assignment per statement"
		a, b := p, 2
		_, _ = a, b
	}
}

func Effect(p int) {
	{ // want "calls effect for its effect: a template cannot run a call for its effect"
		effect(p)
	}
}

func SetState(s rx.Signal[int]) {
	{ // want "calls s.Set for its effect"
		s.Set(1)
	}
}

func Field() {
	it := item{}
	{ // want "writes the field it.Name: a template writes only whole locals"
		it.Name = "x"
	}
	_ = it
}

func FieldIncrement() {
	it := item{}
	{ // want "writes the field it.Count"
		it.Count++
	}
	_ = it
}

func Element() {
	xs := []int{1}
	{ // want "writes the element xs[0]: a template writes only whole locals"
		xs[0] = 2
	}
	_ = xs
}

func PackageVar() {
	{ // want "writes package variable counter, which every render shares: declare a local"
		counter = 1
	}
}

func Parameter(p int) {
	{ // want "writes parameter p: declare a local"
		p++
	}
}

func Captured() {
	capturedN := 0
	{ // want "writes capturedN, which this template does not own: declare a local"
		capturedN = 1
	}
	_ = capturedN
}

func ReplaceState(s, t rx.Signal[int]) {
	{ // want "replaces the state s: a template cannot; call its Set in a handler or an effect"
		s = t
	}
	_ = s
}

func Return(p int) {
	{ // want "return at template level: a render runs every statement"
		if p > 0 {
			return
		}
	}
}

func BreakOutside(names []string) {
	for range names {
		{ // want "break of a loop or switch outside its {{ }}: a template cannot end its own loops"
			break
		}
	}
}

func BreakInside(n int) {
	{
		for {
			switch n {
			case 1:
				break
			}
			break
		}
	}
}

func Defer() {
	{ // want "defer at template level: a render starts no goroutine and defers nothing"
		defer effect(1)
	}
}

func Go() {
	{ // want "go at template level"
		go effect(1)
	}
}

func Label() {
	{ // want "label at template level"
	again:
		for {
			break again
		}
	}
}

func LabelBreak(names []string) {
outer:
	for range names {
		{ // want "break at template level"
			break outer
		}
	}
}

func LabelContinue(names []string) {
outer:
	for range names {
		{ // want "continue at template level"
			continue outer
		}
	}
}

func Goto() {
	{ // want "goto at template level"
		goto done
	}
done:
}

func ContinueOutside(names []string) {
	for range names {
		{ // want "continue of a loop or switch outside its {{ }}: a template cannot end its own loops"
			continue
		}
	}
}

func ContinueInSwitch(n int) {
	for range n {
		{ // want "continue of a loop or switch outside its {{ }}"
			switch n {
			case 1:
				continue
			}
		}
	}
}

func FuncLit() {
	{ // want "a function literal among other statements"
		h := func() int { return 1 }
		_ = h
	}
}

func RangeMap(m map[string]int) {
	{ // want "a map's order differs between runs"
		for k := range m {
			_ = k
		}
	}
}

func RangeString(s string) {
	for _, r := range s { // want "range loop over string is not supported in a reactive expression: a template's own loop runs over a slice or an int; range strings.Split(s, \"\")"
		_ = r
	}
}

func RangeChannel(c chan int) {
	{ // want "range loop over chan int is not supported"
		for v := range c {
			_ = v
		}
	}
}

func RangeFunc(seq func(func(int) bool)) {
	{ // want "a function iterator"
		for v := range seq {
			_ = v
		}
	}
}

func RangeInt64(p int64) {
	{ // want "capturing p of type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)"
		for i := range p {
			_ = i
		}
	}
}

func RangeUint8(p uint8) {
	{ // want "capturing p of type uint8 is not supported in a reactive expression; use int and convert at the boundary, as int(id)"
		for range p {
		}
	}
}

// Loops whose header the caller translates with transpile.Range.

func HeaderSlice(names []string) {
	for i, name := range names {
		_, _ = i, name
	}
}

func HeaderInt(p int) {
	for i := range p + 1 {
		_ = i
	}
}

func HeaderMap(m map[string]int) {
	for k := range m { // want "a map's order differs between runs"
		_ = k
	}
}

func HeaderAssign(names []string) {
	var i int
	for i = range names { // want "range loop assigning to existing variables"
	}
	_ = i
}

func HeaderInt64(p int64) {
	for i := range p { // want "capturing p of type int64 is not supported in a reactive expression; use int and convert at the boundary, as int(id)"
		_ = i
	}
}

func HeaderUint8(p uint8) {
	for range p { // want "capturing p of type uint8 is not supported in a reactive expression; use int and convert at the boundary, as int(id)"
	}
}
