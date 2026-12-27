//go:build !neverset

package target

// Built is declared in a file with a build constraint, which every test
// run satisfies.
const Built = "built"
