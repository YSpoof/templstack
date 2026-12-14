package cases

// Names covers Go names that are reserved or special in JavaScript, and the
// blank identifier.
var Names = map[string]any{
	"nameClassNew":        func(class, new int) int { return class - new },
	"nameLetFunction":     func(let, function string) string { return let + function },
	"nameAwaitThis":       func(await, this int) bool { return await < this },
	"nameEvalArguments":   func(eval, arguments float64) float64 { return eval / arguments },
	"nameStrictReserved":  func(yield, static int) int { return yield * static },
	"nameFutureReserved":  func(enum, implements bool) bool { return enum && !implements },
	"nameGlobalNumber":    func(Number, BigInt int) float64 { return float64(Number) + float64(BigInt) },
	"nameGlobalUndefined": func(undefined, NaN float64) float64 { return undefined - NaN },
	"nameLocals": func(n int) int {
		class := n
		new := class + 1
		let := new * 2
		return let
	},
	// Not ASCII. U+2E2F is a letter in Go but not allowed in a JavaScript name.
	"nameUnicode":    func(é, 名前, ⸯ int) int { return é - 名前*2 + ⸯ },
	"nameBlankParam": func(_ int, x int) int { return x + 1 },
	// The assigned value is evaluated, so it panics when b is zero.
	"nameBlankAssign": func(a, b int) int { _ = a / b; return a },
	"nameShadowReserved": func(this int) int {
		arguments := this
		{
			this := arguments + 1
			_ = this
		}
		return this
	},
}
