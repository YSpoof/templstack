package uitest

import (
	"time"

	"github.com/yspoof/templstack/ui/internal/link"
)

// TimeLimit is the time limit one declaration was given with ui.TimeLimit:
// its Kind, "procedure", "form", "resource" or "shard" (the kinds of
// templstack:error's events), or "upload" for the hook limit of a form's
// direct uploads (ui.DirectUpload's HookLimit), its Name and its Limit,
// ui.NoLimit for no limit, else in whole milliseconds, as it travels to the
// browser.
type TimeLimit struct {
	Kind, Name string
	Limit      time.Duration
}

// DeclaredTimeLimits returns every procedure, form, resource and shard
// declared in this process with ui.TimeLimit, and every form whose direct
// uploads declare a HookLimit, sorted by kind, then name: a
// test pins the limits of the application's declarations, or finds the ones
// that wait long. A declaration without ui.TimeLimit, which waits the
// browser's default 30 s, is not listed, nor is a stream, which takes none.
// Its list is the declarations of the whole test binary, the package's own
// tests' and its dependencies' included.
func DeclaredTimeLimits() []TimeLimit {
	declared := link.DeclaredLimits()
	list := make([]TimeLimit, len(declared))
	for i, d := range declared {
		list[i] = TimeLimit(d)
	}
	return list
}
