package ref_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// A block that renders components of another package checks, where it
// opens, that the request may load each of that package's tables it uses,
// as a marker of that table would: a table behind middleware the request
// did not pass fails the block, wherever its branches stand.
func TestBlockChecksTheTablesItUses(t *testing.T) {
	const kit = `[[() => "kit", []]]`
	sum := sha256.Sum256([]byte(kit))
	gen.RegisterScript("05e5000a", kit)
	gen.RegisterUses("05e5000b", map[int][]string{1: {"05e5000a"}}, map[string]string{"05e5000a": hex.EncodeToString(sum[:4])})
	served := render.ScriptServed
	defer func() { render.ScriptServed = served }()
	var asked []string
	render.ScriptServed = func(ctx context.Context, key string) error {
		asked = append(asked, key)
		if key == "05e5000a" {
			return errors.New("behind the middleware of kit")
		}
		return nil
	}
	ctx := ui.NewContext(context.Background())
	var b strings.Builder
	err := ref.BlockOpen(ctx, &b, "05e5000b.1")
	if err == nil || !strings.Contains(err.Error(), "rx: block 05e5000b.1 renders components of another package: behind the middleware of kit") ||
		!slices.Equal(asked, []string{"05e5000b", "05e5000a"}) {
		t.Errorf("block 05e5000b.1: %v, checked %v", err, asked)
	}
	asked = nil
	if err := ref.BlockOpen(ctx, &b, "05e5000b.0"); err != nil || !slices.Equal(asked, []string{"05e5000b"}) {
		t.Errorf("block 05e5000b.0, which uses no table of kit: %v, checked %v", err, asked)
	}
}
