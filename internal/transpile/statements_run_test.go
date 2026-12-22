package transpile_test

import (
	"context"
	"encoding/hex"
	"encoding/json/v2"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"math"
	"net/url"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/transpile"
	"github.com/yspoof/templstack/internal/transpile/testdata/run"
)

var runPackage = sync.OnceValues(func() (*gosrc.Package, error) { return gosrc.Load("testdata/run") })

// programs lists the programs of testdata/run/run.go and methods.go with
// their argument rows.
var programs = []program{
	{"Sum", run.Sum, ints(0, 1, 5, -3, 100)},
	{"Overflow", run.Overflow, ints(3, 1<<40, -7, math.MaxInt64, math.MinInt64)},
	{"CountDown", run.CountDown, ints(0, 1, 2, 1000, math.MaxInt64)},
	{"RangeBound", run.RangeBound, ints(4, 0, -2)},
	{"ConditionEachTime", run.ConditionEachTime, ints(10, 2, 0)},
	{"RangeCopy", run.RangeCopy, ints(0, 4)},
	{"ThreeClauseChange", run.ThreeClauseChange, ints(0, 10)},
	{"IfInit", run.IfInit, ints(0, 1, 2, 3, -1)},
	{"SwitchInit", run.SwitchInit, ints(0, 4, -3, 7, -8)},
	{"SwitchTag", run.SwitchTag, ints(1, 2, 3, 4)},
	{"Names", run.Names, [][]any{{[]string{}}, {[]string{"a", "é😀", ""}}}},
	{"DivLoop", run.DivLoop, ints(1, 5, 2)},
	{"Floats", run.Floats, ints(0, 1, 7)},
	{"BreakContinue", run.BreakContinue, ints(0, 3, 10)},
	{"Zeros", run.Zeros, ints(0, 4)},
	{"Shadow", run.Shadow, ints(0, 5)},
	{"Text", run.Text, ints(0, 3)},
	{"Handlers", run.Handlers, ints(0, 1, 4, 7)},
	{"RangeHandlers", run.RangeHandlers, ints(0, 3)},
	{"RangeInLiteral", run.RangeInLiteral, ints(0, 1, 4, -2)},
	{"RangeNoVarInLiteral", run.RangeNoVarInLiteral, ints(0, 1, 5, -2)},
	{"MethodStruct", run.MethodStruct, ints(0, 5, 1234, -1234, -7)},
	{"MethodCopy", run.MethodCopy, ints(0, 3, -4)},
	{"MethodInt", run.MethodInt, ints(0, 7, -7, math.MaxInt64, math.MinInt64, 1<<62)},
	{"MethodPanics", run.MethodPanics, ints(0, 3, -7)},
	{"MethodScalars", run.MethodScalars, ints(0, 1, 3, 4, 9)},
	{"MethodSlice", run.MethodSlice, ints(0, 2, -5)},
	{"MethodPromoted", run.MethodPromoted, [][]any{{run.Card{Money: run.Money{Cents: 1234}, Name: "x"}}, {run.Card{}}}},
}

func ints(values ...int) [][]any {
	var rows [][]any
	for _, v := range values {
		rows = append(rows, []any{v})
	}
	return rows
}

// TestStatementsRun runs each program of testdata/run in Go and, translated,
// in Node, in three forms: the body as one {{ }} (programs without
// handlers), and each statement as its own {{ }}, if or for node with the
// post statement of a three-clause loop in its header: both must give Go's
// result for every row. For Handlers, whose handlers keep a loop variable
// its body changes, a third form writes the post statement at the end of
// the body instead, which must differ for some row: there it changes the
// variable of the iteration that ends, which that iteration's handlers keep.
func TestStatementsRun(t *testing.T) {
	pkg := load(t, runPackage)
	var cases []jsCase
	want := map[string]string{}
	differs := map[string]bool{}
	for _, p := range programs {
		fd := funcDecl(t, pkg, p.name)
		forms := map[string]string{"split": emitProgram(t, pkg, fd, true, false)}
		switch p.name {
		case "Handlers":
			forms["bodyPost"] = emitProgram(t, pkg, fd, true, true)
		case "RangeHandlers":
		default:
			forms["whole"] = emitProgram(t, pkg, fd, false, false)
		}
		for i, row := range p.rows {
			got := goOutcome(p.fn, row)
			args := make([]string, len(row))
			for j, a := range row {
				args[j] = jsLiteral(t, a)
			}
			for form, source := range forms {
				key := fmt.Sprintf("%s/%d/%s", p.name, i, form)
				cases = append(cases, jsCase{Key: key, Source: source, Args: "[" + strings.Join(args, ", ") + "]"})
				if form == "bodyPost" {
					differs[key] = true
				}
				want[key] = got
			}
		}
	}
	results := runJS(t, cases)
	differ := 0
	for _, c := range cases {
		got, ok := results[c.Key]
		switch {
		case !ok:
			t.Errorf("%s: no result from Node", c.Key)
		case differs[c.Key]:
			if got != want[c.Key] {
				differ++
			}
		case got != want[c.Key]:
			t.Errorf("%s: Node %s, Go %s\n%s", c.Key, got, want[c.Key], c.Source)
		}
	}
	if differ == 0 {
		t.Error("a post statement at the end of the body gave Go's result for every row of Handlers")
	}
}

