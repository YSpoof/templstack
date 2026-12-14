package cases

import "github.com/yspoof/templstack/rx"

// PathOptions cannot be captured as a whole, for its unexported field, so
// an expression captures each field path it reads on its own.
type PathOptions struct {
	Step, Base int
	Label      string
	Tags       []string
	Inner      PathInner
	secret     int
}

// PathInner can be captured as a whole.
type PathInner struct {
	Scale float64
	Name  string
}

// PathOpts is what the path cases read; the test in internal/coherence
// (paths_test.go) sets it before each call.
var PathOpts PathOptions

// Paths read field paths of PathOpts. It is no map[string]any, so the main
// harness, which passes every value as a parameter, does not take it.
var Paths = map[string]func() string{
	"pathText":   func() string { return PathOpts.Label + rx.Format(PathOpts.Step*PathOpts.Base) + PathOpts.Inner.Name },
	"pathTwice":  func() string { return rx.Format(PathOpts.Step + PathOpts.Step) },
	"pathFloat":  func() string { return rx.Format(PathOpts.Inner.Scale / 4) },
	"pathStruct": func() string { in := PathOpts.Inner; return in.Name + rx.Format(in.Scale) },
	"pathIndex":  func() string { return PathOpts.Tags[PathOpts.Step] },
	"pathDivide": func() string { return rx.Format(PathOpts.Base / PathOpts.Step) },
}

// secretOf keeps the unexported field in use.
func secretOf(o PathOptions) int { return o.secret }

var _ = secretOf
