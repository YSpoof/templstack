// Command pin rewrites internal/styles/pins.go with the checksums of a
// Tailwind CSS and a daisyUI release. It reads each release from the GitHub
// API, takes the SHA-256 GitHub publishes for each asset (its digest) and,
// unless -download=false, downloads every asset and compares. A maintainer
// reviews the diff and commits it; tests never run this.
//
//	go run ./internal/styles/pin -tailwind v4.3 -daisyui v5.8
//
// A version with two parts (v4.3) means the latest release of that minor
// version; three parts (v4.3.1) name the release.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"go/format"
	"io"
	"io/fs"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"
	"text/template"
)

// The assets pinned of each release.
var (
	tailwindAssets = []string{
		"tailwindcss-linux-arm64", "tailwindcss-linux-arm64-musl",
		"tailwindcss-linux-x64", "tailwindcss-linux-x64-musl",
		"tailwindcss-macos-arm64", "tailwindcss-macos-x64",
		"tailwindcss-windows-x64.exe",
	}
	daisyuiAssets = []string{"daisyui-theme.mjs", "daisyui.mjs"}
)

func main() {
	tailwind := flag.String("tailwind", "v4.3", "Tailwind CSS version: vX.Y for the latest patch, or vX.Y.Z")
	daisyui := flag.String("daisyui", "v5.8", "daisyUI version: vX.Y for the latest patch, or vX.Y.Z")
	download := flag.Bool("download", true, "download every asset and compare its SHA-256 with the published digest")
	out := flag.String("out", "internal/styles/pins.go", "file to rewrite")
	flag.Parse()
	if err := pin(context.Background(), *tailwind, *daisyui, *download, *out); err != nil {
		fmt.Fprintln(os.Stderr, "pin:", err)
		os.Exit(1)
	}
}