// goOutcome calls fn with row and encodes its result as jsEncoder does, or
// "panic: " and the panic's message.
func goOutcome(fn any, row []any) (out string) {
	defer func() {
		if r := recover(); r != nil {
			out = fmt.Sprint("panic: ", r)
		}
	}()
	args := make([]reflect.Value, len(row))
	for i, a := range row {
		args[i] = reflect.ValueOf(a)
	}
	return encodeGo(reflect.ValueOf(fn).Call(args)[0])
}

func encodeGo(v reflect.Value) string {
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return "i:" + strconv.FormatInt(v.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return "i:" + strconv.FormatUint(v.Uint(), 10)
	case reflect.Struct:
		parts := make([]string, v.NumField())
		for i := range parts {
			parts[i] = v.Type().Field(i).Name + "=" + encodeGo(v.Field(i))
		}
		// By name, as the JavaScript encoder orders an object's keys: a
		// literal writes its fields in source order.
		slices.Sort(parts)
		return "{" + strings.Join(parts, ",") + "}"
	case reflect.String:
		return "t:" + hex.EncodeToString([]byte(v.String()))
	case reflect.Bool:
		return "b:" + strconv.FormatBool(v.Bool())
	case reflect.Float64:
		// Every not-a-number alike: its sign and payload, which Go's max
		// sets by processor, show in no translated operation and not on
		// the wire.
		if math.IsNaN(v.Float()) {
			return "f:NaN"
		}
		return "f:" + strconv.FormatUint(math.Float64bits(v.Float()), 16)
	case reflect.Slice:
		parts := make([]string, v.Len())
		for i := range parts {
			parts[i] = encodeGo(v.Index(i))
		}
		return "[" + strings.Join(parts, ",") + "]"
	case reflect.Pointer:
		// An optional value: nil, or its value, as the browser holds it.
		if v.IsNil() {
			return "nil"
		}
		return encodeGo(v.Elem())
	}
	return "?" + v.Kind().String()
}

const jsEncoder = `const enc = (v) => {
  switch (typeof v) {
    case "bigint": return "i:" + v;
    case "string": return "t:" + [...new TextEncoder().encode(v)].map((b) => b.toString(16).padStart(2, "0")).join("");
    case "boolean": return "b:" + v;
    case "number": { if (Number.isNaN(v)) return "f:NaN"; const d = new DataView(new ArrayBuffer(8)); d.setFloat64(0, v); return "f:" + d.getBigUint64(0).toString(16); }
  }
  if (v === null) return "nil";
  if (Array.isArray(v)) return "[" + v.map(enc).join(",") + "]";
  if (v !== null && typeof v === "object") return "{" + Object.keys(v).sort().map((k) => k + "=" + enc(v[k])).join(",") + "}";
  return "?" + typeof v;
};
`

