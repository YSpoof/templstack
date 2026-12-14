package cases

// TextForm returns each scalar type unchanged, so the text form of every
// boundary value is compared between rx.Format and $.text.
var TextForm = map[string]any{
	"textFormFloat":  func(f float64) float64 { return f },
	"textFormInt":    func(n int) int { return n },
	"textFormString": func(s string) string { return s },
	"textFormBool":   func(b bool) bool { return b },
}
