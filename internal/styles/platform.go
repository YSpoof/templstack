package styles

import (
	"fmt"
	"os"
	"runtime"
)

// platformAsset returns the name of the compiler's release asset for the
// running platform.
func platformAsset() (string, error) {
	return assetFor(runtime.GOOS, runtime.GOARCH, fileExists)
}

// assetFor returns the asset for goos and goarch. On Linux it is the musl
// build when the musl dynamic loader exists (exists reports that), since
// the glibc build does not start on Alpine or postmarketOS.
func assetFor(goos, goarch string, exists func(path string) bool) (string, error) {
	arch, loader := "", ""
	switch goarch {
	case "amd64":
		arch, loader = "x64", "/lib/ld-musl-x86_64.so.1"
	case "arm64":
		arch, loader = "arm64", "/lib/ld-musl-aarch64.so.1"
	}
	switch {
	case arch == "":
	case goos == "linux" && exists(loader):
		return "tailwindcss-linux-" + arch + "-musl", nil
	case goos == "linux":
		return "tailwindcss-linux-" + arch, nil
	case goos == "darwin":
		return "tailwindcss-macos-" + arch, nil
	case goos == "windows" && arch == "x64":
		return "tailwindcss-windows-x64.exe", nil
	}
	return "", fmt.Errorf("no pinned tailwindcss for %s/%s; set TEMPLSTACK_TAILWIND to an installed tailwindcss", goos, goarch)
}

// fileExists reports whether path names an existing file, following links.
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
