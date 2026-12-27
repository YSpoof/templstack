package ui

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/yspoof/templstack/internal/render"
)

// stopRender is what a resource's read panics with to end the render it
// runs in: Get returns the result, so it cannot return templ's error.
// stoppable, around every page and shard render, turns it back into err,
// the render's error: render.ErrEnded when the read recorded the render's
// Outcome (a redirect, a chosen status). Anywhere else (Get under
// ui.NewContext in a procedure) it is a panic as any other, its stack
// kept, which reads as err.
type stopRender struct{ err error }

func (s stopRender) Error() string { return s.err.Error() }

// inline returns the result of resource name for args in the render of ctx:
// the one of the render's first read of the same arguments, else the one
// call gives now. A read that fails stops the render (stopRender), the
// later reads of the same arguments too. A read with a consumer's context
// (ref.Consumed) is carried in the render's table.
func inline[T any](ctx context.Context, name string, args []any, call func(cx *Cx) (T, error)) T {
	if name == "" {
		panic("ui: Get of a resource that was never created; assign it with ui.NewResource0 to ui.NewResource3 first")
	}
	rc := render.From(ctx)
	if rc == nil {
		panic(fmt.Sprintf("ui: resource %q: Get needs the ctx of a component; outside a render call its function", name))
	}
	key, err := render.EncodeArgs(args)
	if errors.Is(err, render.ErrNotUTF8) {
		// The visitor's text, as the endpoint's 400: a chosen status. Text
		// of the server's own would answer every visitor so: the author
		// learns of it here, without the value.
		slog.WarnContext(ctx, "ui: a resource read with text that is not valid UTF-8 ends the render with 400", "resource", name, "error", err)
		if !rc.Outcome.Redirected {
			rc.Outcome = render.Outcome{Status: http.StatusBadRequest, Failed: true}
		}
		panic(stopRender{render.ErrEnded})
	}
	if err != nil {
		panic(stopRender{fmt.Errorf("ui: resource %q: %w", name, err)})
	}
	read, ok := rc.LookupResource(name, key)
	if !ok {
		readLiveGen(ctx, rc, name) // before the run (resourcelive.go)
		value, stop := runInline(ctx, rc, name, call)
		read = render.ResourceRead{Name: name, Args: key, Value: value}
		if stop != nil {
			read = render.ResourceRead{Name: name, Args: key, Stop: *stop}
		}
		rc.KeepResource(read)
	}
	if read.Stop != nil {
		panic(read.Stop)
	}
	// Only a read the browser follows publishes the result; a csr=false page
	// has no runtime, and so no table.
	if render.Consumer(ctx) && !noRuntime(ctx) {
		if err := rc.ConsumeResource(name, key); err != nil {
			renderReadFailed(ctx, name) // the render tells it (viewnav.go)
			panic(stopRender{resourceError(name, err)})
		}
	}
	return read.Value.(T)
}

// runInline runs the function of resource name, call, for the render rc of
// ctx and returns its result, or the stop that ends the render: a refused
// placement, a failure, a redirect or a chosen status, which it records in
// rc's Outcome as ui.Redirect and ui.Fail do.
func runInline[T any](ctx context.Context, rc *render.Context, name string, call func(cx *Cx) (T, error)) (T, *stopRender) {
	var zero T
	// Never more than the resource's endpoint shows: the request ran the
	// resource's own chain.
	if err := checkPlacementOf(ctx, resourceEndpoint, name, "read it"); err != nil {
		return zero, &stopRender{err}
	}
	cx := resourceCx(ctx, rc.Request, name)
	value, err := runResource(cx, call)
	status, chosen := errors.AsType[failStatus](err)
	switch {
	case err == nil && cx.redirected:
		rc.Outcome = render.Outcome{Redirected: true, Redirect: cx.redirect, Status: http.StatusSeeOther}
		return zero, &stopRender{render.ErrEnded}
	case chosen:
		if !rc.Outcome.Redirected {
			rc.Outcome = render.Outcome{Status: int(status), Failed: true}
		}
		return zero, &stopRender{render.ErrEnded}
	case err != nil:
		renderReadFailed(ctx, name) // the render tells it (viewnav.go)
		return zero, &stopRender{resourceError(name, err)}
	}
	return value, nil
}

// resourceError returns err, the failure of resource name, naming it; a
// panic's error stays as it is, so the log and the error hook get its
// value and stack, whose frames name the function.
func resourceError(name string, err error) error {
	if _, panicked := err.(*panicError); panicked {
		return err
	}
	return fmt.Errorf("ui: resource %q: %w", name, err)
}

// runResource runs call, the function of a resource, with cx and returns
// its result or what ends the read: a panic's error over everything; nil
// for a redirect (cx.redirected), which wins over a chosen status and a
// returned error; cx.failure (a chosen status, or the error of one outside
// 400 to 599) over a returned error.
func runResource[T any](cx *Cx, call func(cx *Cx) (T, error)) (value T, err error) {
	var returned error
	func() {
		defer recoverPanic(&err)
		value, returned = call(cx)
	}()
	switch {
	case err != nil:
	case cx.redirected:
	case cx.failure != nil:
		err = cx.failure
	default:
		err = returned
	}
	return value, err
}

// readOnlyKey is the key of the context of a resource's function, which
// holds the resource's name: what writes to the visitor's state refuses it
// (writeRecord).
type readOnlyKey struct{}

// resourceCx returns the Cx of a run of resource name, for a read in the
// render of ctx or a request of the endpoint (ctx its context), with r, the
// page's or the endpoint's request: its context holds no render context (a
// resource declares no state and writes no head) and is read only. r may be
// nil (a render outside HTTP).
func resourceCx(ctx context.Context, r *http.Request, name string) *Cx {
	ro := context.WithValue(render.With(ctx, nil), readOnlyKey{}, name)
	if r != nil {
		r = r.WithContext(ro)
	}
	return &Cx{ctx: ro, request: r, resource: name}
}

// writeRecord returns the request record of ctx as record does, for a write
// of caller to the visitor's state (a cookie, a flash, a session), or a read
// that changes it (Flashed consumes the flash), which panics in a resource's
// function: a resource only reads.
func writeRecord(ctx context.Context, caller string) *render.Request {
	if name, ok := ctx.Value(readOnlyKey{}).(string); ok {
		panic(fmt.Sprintf("%s: resource %q only reads: use cookies, flashes and sessions in a procedure, a form's function or a page", caller, name))
	}
	return record(ctx, caller)
}

// writes panics, naming what, the method called, in the Cx of a resource's
// function, which only reads.
func (cx *Cx) writes(what string) {
	if cx.resource != "" {
		panic(fmt.Sprintf("ui: resource %q only reads: %s belongs in a procedure or a form's function", cx.resource, what))
	}
}

// stoppable calls render, the render of a page or shard, and returns its
// error, or the error of a resource's read that stopped it (stopRender).
// Any other panic goes on to the caller's recoverPanic, with its stack.
func stoppable(render func() error) (err error) {
	defer func() {
		if v := recover(); v != nil {
			s, ok := v.(stopRender)
			if !ok {
				panic(v)
			}
			err = s.err
		}
	}()
	return render()
}
