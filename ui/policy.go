package ui

import (
	"fmt"

	"github.com/yspoof/templstack/internal/render"
)

// CallPolicy says what the browser does when a procedure is called while a
// call of it is still under way on the page. It is given where the
// procedure is declared, among the options of NewProc0 to NewProc3:
//
//	var pay = ui.NewProc1("shop.pay", payFn, ui.Drop)
//
// The policy is a browser behaviour, kept per procedure and page. The
// server serves every call it receives: another tab, a reload or a script
// can still call twice, so a procedure whose effect must not happen twice
// has to enforce that itself, with an idempotency key or a database
// constraint.
type CallPolicy int

const (
	// Overlap sends every call at once; each answer reaches its own
	// handler. It is the default.
	Overlap CallPolicy = iota
	// Drop does nothing for a call made while one is under way: no request
	// is sent, and the handler stops at that Call without an error report.
	Drop
	// Latest sends a new call at once and aborts the request of the call
	// under way, whose handler stops at its Call without an error report.
	// The server may already have run the earlier call, or may still run it
	// to its end: aborting cancels the request's context, which only a
	// function that watches cx.Context() notices. Its result is ignored.
	Latest
	// Queue sends a call only after every earlier call of the procedure has
	// ended, in order. A failure does not stop the calls behind it; a
	// redirect drops them.
	Queue
)

// policyNames are the wire names of the policies other than Overlap, which
// travels as the procedure's name alone. browser/testdata/procedures.json
// pins them for both sides.
var policyNames = map[CallPolicy]string{Drop: "drop", Latest: "latest", Queue: "queue"}

// onePolicy returns the policy of the procedure or stream name from the
// policies among the options of its constructor, and panics on more than
// one or an unknown value.
func onePolicy(name string, policy []CallPolicy) CallPolicy {
	switch {
	case len(policy) == 0:
		return Overlap
	case len(policy) > 1:
		panic(fmt.Sprintf("ui: procedure %q is declared with %d policies; give at most one", name, len(policy)))
	case policy[0] != Overlap && policyNames[policy[0]] == "":
		panic(fmt.Sprintf("ui: procedure %q is declared with the unknown policy %d; use ui.Overlap, ui.Drop, ui.Latest or ui.Queue", name, policy[0]))
	}
	return policy[0]
}

func init() {
	render.ProcPolicy = func(name string) string {
		if p := lookupEntry(name); p != nil {
			return policyNames[p.policy]
		}
		return ""
	}
	render.ProcRefreshes = func(name string) (shards, resources []string) {
		if p := lookupEntry(name); p != nil {
			d := p.refreshes()
			return d.shards, d.resources
		}
		return nil, nil
	}
	render.StreamRestarts = func(name string) bool {
		p := lookupEntry(name)
		return p != nil && p.stream != nil && p.stream.restart
	}
}
