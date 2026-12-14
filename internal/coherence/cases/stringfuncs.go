package cases

import (
	"strconv"
	"strings"
)

// StringFuncs covers the mapped calls of packages strings and strconv, over
// every pair of string inputs and on the values of the spec's scenarios.
var StringFuncs = map[string]any{
	"strHasPrefix":   func(s, p string) bool { return strings.HasPrefix(s, p) },
	"strHasSuffix":   func(s, p string) bool { return strings.HasSuffix(s, p) },
	"strContains":    func(s, p string) bool { return strings.Contains(s, p) },
	"strIndex":       func(s, p string) int { return strings.Index(s, p) },
	"strReplaceAll":  func(s, old, now string) string { return strings.ReplaceAll(s, old, now) },
	"strSplit":       func(s, sep string) []string { return strings.Split(s, sep) },
	"strTrimSpace":   func(s string) string { return strings.TrimSpace(s) },
	"strJoin":        func(parts []string, sep string) string { return strings.Join(parts, sep) },
	"strSplitJoin":   func(s, sep string) string { return strings.Join(strings.Split(s, sep), "|") },
	"strItoa":        func(n int) string { return strconv.Itoa(n) },
	"strNamedString": func(l Label) bool { return strings.Contains(string(l), "a") },

	"strPrefixAstral":   func() bool { return strings.HasPrefix("😀a", "😀") },
	"strIndexBytes":     func() int { return strings.Index("é😀,5", ",") },
	"strIndexEmpty":     func() int { return strings.Index("abc", "") },
	"strContainsEmpty":  func() bool { return strings.Contains("abc", "") },
	"strIndexNone":      func() int { return strings.Index("😀", "x") },
	"strReplaceDollar":  func() string { return strings.ReplaceAll("a", "a", "$&$&") },
	"strReplaceEmpty":   func() string { return strings.ReplaceAll("a😀", "", "-") },
	"strReplaceInEmpty": func() string { return strings.ReplaceAll("", "", "-") },
	"strSplitCodePts":   func() []string { return strings.Split("é😀", "") },
	"strSplitEmpty":     func() []string { return strings.Split("", ",") },
	"strSplitNothing":   func() int { return len(strings.Split("", "")) },
	"strJoinParts":      func() string { return strings.Join([]string{"1", "", "😀"}, ".") },
	"strJoinNone":       func() string { return strings.Join([]string{}, ".") },
	"strTrimNextLine":   func() string { return strings.TrimSpace("\u0085a\u3000") },
	"strTrimByteOrder":  func() string { return strings.TrimSpace("\ufeffa ") },
	"strItoaMin":        func() string { return strconv.Itoa(-9223372036854775808) },
}
