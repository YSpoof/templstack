package ui_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
)

// Store stands in for an application's dependency.
type Store struct{ name string }

type storeKey struct{}

// withStore and StoreFrom are those of docs/routing.md ("Generating, and
// main.go").
func withStore(store *Store, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), storeKey{}, store)))
	})
}

func StoreFrom(ctx context.Context) *Store { return ctx.Value(storeKey{}).(*Store) }

// The outer mux and the wrapper of docs/routing.md, around a stand-in for
// the generated Handler() that reads the store as a component reads it from
// ctx.
func Example_mount() {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "page ", r.URL.Path, " store ", StoreFrom(r.Context()).name)
	})
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "ok") })
	mux.Handle("/", handler)
	h := withStore(&Store{name: "main"}, mux)
	for _, target := range []string{"/healthz", "/posts", "/_templstack/call/x"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
		fmt.Printf("%d %q\n", rec.Code, rec.Body)
	}
	// Output:
	// 200 "ok"
	// 200 "page /posts store main"
	// 200 "page /_templstack/call/x store main"
}
