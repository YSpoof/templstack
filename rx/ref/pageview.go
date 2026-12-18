package ref

import (
	"context"

	"github.com/yspoof/templstack/internal/render"
)

// Dev reports whether the program runs in development mode
// (TEMPLSTACK_DEV=1). The generated code of a page with a view calls it
// before PageView, so outside development the page pays one call.
func Dev() bool { return render.Dev }

// PageView records, in development mode, that the page rendering in ctx is
// the page view key with captures, its parameters then the resources,
// procedures and forms it reads, for the browser's development check: the
// page's
// signal table then carries the view's module, the captures and every
// resource read of the page region (member v). Only the first call in the
// page region's own scope counts; anywhere else, and outside development,
// it does nothing. Generated code calls it at the start of the page's
// function; it fails only for a capture the wire format cannot write.
func PageView(ctx context.Context, key string, captures ...any) error {
	if !render.Dev {
		return nil
	}
	return render.RecordView(ctx, key, formCaptures(ctx, captures))
}
