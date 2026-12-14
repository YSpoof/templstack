// Command eventgen writes on/events_gen.go, the functions of package
// github.com/yspoof/templstack/on, from the event table of the generator. Run it with
// `go generate ./on`.
package main

import (
	"log"
	"os"

	"github.com/yspoof/templstack/internal/templgen"
)

func main() {
	if err := os.WriteFile("events_gen.go", templgen.OnSource(), 0o666); err != nil {
		log.Fatal(err)
	}
}
