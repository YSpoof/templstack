package rx_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/yspoof/templstack/rx"
)

func TestAppendSharesNothing(t *testing.T) {
	s := make([]int, 2, 10)
	got := rx.Append(s, 7)
	got[0] = 9
	if s[0] != 0 || !slices.Equal(got, []int{9, 0, 7}) {
		t.Errorf("Append: input %v, result %v", s, got)
	}
}

func TestWithAndWithout(t *testing.T) {
	s := []string{"a", "b", "c"}
	if got := rx.With(s, 1, "x"); !slices.Equal(got, []string{"a", "x", "c"}) {
		t.Errorf("With = %v", got)
	}
	if got := rx.Without(s, 1); !slices.Equal(got, []string{"a", "c"}) {
		t.Errorf("Without = %v", got)
	}
	if !slices.Equal(s, []string{"a", "b", "c"}) {
		t.Errorf("input changed to %v", s)
	}
}

func TestIndexPanics(t *testing.T) {
	for _, tc := range []struct {
		call func()
		want string
	}{
		{func() { rx.With([]int{1, 2, 3}, 3, 0) }, "runtime error: index out of range [3] with length 3"},
		{func() { rx.Without([]int{1}, -1) }, "runtime error: index out of range [-1]"},
	} {
		if got := panicMessage(tc.call); got != tc.want {
			t.Errorf("panic %q, want %q", got, tc.want)
		}
	}
}

func panicMessage(f func()) (message string) {
	defer func() { message = fmt.Sprint(recover()) }()
	f()
	return ""
}