// jsLiteral writes a as the browser holds it: an int as a BigInt, a slice
// as an array, a struct as an object of its fields.
func jsLiteral(t *testing.T, a any) string {
	t.Helper()
	v := reflect.ValueOf(a)
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return "(" + strconv.FormatInt(v.Int(), 10) + "n)"
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(v.Uint(), 10) + "n"
	case reflect.Bool:
		return strconv.FormatBool(v.Bool())
	case reflect.Float64:
		if v.Float() == 0 && math.Signbit(v.Float()) {
			return "(-0)"
		}
		return "(" + strconv.FormatFloat(v.Float(), 'g', -1, 64) + ")"
	case reflect.Pointer:
		// An optional value: null or its value.
		if v.IsNil() {
			return "null"
		}
		return jsLiteral(t, v.Elem().Interface())
	case reflect.Slice:
		parts := make([]string, v.Len())
		for i := range parts {
			parts[i] = jsLiteral(t, v.Index(i).Interface())
		}
		return "[" + strings.Join(parts, ", ") + "]"
	case reflect.Struct:
		parts := make([]string, v.NumField())
		for i := range parts {
			parts[i] = v.Type().Field(i).Name + ": " + jsLiteral(t, v.Field(i).Interface())
		}
		return "{" + strings.Join(parts, ", ") + "}"
	case reflect.String:
		b, err := json.Marshal(v.String())
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	t.Fatalf("no JavaScript literal for %T", a)
	return ""
}

// jsCase is one program and row for Node: Source evaluates to a function
// that Args, an array literal, is spread into.
type jsCase struct {
	Key, Source, Args string
}

// runJS runs every case in one Node process, given the program on standard
// input as internal/coherence does, and returns each case's encoded result,
// "panic: " and the message when it threw a Panic, "error: " and the
// message when it threw anything else, or "compile: ..." when its source
// did not compile.
func runJS(t *testing.T, cases []jsCase) map[string]string {
	t.Helper()
	helper, err := filepath.Abs("../../browser/expr.js")
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "import * as $ from %q;\n%s", (&url.URL{Scheme: "file", Path: helper}).String(), jsEncoder)
	b.WriteString(`const run = (key, source, args) => {
  let fn;
  try { fn = (0, eval)("(" + source + ")"); } catch (e) { console.log(JSON.stringify([key, "compile: " + e.message])); return; }
  let out;
  try { out = fn(...args); } catch (e) { out = (e instanceof $.Panic ? "panic: " : "error: ") + e.message; }
  console.log(JSON.stringify([key, out]));
};
globalThis.$ = $;
globalThis.enc = enc;
`)
	for _, c := range cases {
		fmt.Fprintf(&b, "run(%s, %s, %s);\n", jsString(c.Key), jsString(c.Source), c.Args)
	}
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatalf("node is not installed or not on PATH; this test needs it and never skips: %v", err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "--input-type=module", "-")
	cmd.Stdin = strings.NewReader(b.String())
	var stderr strings.Builder
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	if err != nil {
		t.Fatalf("node: %v\n%s", err, stderr.String())
	}
	results := map[string]string{}
	for line := range strings.Lines(string(stdout)) {
		var pair [2]string
		if err := json.Unmarshal([]byte(line), &pair); err != nil {
			t.Fatalf("node line %q: %v", line, err)
		}
		results[pair[0]] = pair[1]
	}
	return results
}

