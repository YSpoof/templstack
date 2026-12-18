// Command templstack generates the Go code of templ files, with the reactive
// markers of package rx translated, and the route handler of each route
// tree; it replaces `templ generate`. templstack dev runs the development
// loop: it generates, builds and runs the application, and does so again
// after every change, while the browser reloads the page. A route tree
// with styles/app.css also gets its stylesheet built with the pinned
// Tailwind CSS compiler; templstack daisyui vendors daisyUI into it.
// templstack generate fails for a page that the browser cannot render as
// the server does (the universal rule): -explain prints each page's
// verdict, -explain=all every construct that stops one (-json: a page per
// line), and -mark writes //templstack:server todo: above each such page.
// templstack generate walks each directory given, the current one without
// any; dir/... and ... (./...), the go command's spelling, mean the same.
//
//	templstack generate [-explain | -explain=all [-json] | -mark] [directory...]
//	templstack dev [package] [-- args...]
//	templstack daisyui [directory]
//
// TEMPLSTACK_TAILWIND names an installed Tailwind CSS compiler to use instead
// of the pinned download, TEMPLSTACK_TAILWIND_SHA256 vouches for one that is
// not the pinned release (docs/styles.md).
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	// The development loop runs the application in a process group of its
	// own, so it must hear these signals to stop it.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	status := run(ctx, os.Args[1:], wd, os.Stdout, os.Stderr)
	stop()
	os.Exit(status)
}
