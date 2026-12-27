package ui_test

import (
	"fmt"

	"github.com/yspoof/templstack/ui"
)

func ExampleValidText() {
	header := "Mozilla/5.0 \xff\xfe" // a header holds any bytes
	fmt.Println(ui.ValidText(header))
	fmt.Println(ui.ValidText("café"))
	// Output:
	// Mozilla/5.0 ��
	// café
}
