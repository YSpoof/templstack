package cases

import "github.com/yspoof/templstack/internal/coherence/cases/masks"

// CrossPackage calls functions of another package of the module.
var CrossPackage = map[string]any{
	"crossDigits":    func(s string) string { return masks.Digits(s) },
	"crossCPF":       func(s string) string { return masks.CPF(s) },
	"crossCPFSample": func() string { return masks.CPF("123.456.789-0912") },
	"crossTwice":     func(s string) string { return masks.Digits(s) + masks.CPF(s) },
	"crossPanic":     func(a, n int) int { return masks.PerUnit(a, n) },
	"crossStruct": func(name string, bold bool) string {
		k := masks.Plain
		if bold {
			k = masks.Bold
		}
		return masks.Tag(masks.Item{Name: name, Kind: k})
	},
}
