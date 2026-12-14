// Written by `go run ./internal/styles/pin`. Review the diff before committing.

package styles

// tailwindVersion is the pinned release of the standalone Tailwind CSS compiler.
const tailwindVersion = "v4.3.5"

// tailwindSums holds the SHA-256 of each platform's compiler. An empty sum
// refuses the download.
var tailwindSums = map[string]string{
	"tailwindcss-linux-arm64":      "ffcd0d21dbd7c605dc12743ff0c0b47debc963c86b399674084c1c8f2c96ecad",
	"tailwindcss-linux-arm64-musl": "564dad3028c029b0c69042c66a7a79873ed7289b73fcb7b37973fbf79cb9a32f",
	"tailwindcss-linux-x64":        "e47695cee3f0d90623a91f3939b08bdee610eb5ad99340adff9d4145b284d6cc",
	"tailwindcss-linux-x64-musl":   "bb050edd13f15006d872a9bb1772b908618a8df6806d30bf095cba26a09e640b",
	"tailwindcss-macos-arm64":      "f3f4f5d1727e2b693b8f1c9a1492b5dd87008c86ea286bee1589cb458e6235fc",
	"tailwindcss-macos-x64":        "a63702686a3ed048b3135d84a73be49ea9d47f880c9b20e54b3ef60934ad8cdf",
	"tailwindcss-windows-x64.exe":  "2803583268c53f4713e89943e211081fddb186c0a4a7d07b5c342c6ae853ec95",
}

// daisyuiVersion is the pinned release of daisyUI.
const daisyuiVersion = "v5.8.3"

// daisyuiSums holds the SHA-256 of each daisyUI file. An empty sum refuses
// the download.
var daisyuiSums = map[string]string{
	"daisyui-theme.mjs": "e3dc6a029c5e98dadb1eb108aa7559dfc6dbe35b0334677093ce044f93e3197c",
	"daisyui.mjs":       "b1e758e7a719ca213ec51b2ebcc58678dd5b79a845b2853cb8a7426b53680762",
}
