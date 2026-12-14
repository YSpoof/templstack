// Command testcompare checks that a rewrite of test files kept their
// checks. It compares the test files of the given directories at a commit
// with those of the working tree, function by function, and prints each
// difference with the function and what changed; it exits 1 when there is
// one. Never shipped; run it from the repository's root:
//
//	scripts/capped.sh go run ./internal/testcompare [-base REV] [-run-before FILE -run-after FILE] DIR...
//
// A record is kept for every test function and every function that takes a
// *testing.T or a testing.TB, such as a helper. For each it compares:
//
//   - the literals that are an operand of == or !=, or an argument of a
//     check call (Contains, HasPrefix, Equal, DeepEqual and the like);
//   - the literals of every composite literal in its body, so a case table
//     counts whether it is ranged over directly or held in a variable;
//   - the count of calls of Error, Errorf, Fatal, Fatalf, Skip, Skipf and
//     SkipNow, reporting a skip that was added;
//   - the count of t.Run calls, and the names of those with a literal name.
//
// With -run-before and -run-after, two outputs of go test -v, it also
// compares the names of the tests and subtests that ran (=== RUN lines),
// which covers subtest names built at run time.
//
// What it cannot see: a check without a literal whose Error or Fatal call
// moved to a helper that is not a function of a test file (the counts move
// with it); a changed condition with the same literals and calls (== made
// !=, a variable compared with another); literals built at run time; a
// check that no longer runs because the code before it returns; and test
// files outside the given directories. Its output is a list to review, not
// a proof.
package main
