package uitest

import (
	"sync"
	"testing"

	"github.com/yspoof/templstack/ui/internal/link"
)

// ServerEvent is a server event that ui.Emit or ui.EmitFor accepted: the
// event's name, the audience of EmitFor ("" for Emit) and the detail as
// the pages receive it.
type ServerEvent struct {
	Name     string
	Audience string
	Detail   string
}

// Emits records the server events accepted since RecordEmits.
type Emits struct {
	mu    sync.Mutex
	taken []ServerEvent
}

// RecordEmits records every server event that ui.Emit and ui.EmitFor
// accept from now until the end of t, with no live connection: a refused
// one (an undeclared event, a detail over the limit) panics in a test
// binary instead. The record is the program's: a test that runs in
// parallel with another that emits sees its events too. It starts no
// goroutine, so it works in a testing/synctest bubble.
func RecordEmits(t testing.TB) *Emits {
	t.Helper()
	e := &Emits{}
	t.Cleanup(link.WatchEmits(func(name, audience, detail string) {
		e.mu.Lock()
		defer e.mu.Unlock()
		e.taken = append(e.taken, ServerEvent{Name: name, Audience: audience, Detail: detail})
	}))
	return e
}

// Taken returns the server events recorded so far, in the order they were
// accepted.
func (e *Emits) Taken() []ServerEvent {
	e.mu.Lock()
	defer e.mu.Unlock()
	return append([]ServerEvent(nil), e.taken...)
}