func pin(ctx context.Context, tailwind, daisyui string, download bool, out string) error {
	tw, err := resolve(ctx, "tailwindlabs/tailwindcss", tailwind, tailwindAssets, download)
	if err != nil {
		return err
	}
	du, err := resolve(ctx, "saadeghi/daisyui", daisyui, daisyuiAssets, download)
	if err != nil {
		return err
	}
	// A release does not change: the same version with other sums is
	// refused, not pinned quietly.
	if oldTw, oldDu, err := readPins(out); err == nil {
		if err := unchanged("tailwindcss", oldTw, tw); err != nil {
			return err
		}
		if err := unchanged("daisyUI", oldDu, du); err != nil {
			return err
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	src, err := render(tw, du)
	if err != nil {
		return err
	}
	if err := os.WriteFile(out, src, 0o666); err != nil {
		return err
	}
	fmt.Printf("pinned tailwindcss %s and daisyUI %s in %s\n", tw.Version, du.Version, out)
	return nil
}

// release is what the GitHub API returns of a release.
type release struct {
	Tag        string  `json:"tag_name"`
	Draft      bool    `json:"draft"`
	Prerelease bool    `json:"prerelease"`
	Published  string  `json:"published_at"`
	Assets     []asset `json:"assets"`
}

type asset struct {
	Name   string `json:"name"`
	URL    string `json:"browser_download_url"`
	Digest string `json:"digest"`
}

// pins are the version and asset sums of one release.
type pins struct {
	Version string
	Sums    map[string]string
}

// resolve finds the release of repo for version, reads the digest of each
// of names and, when download is set, checks it against the downloaded
// asset.
func resolve(ctx context.Context, repo, version string, names []string, download bool) (pins, error) {
	var list []release
	if strings.Count(version, ".") == 2 {
		var r release
		if err := getJSON(ctx, "https://api.github.com/repos/"+repo+"/releases/tags/"+version, &r); err != nil {
			return pins{}, err
		}
		list = append(list, r)
	} else if err := getJSON(ctx, "https://api.github.com/repos/"+repo+"/releases?per_page=100", &list); err != nil {
		return pins{}, err
	}
	r, err := pick(list, version)
	if err != nil {
		return pins{}, fmt.Errorf("%s: %w", repo, err)
	}
	fmt.Println(describe(repo, version, r))
	p, err := sumsOf(r, names)
	if err != nil {
		return pins{}, fmt.Errorf("%s %s: %w", repo, r.Tag, err)
	}
	if download {
		for _, a := range r.Assets {
			if want, ok := p.Sums[a.Name]; ok {
				if err := compare(ctx, a.URL, want); err != nil {
					return pins{}, fmt.Errorf("%s %s: %w", repo, r.Tag, err)
				}
			}
		}
	}
	return p, nil
}

// pick returns the release named version, or for vX.Y the newest release
// vX.Y.Z that is neither a draft nor a prerelease.
func pick(list []release, version string) (release, error) {
	var best release
	var bestPatch = -1
	for _, r := range list {
		if r.Tag == version {
			return r, nil
		}
		patch, ok := strings.CutPrefix(r.Tag, version+".")
		n, err := strconv.Atoi(patch)
		if !ok || err != nil || r.Draft || r.Prerelease || n <= bestPatch {
			continue
		}
		best, bestPatch = r, n
	}
	if bestPatch < 0 {
		return release{}, fmt.Errorf("no release %s", version)
	}
	return best, nil
}

// sumsOf returns the published SHA-256 of every asset of names.
func sumsOf(r release, names []string) (pins, error) {
	p := pins{Version: r.Tag, Sums: map[string]string{}}
	for _, name := range names {
		i := slices.IndexFunc(r.Assets, func(a asset) bool { return a.Name == name })
		if i < 0 {
			return pins{}, fmt.Errorf("no asset %s", name)
		}
		sum, ok := strings.CutPrefix(r.Assets[i].Digest, "sha256:")
		if _, err := hex.DecodeString(sum); !ok || err != nil || len(sum) != 64 {
			return pins{}, fmt.Errorf("asset %s: no sha256 digest published (%q)", name, r.Assets[i].Digest)
		}
		p.Sums[name] = strings.ToLower(sum)
	}
	return p, nil
}

// compare downloads url and fails unless its SHA-256 is want.
func compare(ctx context.Context, url, want string) error {
	body, err := get(ctx, url)
	if err != nil {
		return err
	}
	defer body.Close()
	h := sha256.New()
	if _, err := io.Copy(h, body); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		return fmt.Errorf("%s: sha256 %s, published digest %s", url, got, want)
	}
	return nil
}

func getJSON(ctx context.Context, url string, v any) error {
	body, err := get(ctx, url)
	if err != nil {
		return err
	}
	defer body.Close()
	data, err := io.ReadAll(io.LimitReader(body, 16<<20))
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}

func get(ctx context.Context, url string) (io.ReadCloser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "templstack-pin")
	if strings.HasPrefix(url, "https://api.github.com/") {
		req.Header.Set("Accept", "application/vnd.github+json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, errors.New("GET " + url + ": " + resp.Status)
	}
	return resp.Body, nil
}

var pinsTemplate = template.Must(template.New("pins").Parse(`// Written by ` + "`go run ./internal/styles/pin`" + `. Review the diff before committing.

package styles

// tailwindVersion is the pinned release of the standalone Tailwind CSS compiler.
const tailwindVersion = {{printf "%q" .Tailwind.Version}}

// tailwindSums holds the SHA-256 of each platform's compiler. An empty sum
// refuses the download.
var tailwindSums = map[string]string{
{{- range $name, $sum := .Tailwind.Sums}}
	{{printf "%q" $name}}: {{printf "%q" $sum}},
{{- end}}
}

// daisyuiVersion is the pinned release of daisyUI.
const daisyuiVersion = {{printf "%q" .Daisyui.Version}}

// daisyuiSums holds the SHA-256 of each daisyUI file. An empty sum refuses
// the download.
var daisyuiSums = map[string]string{
{{- range $name, $sum := .Daisyui.Sums}}
	{{printf "%q" $name}}: {{printf "%q" $sum}},
{{- end}}
}
`))

// render returns pins.go for the two releases, formatted.
func render(tailwind, daisyui pins) ([]byte, error) {
	var buf bytes.Buffer
	if err := pinsTemplate.Execute(&buf, struct{ Tailwind, Daisyui pins }{tailwind, daisyui}); err != nil {
		return nil, err
	}
	return format.Source(buf.Bytes())
}
