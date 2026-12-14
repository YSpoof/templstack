package ui_test

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/yspoof/templstack/ui"
)

func ExampleOnError() {
	ui.OnError(func(r *http.Request, f ui.Failure) {
		slog.ErrorContext(context.WithoutCancel(r.Context()), "report", "kind", f.Kind, "name", f.Name, "status", f.Status, "error", f.Err)
	})
}

// The helper of "Work after the answer" in docs/server.md.
var (
	afterSlots = make(chan struct{}, 16) // at most 16 at a time
	afterWork  sync.WaitGroup
)

// after runs work with ctx's values, its own deadline and a recover; the
// caller waits for a slot when all are taken.
func after(ctx context.Context, work func(ctx context.Context)) {
	afterSlots <- struct{}{}
	afterWork.Go(func() {
		defer func() { <-afterSlots }()
		defer func() {
			if v := recover(); v != nil {
				slog.Error("work after the answer panicked", "panic", v)
			}
		}()
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		work(ctx)
	})
}

func Example_workAfterTheAnswer() {
	_ = ui.NewProc1("example.signUp", func(cx *ui.Cx, to string) bool {
		after(cx, func(ctx context.Context) { _ = ctx /* mail.Send(ctx, to) */ })
		return true
	})
	// In main, after srv.Shutdown(ctx):
	afterWork.Wait()
}
