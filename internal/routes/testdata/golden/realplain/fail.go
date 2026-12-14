package realplain

import (
	"context"
	"errors"
	"io"

	"github.com/a-h/templ"
)

//templstack:page
func Fail() templ.Component {
	return templ.ComponentFunc(func(context.Context, io.Writer) error { return errors.New("fail") })
}
