package main

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// fixture returns the records of the fixture's before and after files,
// after with each pair of edit replaced.
func fixture(t *testing.T, edit ...string) (before, after records) {
	t.Helper()
	read := func(name string) string {
		src, err := os.ReadFile("fixture/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return string(src)
	}
	return pair(t, read("before.txt"), strings.NewReplacer(edit...).Replace(read("after.txt")))
}

// pair returns the records of two sources of package example.
func pair(t *testing.T, before, after string) (records, records) {
	t.Helper()
	b, a := records{}, records{}
	if err := b.add("example", "before_test.go", []byte(before)); err != nil {
		t.Fatal(err)
	}
	if err := a.add("example", "after_test.go", []byte(after)); err != nil {
		t.Fatal(err)
	}
	return b, a
}

// differs checks that the pair's differences are want.
func differs(t *testing.T, before, after string, want ...string) {
	t.Helper()
	if got := compare(pair(t, "package example\n"+before, "package example\n"+after)); !slices.Equal(got, want) {
		t.Errorf("differences:\n got %q\nwant %q", got, want)
	}
}

// A rewrite that keeps every check passes, though its calls changed.
func TestKept(t *testing.T) {
	if diffs := compare(fixture(t)); len(diffs) != 0 {
		t.Errorf("differences: %q", diffs)
	}
}

// A changed literal fails with the function and the literal, lost and
// added.
func TestChangedLiteral(t *testing.T) {
	diffs := compare(fixture(t, "Twice that is 0", "Twice that is 1"))
	want := []string{
		`example.TestPage: literal "Twice that is 0" lost (1 before, 0 after)`,
		`example.TestPage: literal "Twice that is 1" added (0 before, 1 after)`,
	}
	if !slices.Equal(diffs, want) {
		t.Errorf("differences:\n got %q\nwant %q", diffs, want)
	}
	if diffs := compare(fixture(t, "page.Status != 200", "page.Status != 201")); len(diffs) != 2 || !strings.Contains(diffs[0], `"200" lost`) {
		t.Errorf("a status: %q", diffs)
	}
}

// A lost subtest fails with the function, the subtest's name and the count
// of t.Run.
func TestLostSubtest(t *testing.T) {
	diffs := compare(fixture(t, `t.Run("redirect"`, `run("redirect"`))
	want := []string{`example.TestPage: call "Run" lost (1 before, 0 after)`, `example.TestPage: subtest "redirect" lost (1 before, 0 after)`}
	if !slices.Equal(diffs, want) {
		t.Errorf("differences:\n got %q\nwant %q", diffs, want)
	}
}

// A removed or added function is a difference.
func TestRemovedTest(t *testing.T) {
	diffs := compare(fixture(t, "func TestPage(", "func TestHome("))
	if !slices.Equal(diffs, []string{"example.TestPage: function removed", "example.TestHome: function added"}) {
		t.Errorf("differences: %q", diffs)
	}
}

// A case table held in a variable is read as one ranged over directly.
func TestTableInVariable(t *testing.T) {
	const before = `func TestA(t *testing.T) {
	wants := []string{"a", "b"}
	for _, w := range wants {
		check(t, w)
	}
}`
	differs(t, before, before)
	differs(t, before, strings.Replace(before, `"b"`, `"c"`, 1),
		`example.TestA: literal "b" lost (1 before, 0 after)`, `example.TestA: literal "c" added (0 before, 1 after)`)
	differs(t, `func TestA(t *testing.T) { cases := map[string]int{"x": 1}; _ = cases }`, `func TestA(t *testing.T) { cases := map[string]int{"x": 2}; _ = cases }`,
		`example.TestA: literal "1" lost (1 before, 0 after)`, `example.TestA: literal "2" added (0 before, 1 after)`)
}

// A check without a literal counts by its report: a lost Errorf or Fatal
// is a difference; an added skip is named; fmt.Errorf is no report.
func TestReportCalls(t *testing.T) {
	const before = `func TestA(t *testing.T) {
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Errorf("not ok")
	}
	_ = fmt.Errorf("x")
}`
	differs(t, before, before)
	differs(t, before, strings.Replace(before, "if !ok {\n\t\tt.Errorf(\"not ok\")\n\t}\n", "", 1),
		`example.TestA: call "Error" lost (1 before, 0 after)`)
	differs(t, before, strings.Replace(before, "t.Fatal(err)", "t.Fatal(err)\n\t\tt.Skip(\"later\")", 1),
		`example.TestA: skip added (0 before, 1 after)`)
	differs(t, "", `func TestB(t *testing.T) { t.Skip("x") }`, "example.TestB: function added", "example.TestB: skip added")
}

// A helper that takes a *testing.T or a testing.TB is a record of its own:
// its checks count, and its removal is a difference.
func TestHelpers(t *testing.T) {
	const helper = `func get(t testing.TB, path string) string {
	if status != 200 {
		t.Fatalf("status %d", status)
	}
	return ""
}
func (s *suite) check(t *testing.T) { t.Error("x") }
func plain(x int) int { return x }`
	differs(t, helper, helper)
	differs(t, helper, strings.Replace(helper, "status != 200", "status != 201", 1),
		`example.get: literal "200" lost (1 before, 0 after)`, `example.get: literal "201" added (0 before, 1 after)`)
	differs(t, helper, "", "example.get: function removed", "example.suite.check: function removed")
}

// Subtests count by their t.Run calls, whatever their names.
func TestRunCount(t *testing.T) {
	const before = `func TestA(t *testing.T) {
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {})
	}
	t.Run(name, func(t *testing.T) {})
}`
	differs(t, before, before)
	differs(t, before, strings.Replace(before, "\tt.Run(name, func(t *testing.T) {})\n", "", 1),
		`example.TestA: call "Run" lost (2 before, 1 after)`)
}

// The names go test -v ran compare between two outputs, names built at run
// time included.
func TestCompareRuns(t *testing.T) {
	const before = "=== RUN   TestA\n=== RUN   TestA/case_1\n--- PASS: TestA (0.00s)\n    --- PASS: TestA/case_1 (0.00s)\n=== RUN   TestB\n"
	if diffs := compareRuns(before, before); len(diffs) != 0 {
		t.Errorf("the same run: %q", diffs)
	}
	after := strings.Replace(before, "=== RUN   TestA/case_1\n", "", 1)
	if diffs := compareRuns(before, after); !slices.Equal(diffs, []string{`go test -v: run "TestA/case_1" lost (1 before, 0 after)`}) {
		t.Errorf("a lost subtest: %q", diffs)
	}
}
