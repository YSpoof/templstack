package ref

import (
	"context"
	"fmt"
	"io"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// EffectRef is the generated form of Effect: the comment
// <!--ts! COMPUTE APPLY [COMPUTE_PAYLOAD,APPLY_PAYLOAD]-->, with the render's
// token first when render.MarkerTokens is on, where computeRef
// names the translated value expression and applyRef the translated
// function. The server evaluates value once and discards the result, so an
// expression that panics fails the render, as it does in a reactive text;
// it never runs apply, which is passed so that it stays compiled. value is
// the expression wrapped in a function literal, so that it is not evaluated
// before the render. Inside PlainChildren it writes nothing.
func EffectRef(computeRef, applyRef string, value func() any, apply any, computeCaptures, applyCaptures []any) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if err := evaluate(computeRef, value); err != nil {
			return err
		}
		if render.PlainText(ctx) {
			// The comment would show as text, and be submitted with a form.
			suppressed(ctx, "effect left out", computeRef)
			return nil
		}
		compute, err := bindingPayload(ctx, computeRef, computeCaptures)
		if err != nil {
			return err
		}
		applied, err := bindingPayload(ctx, applyRef, applyCaptures)
		if err != nil {
			return err
		}
		payload := render.CommentEscaper.Replace("[" + compute + "," + applied + "]")
		_, err = io.WriteString(w, render.CommentStart(ctx, "ts!", computeRef+" "+applyRef+" "+payload))
		return err
	})
}

// evaluate calls value once and turns a panic into the render's error,
// with the reference of the expression, in the form of a binding's errors.
func evaluate(ref string, value func() any) (err error) {
	if value == nil {
		return nil
	}
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("rx: binding %s: the value panicked: %v", ref, p)
		}
	}()
	value()
	return nil
}
