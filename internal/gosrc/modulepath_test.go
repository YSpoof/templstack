package gosrc

import "testing"

// TestModulePathSpellings: the module line of a go.mod as its author may
// write it: bare, in double quotes or back quotes (go.mod's strings), with
// a comment after it; a path in single quotes, which go.mod does not know,
// is returned as written (the go command refuses that file); quotes that do
// not close are an error. The block form, module ( ... ), holds the path on
// a line of its own.
func TestModulePathSpellings(t *testing.T) {
	for name, c := range map[string]struct {
		data, want string
		fails      bool
	}{
		"bare":                       {"module example.com/app\n\ngo 1.27\n", "example.com/app", false},
		"double quotes":              {"module \"example.com/app\"\n", "example.com/app", false},
		"back quotes":                {"module `example.com/app`\n", "example.com/app", false},
		"single quotes":              {"module 'example.com/app'\n", "'example.com/app'", false},
		"unbalanced double quote":    {"module \"example.com/app\n", "", true},
		"unbalanced back quote":      {"module `example.com/app\n", "", true},
		"a quote that closes wrong":  {"module \"example.com/app`\n", "", true},
		"a trailing comment":         {"module example.com/app // the app\n", "example.com/app", false},
		"quoted, a trailing comment": {"module \"example.com/app\" // the app\n", "example.com/app", false},
		"a comment before":           {"// the app\nmodule example.com/app\n", "example.com/app", false},
		"indented, a tab between":    {"\tmodule\texample.com/app\r\n", "example.com/app", false},
		"a block":                    {"module (\n\texample.com/app\n)\n\ngo 1.27\n", "example.com/app", false},
		"a block, no space, quotes":  {"module(\r\n\r\n\t// the app\r\n\t\"example.com/app\" // it\r\n)\r\n", "example.com/app", false},
		"a block, a comment after (": {"module ( // the app\n\texample.com/app\n)\n", "example.com/app", false},
		"an empty block":             {"module (\n)\n\ngo 1.27\n", "", true},
		"a block not closed":         {"module (\n", "", true},
		"no module line":             {"go 1.27\n", "", true},
		"module alone":               {"module\n", "", true},
		"empty":                      {"", "", true},
	} {
		got, err := ModulePath("go.mod", []byte(c.data))
		if got != c.want || (err != nil) != c.fails {
			t.Errorf("%s: ModulePath = %q, %v; want %q, an error: %v", name, got, err, c.want, c.fails)
		}
	}
}
