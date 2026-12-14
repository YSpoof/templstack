// Command app is the application of the development loop's real test: it
// serves a page with its version on the address given as its argument.
package main

import (
	"fmt"
	"net/http"
	"os"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, "<!DOCTYPE html><html><body><p>%s</p><p>TEMPL_DEV_MODE=[%s]</p><p>TEMPLSTACK_DEV=[%s]</p></body></html>",
			version, os.Getenv("TEMPL_DEV_MODE"), os.Getenv("TEMPLSTACK_DEV"))
	})
	if err := http.ListenAndServe(os.Args[1], nil); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
