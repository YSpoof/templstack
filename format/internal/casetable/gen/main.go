// Command gen writes browser/caseTable.js from the running Go's unicode
// tables. Run it from the module's root or through go generate:
//
//	scripts/capped.sh go generate ./format
package main

import (
	"log"
	"os"
	"path/filepath"

	"github.com/yspoof/templstack/format/internal/casetable"
)

func main() {
	// go generate runs in the package's directory, format/.
	path := casetable.Path
	if _, err := os.Stat("doc.go"); err == nil {
		path = filepath.Join("..", path)
	}
	if err := os.WriteFile(path, []byte(casetable.Source()), 0o644); err != nil {
		log.Fatal(err)
	}
}
