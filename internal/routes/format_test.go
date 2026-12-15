package routes_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/routes"
)

// TestFormatErrorNamesFile: invalid Go from the generator is an error that
// names the file and shows the lines around the position.
func TestFormatErrorNamesFile(t *testing.T) {
	_, err := routes.Formatted("routes_templstack.go", []byte("package p\n\nfunc f() {\n\tx := \n}\n"))
	if err == nil {
		t.Fatal("no error for invalid Go")
	}
	for _, want := range []string{"routes_templstack.go", "is not valid Go", "func f() {", fmt.Sprintf("%5d  ", 5)} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("no %q in %v", want, err)
		}
	}
}
