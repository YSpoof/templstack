package styles

import (
	"strings"
	"testing"
)

func TestPlatformAsset(t *testing.T) {
	for _, c := range []struct {
		goos, goarch, musl, want string
	}{
		{"linux", "amd64", "", "tailwindcss-linux-x64"},
		{"linux", "arm64", "", "tailwindcss-linux-arm64"},
		{"linux", "amd64", "/lib/ld-musl-x86_64.so.1", "tailwindcss-linux-x64-musl"},
		{"linux", "arm64", "/lib/ld-musl-aarch64.so.1", "tailwindcss-linux-arm64-musl"},
		// The loader of the other architecture does not count.
		{"linux", "amd64", "/lib/ld-musl-aarch64.so.1", "tailwindcss-linux-x64"},
		{"darwin", "amd64", "", "tailwindcss-macos-x64"},
		{"darwin", "arm64", "", "tailwindcss-macos-arm64"},
		{"windows", "amd64", "", "tailwindcss-windows-x64.exe"},
	} {
		got, err := assetFor(c.goos, c.goarch, func(path string) bool { return path == c.musl })
		if err != nil || got != c.want {
			t.Errorf("%s/%s musl %q: %q, %v; want %q", c.goos, c.goarch, c.musl, got, err, c.want)
		}
		if _, ok := tailwindSums[got]; !ok {
			t.Errorf("%s is not pinned", got)
		}
	}
	if len(tailwindSums) != 7 {
		t.Errorf("%d pinned assets, want 7", len(tailwindSums))
	}
	for _, c := range [][2]string{{"freebsd", "amd64"}, {"linux", "386"}, {"windows", "arm64"}, {"linux", "riscv64"}} {
		_, err := assetFor(c[0], c[1], func(string) bool { return true })
		if err == nil || !strings.Contains(err.Error(), "TEMPLSTACK_TAILWIND") {
			t.Errorf("%s/%s: %v, want an error naming TEMPLSTACK_TAILWIND", c[0], c[1], err)
		}
	}
}
