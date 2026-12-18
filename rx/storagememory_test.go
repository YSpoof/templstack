package rx_test

import (
	"context"
	"strings"
	"testing"

	"github.com/yspoof/templstack/rx"
)

// memTrack is a struct value of a Memory signal.
type memTrack struct {
	Title string
	Tags  []string
	Plays int
}

// Requirement "Declaring memory signals": the declarations of one key in a
// render agree when the type and the encoded initial value are equal, so
// two struct values compare by their fields, deeply (a slice by its
// elements), not by identity; a different field, element or type is a panic,
// and a nil slice agrees with an empty one: both are [] on the wire. The types outside the reactive
// vocabulary (int64, uint, a pointer) are refused before any comparison;
// so is an empty key.
func TestMemoryDeclarationsAgree(t *testing.T) {
	const disagree = `Memory: key "k" declared in this render with another type or initial value`
	const vocabulary = `Memory: key "k": type `
	for _, c := range []struct {
		name          string
		first, second func(ctx context.Context)
		want          string
	}{
		{"equal structs",
			func(ctx context.Context) { rx.Memory(ctx, "k", memTrack{"a", []string{"x", "y"}, 1}) },
			func(ctx context.Context) { rx.Memory(ctx, "k", memTrack{"a", []string{"x", "y"}, 1}) },
			""},
		{"another field",
			func(ctx context.Context) { rx.Memory(ctx, "k", memTrack{"a", nil, 1}) },
			func(ctx context.Context) { rx.Memory(ctx, "k", memTrack{"a", nil, 2}) },
			disagree},
		{"another element",
			func(ctx context.Context) { rx.Memory(ctx, "k", memTrack{"a", []string{"x", "y"}, 1}) },
			func(ctx context.Context) { rx.Memory(ctx, "k", memTrack{"a", []string{"x", "z"}, 1}) },
			disagree},
		{"nil and empty slice",
			func(ctx context.Context) { rx.Memory(ctx, "k", memTrack{"a", nil, 1}) },
			func(ctx context.Context) { rx.Memory(ctx, "k", memTrack{"a", []string{}, 1}) },
			""},
		{"int and float64",
			func(ctx context.Context) { rx.Memory(ctx, "k", 1) },
			func(ctx context.Context) { rx.Memory(ctx, "k", 1.0) },
			disagree},
		{"int and int64",
			func(ctx context.Context) { rx.Memory(ctx, "k", 1) },
			func(ctx context.Context) { rx.Memory(ctx, "k", int64(1)) },
			vocabulary + "int64 is not a value of the reactive vocabulary; use int and convert at the boundary, as int(id)"},
		{"int and uint",
			func(ctx context.Context) { rx.Memory(ctx, "k", 1) },
			func(ctx context.Context) { rx.Memory(ctx, "k", uint(1)) },
			vocabulary + "uint is not a value of the reactive vocabulary; use int and convert at the boundary, as int(id)"},
		{"pointer to a struct",
			func(ctx context.Context) { rx.Memory(ctx, "k", &memTrack{"a", nil, 1}) },
			func(ctx context.Context) {},
			vocabulary + "*rx_test.memTrack is not a value of the reactive vocabulary"},
		{"empty key",
			func(ctx context.Context) { rx.Memory(ctx, "", 1) },
			func(ctx context.Context) {},
			`Memory: key "" is not an ASCII letter followed by ASCII letters, digits, ., _, - and :, at most 64 bytes, not starting with templstack`},
	} {
		t.Run(c.name, func(t *testing.T) {
			ctx := pageAt("/")
			got := func() (msg string) {
				defer func() {
					if p := recover(); p != nil {
						msg, _ = p.(string)
					}
				}()
				c.first(ctx)
				c.second(ctx)
				return ""
			}()
			switch {
			case c.want == "" && got != "":
				t.Errorf("panic %q, want none", got)
			case !strings.Contains(got, c.want):
				t.Errorf("panic %q, want %q", got, c.want)
			}
		})
	}
}