func jsString(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// emitter writes one program as a JavaScript function of its parameters,
// as the generator writes a component: every Go variable is a JavaScript
// local of its own, and every translation is called with them.
type emitter struct {
	t        *testing.T
	pkg      *gosrc.Package
	fd       *ast.FuncDecl
	names    map[*types.Var]string
	b        strings.Builder
	bodyPost bool // a three-clause loop's post statement at the end of its body
}

// emitProgram writes fd as one {{ }} and its return, or, split, statement
// by statement.
func emitProgram(t *testing.T, pkg *gosrc.Package, fd *ast.FuncDecl, split, bodyPost bool) string {
	e := &emitter{t: t, pkg: pkg, fd: fd, names: map[*types.Var]string{}, bodyPost: bodyPost}
	var params []string
	for _, f := range fd.Type.Params.List {
		for _, id := range f.Names {
			params = append(params, e.local(pkg.Info.Defs[id].(*types.Var), false))
		}
	}
	body := fd.Body.List
	e.b.WriteString("(" + strings.Join(params, ", ") + ") => { ")
	if split {
		e.list(body)
	} else {
		e.statements(body[:len(body)-1])
		e.stmt(body[len(body)-1])
	}
	e.b.WriteString("}")
	return e.b.String()
}

// local names v, writing its declaration when declare is set.
func (e *emitter) local(v *types.Var, declare bool) string {
	name := "v" + strconv.Itoa(len(e.names))
	e.names[v] = name
	if declare {
		e.b.WriteString("let " + name + "; ")
	}
	return name
}

// apply calls a translation with the locals of its captures; a field
// path, as c.Money, reads the field of its local.
func (e *emitter) apply(js transpile.JS) string {
	args := make([]string, len(js.Captures))
	for i, v := range js.Captures {
		name, ok := e.names[v]
		if root, fields, path := strings.Cut(js.CaptureExprs[i], "."); !ok && path {
			for w, n := range e.names {
				if w.Name() == root {
					name, ok = n+"."+fields, true
				}
			}
		}
		if !ok {
			e.t.Fatalf("%s: capture %s is no local", e.fd.Name.Name, v.Name())
		}
		args[i] = name
	}
	return "(" + js.Source + ")(" + strings.Join(args, ", ") + ")"
}

func (e *emitter) owns(v *types.Var) bool {
	return v.Pos() > e.fd.Body.Pos() && v.Pos() < e.fd.Body.End()
}

func (e *emitter) check(js transpile.JS, err error) transpile.JS {
	if err != nil {
		e.t.Fatalf("%s: %v", e.fd.Name.Name, err)
	}
	return js
}

func (e *emitter) expr(x ast.Expr) string {
	return e.apply(e.check(transpile.Expr(e.pkg.Fset, e.pkg.Info, e.pkg.Files, x, transpile.BrowserLocals)))
}

// outs writes the destructuring target of a list's Out, declaring the new
// locals first unless the target is itself a declaration.
func (e *emitter) outs(js transpile.JS, declare bool) string {
	names := make([]string, len(js.Out))
	for i, v := range js.Out {
		name, ok := e.names[v]
		if !ok {
			name = e.local(v, declare)
		}
		names[i] = name
	}
	return "[" + strings.Join(names, ", ") + "]"
}

// statements writes list as one {{ }}.
func (e *emitter) statements(list []ast.Stmt) {
	js := e.check(transpile.Statements(e.pkg.Fset, e.pkg.Info, e.pkg.Files, list, e.owns, transpile.BrowserLocals))
	e.b.WriteString(e.outs(js, true) + " = " + e.apply(js) + "; ")
}

func (e *emitter) list(list []ast.Stmt) {
	for _, s := range list {
		e.stmt(s)
	}
}

func (e *emitter) stmt(s ast.Stmt) {
	switch s := s.(type) {
	case *ast.ReturnStmt:
		if c, ok := s.Results[0].(*ast.CallExpr); ok && types.ExprString(c.Fun) == "calls" {
			e.b.WriteString("return enc(" + e.names[e.use(c.Args[0])] + ".map((h) => h())); ")
			return
		}
		e.b.WriteString("return enc(" + e.expr(s.Results[0]) + "); ")
	case *ast.DeclStmt:
		if vs := s.Decl.(*ast.GenDecl).Specs[0].(*ast.ValueSpec); vs.Names[0].Name == "handlers" {
			e.b.WriteString("let " + e.local(e.pkg.Info.Defs[vs.Names[0]].(*types.Var), false) + " = []; ")
			return
		}
		e.statements([]ast.Stmt{s})
	case *ast.AssignStmt:
		if c, ok := s.Rhs[0].(*ast.CallExpr); ok && types.ExprString(c.Fun) == "append" && types.ExprString(c.Args[0]) == "handlers" {
			// A handler: created now, run after the loop.
			e.b.WriteString(e.names[e.use(c.Args[0])] + ".push(() => " + e.expr(c.Args[1]) + "()); ")
			return
		}
		e.statements([]ast.Stmt{s})
	case *ast.BlockStmt:
		e.b.WriteString("{ ")
		e.list(s.List)
		e.b.WriteString("} ")
	case *ast.BranchStmt:
		e.b.WriteString(s.Tok.String() + "; ")
	case *ast.IfStmt:
		e.ifStmt(s)
	case *ast.SwitchStmt:
		e.switchStmt(s)
	case *ast.ForStmt:
		e.forStmt(s)
	case *ast.RangeStmt:
		e.rangeStmt(s)
	default:
		e.statements([]ast.Stmt{s})
	}
}

func (e *emitter) use(x ast.Expr) *types.Var { return e.pkg.Info.Uses[x.(*ast.Ident)].(*types.Var) }

// ifStmt writes an initializer in a block around its if, as the design
// of the generator does, and an else if with one as a nested block.
func (e *emitter) ifStmt(s *ast.IfStmt) {
	e.b.WriteString("{ ")
	if s.Init != nil {
		e.statements([]ast.Stmt{s.Init})
	}
	e.b.WriteString("if (" + e.expr(s.Cond) + ") ")
	e.stmt(s.Body)
	if s.Else != nil {
		e.b.WriteString("else { ")
		e.stmt(s.Else)
		e.b.WriteString("} ")
	}
	e.b.WriteString("} ")
}

func (e *emitter) switchStmt(s *ast.SwitchStmt) {
	e.b.WriteString("{ ")
	if s.Init != nil {
		e.statements([]ast.Stmt{s.Init})
	}
	tag := ""
	if s.Tag != nil {
		tag = "tag" + strconv.Itoa(len(e.names))
		e.b.WriteString("const " + tag + " = " + e.expr(s.Tag) + "; ")
	}
	var def *ast.CaseClause
	keyword := "if"
	for _, c := range s.Body.List {
		cc := c.(*ast.CaseClause)
		if cc.List == nil {
			def = cc
			continue
		}
		var tests []string
		for _, x := range cc.List {
			switch {
			case tag != "" && e.pkg.Info.Types[x].IsNil():
				// case nil of an optional tag, as the generator writes it.
				tests = append(tests, tag+" === null")
			case tag != "":
				tests = append(tests, tag+" === "+e.expr(x))
			default:
				tests = append(tests, e.expr(x))
			}
		}
		e.b.WriteString(keyword + " (" + strings.Join(tests, " || ") + ") { ")
		e.list(cc.Body)
		e.b.WriteString("} ")
		keyword = "else if"
	}
	if def != nil {
		if keyword == "if" {
			e.b.WriteString("{ ")
		} else {
			e.b.WriteString("else { ")
		}
		e.list(def.Body)
		e.b.WriteString("} ")
	}
	e.b.WriteString("} ")
}

// forStmt declares the initializer's variables in the loop's header, so
// that JavaScript gives each iteration its own as Go does.
func (e *emitter) forStmt(s *ast.ForStmt) {
	var init, cond, post string
	if s.Init != nil {
		js := e.check(transpile.Statements(e.pkg.Fset, e.pkg.Info, e.pkg.Files, []ast.Stmt{s.Init}, e.owns, transpile.BrowserLocals))
		init = "let " + e.outs(js, false) + " = " + e.apply(js)
	}
	if s.Cond != nil {
		cond = " " + e.expr(s.Cond)
	}
	if s.Post != nil {
		js := e.check(transpile.Statements(e.pkg.Fset, e.pkg.Info, e.pkg.Files, []ast.Stmt{s.Post}, e.owns, transpile.BrowserLocals))
		post = e.outs(js, false) + " = " + e.apply(js)
	}
	if e.bodyPost {
		e.b.WriteString("for (" + init + ";" + cond + ";) { ")
		e.list(s.Body.List)
		e.b.WriteString(post + "; } ")
		return
	}
	e.b.WriteString("for (" + init + ";" + cond + "; " + post + ") ")
	e.stmt(s.Body)
}

// rangeStmt writes a range over a slice or an int from Range: the operand
// is evaluated once, and each iteration declares its own variables.
func (e *emitter) rangeStmt(s *ast.RangeStmt) {
	js := e.check(transpile.Range(e.pkg.Fset, e.pkg.Info, e.pkg.Files, s, transpile.BrowserLocals))
	n := strconv.Itoa(len(e.names))
	k, x := "k"+n, "x"+n
	isSlice := false
	if _, ok := e.pkg.Info.TypeOf(s.X).Underlying().(*types.Slice); ok {
		isSlice = true
		e.b.WriteString("for (let " + x + " = " + e.apply(js) + ", " + k + " = 0; " + k + " < " + x + ".length; " + k + "++) { ")
	} else {
		e.b.WriteString("for (let " + x + " = " + e.apply(js) + ", " + k + " = 0n; " + k + " < " + x + "; " + k + "++) { ")
	}
	for i, v := range []ast.Expr{s.Key, s.Value} {
		id, ok := v.(*ast.Ident)
		if !ok || id.Name == "_" || s.Tok != token.DEFINE {
			continue
		}
		value := k
		switch {
		case i == 1:
			value = x + "[" + k + "]"
		case isSlice:
			value = "BigInt(" + k + ")"
		}
		e.b.WriteString("let " + e.local(e.pkg.Info.Defs[id].(*types.Var), false) + " = " + value + "; ")
	}
	e.stmt(s.Body)
	e.b.WriteString("} ")
}
