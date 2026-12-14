package ref

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"strings"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// ConfirmLeaveRef is the generated form of rx.ConfirmLeave: the marker
// data-ts-REF="g leave PAYLOAD", whose payload holds the condition's
// captures and, as its last entry, message as a JSON string. The condition's
// current value is not written: the browser reads it when a navigation
// starts. ctx is the template's, for the render's signals and token.
func ConfirmLeaveRef(ctx context.Context, ref string, condition bool, message string, captures ...any) templ.Attributer {
	payload := mustPayload(ctx, ref, captures)
	// A message built from stored data may hold invalid UTF-8, which JSON
	// refuses: it is written with the replacement character instead.
	text, err := json.Marshal(strings.ToValidUTF8(message, "\uFFFD"))
	if err != nil {
		panic(fmt.Sprintf("rx.ConfirmLeave: the message cannot be written: %v", err))
	}
	if payload == "[]" {
		payload = "[" + string(text) + "]"
	} else {
		payload = payload[:len(payload)-1] + "," + string(text) + "]"
	}
	return templ.OrderedAttributes{{Key: "data-ts-" + ref, Value: render.Marker(ctx, "g leave "+payload)}}
}
