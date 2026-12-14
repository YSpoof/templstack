package api

import "github.com/yspoof/templstack/rx"

// OptimisticCases are the expressions of SetOptimistic.
var OptimisticCases = map[string]any{
	"optimistic":     func() { flag.SetOptimistic(true) },
	"optimisticCall": func() { flag.SetOptimistic(!flag.Get()); count.Set(double.Call(count.Get())) },
	"optimisticEvent": func(e rx.Event) {
		label.SetOptimistic(e.Value())
	},
	"optimisticDispatch": func() { rx.Dispatch("app:x"); flag.SetOptimistic(true) },
	"optimisticEffect":   func(q string) { label.SetOptimistic(q) },
	"optimisticSize":     func(w, h int) { count.SetOptimistic(w * h) },
	"optimisticRefresh":  func() { label.SetOptimistic("go"); results.Refresh() },
}
