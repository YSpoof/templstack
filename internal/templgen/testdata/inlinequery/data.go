package inlinequery

import (
	"context"

	. "github.com/yspoof/templstack/rx"
)

// options carries a step.
type options struct {
	Step Signal[int]
}

// offset reads a page's signal in a helper.
func offset(p Signal[int]) int { return p.Get() * 10 }

// depth reads the request.
func depth(ctx context.Context) int { return 1 }
