// Package nodetest runs the drivers of the coherence suites of blocks and
// pages in Node, with the browser's modules.
package nodetest

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"net/url"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
)

// modules are the browser's modules a driver imports, by the name it has in
// the driver's urls.
var modules = map[string]string{
	"expr": "expr.js", "render": "blockRender.js", "island": "blockIsland.js", "wire": "wire.js", "wireValues": "wireValues.js",
	"reactive": "reactive.js", "resource": "resource.js", "head": "viewHead.js", "form": "form.js", "forms": "formRender.js",
	"table": "signalTable.js", "dom": "test/fakeDom.mjs",
}

// Run runs source, an ES module, in Node, after the two lines every driver
// starts from: urls, the addresses of the browser's modules by name, and
// $, expr.js. It returns the lines the module wrote, and what it wrote to
// stderr. The test's directory is three levels below the repository.
func Run(t testing.TB, source string) (lines []string, stderr string) {
	t.Helper()
	urls := map[string]string{}
	for name, file := range modules {
		abs, _ := filepath.Abs(filepath.Join("../../../browser", file))
		urls[name] = (&url.URL{Scheme: "file", Path: abs}).String()
	}
	urlsJSON, _ := json.Marshal(urls)
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatalf("node is not installed; the coherence suite needs it and never skips: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), testscale.Limit(120*time.Second))
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "--input-type=module", "-")
	cmd.Stdin = strings.NewReader("const urls = " + string(urlsJSON) + ";\nconst $ = await import(urls.expr);\n" + source)
	var out, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errs
	if err := cmd.Run(); err != nil {
		t.Fatalf("node failed: %v\n%s", err, errs.String())
	}
	return slices.Collect(strings.Lines(out.String())), errs.String()
}
