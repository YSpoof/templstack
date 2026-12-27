package render

import (
	"encoding/json/jsontext"
	"errors"
	"mime/multipart"
	"reflect"
	"strings"
	"testing"
)

// wayOut ends every error of text that is not valid UTF-8.
const wayOut = " holds text that is not valid UTF-8: the browser would read another text; pass it through ui.ValidText where it enters"

// wantTextError checks that err is the refusal want says, an ErrNotUTF8
// without a byte of the text or its replacement.
func wantTextError(t *testing.T, what string, err error, want string) {
	t.Helper()
	switch {
	case !errors.Is(err, ErrNotUTF8):
		t.Errorf("%s: error %v, want ErrNotUTF8", what, err)
	case err.Error() != want:
		t.Errorf("%s:\n got %q\nwant %q", what, err, want)
	case strings.ContainsAny(err.Error(), "\ufffd") || strings.Contains(err.Error(), "secret"):
		t.Errorf("%s: the error holds the text: %q", what, err)
	}
}

type (
	badLabel string
	badLeaf  struct {
		N    int
		Text string
		Note *string
	}
	badTree struct {
		Rows []badLeaf
		Name badLabel
		File *multipart.FileHeader
	}
)

const badBytes = "secret\xff"

// A string that is not valid UTF-8, anywhere in a value the vocabulary
// holds, is no value: every function that writes one refuses it and names
// its place, never the text.
func TestInvalidTextIsNoValue(t *testing.T) {
	bad := badBytes
	for _, c := range []struct {
		path  string
		value any
	}{
		{"value", badBytes},
		{"value", badLabel(badBytes)},
		{"value", &bad},
		{"value[1]", []string{"ok", badBytes}},
		{"value[0]", []*string{&bad}},
		{"value[1][0]", [][]string{{}, {badBytes}}},
		{"value.Name", badTree{Name: badBytes}},
		{"value.Rows[2].Text", badTree{Rows: []badLeaf{{}, {Text: "é"}, {Text: badBytes}}}},
		{"value[0].Rows[0].Note", []badTree{{Rows: []badLeaf{{Note: &bad}}}}},
	} {
		v, want := reflect.ValueOf(c.value), c.path+wayOut
		_, err := EncodeValue(v)
		wantTextError(t, "EncodeValue "+c.path, err, want)
		_, err = TypedValue(v)
		wantTextError(t, "TypedValue "+c.path, err, want)
		_, err = TypedResult(v)
		wantTextError(t, "TypedResult "+c.path, err, want)
		_, err = StorageSignature(v)
		wantTextError(t, "StorageSignature "+c.path, err, want)
		_, err = EncodeArgs([]any{1, c.value})
		wantTextError(t, "EncodeArgs "+c.path, err, "argument 2: "+want)
		_, err = Payload([]any{1, c.value})
		wantTextError(t, "Payload "+c.path, err, "capture 1: "+want)
	}
	// A file's name never travels, and U+FFFD itself is text.
	got, err := EncodeValue(reflect.ValueOf(badTree{Name: "\ufffd", File: &multipart.FileHeader{Filename: badBytes}}))
	if err != nil || string(got) != "{\"Rows\":[],\"Name\":\"\ufffd\"}" {
		t.Errorf("valid text: %s %v", got, err)
	}
}

// A signal, a derived value the generator did not rewrite, and the initial
// value of URL state are refused by identity, inline and in a render that
// keeps a table, which records nothing of them.
func TestInvalidTextOfASignal(t *testing.T) {
	withFakes(t, map[int]any{0: []string{badBytes}, 1: badBytes, 2: "ok"})
	signal := &fakeSignal{id: ID{Key: 0, N: 0}}
	plain := &fakeDerived{id: ID{Key: 1, N: 1}}
	for _, c := range []struct {
		what    string
		capture any
		want    string
	}{
		{"a signal", signal, "capture 0: signal 0: value[0]" + wayOut},
		{"a derived value", plain, "capture 0: derived value 1: value" + wayOut},
		{"a capture of a derived value", &fakeDerived{id: ID{Key: 2, N: 2}, ref: "ab.1", captures: []any{signal}},
			"capture 0: derived value 2, capture 0: signal 0: value[0]" + wayOut},
		{"an initial value", &fakeSignal{id: ID{Key: 2, N: 2}, binding: []any{"q", "k", badBytes}},
			"capture 0: signal 2: its initial value" + wayOut},
	} {
		_, err := Payload([]any{c.capture})
		wantTextError(t, c.what, err, c.want)
		rc := tableRender(t)
		_, err = rc.Payload([]any{c.capture})
		wantTextError(t, c.what+", in a table", err, c.want)
		if table := rc.SignalTable(); table != "" || rc.TableError() != nil {
			t.Errorf("%s: table %q, error %v", c.what, table, rc.TableError())
		}
	}
}

// A signal of a shard no marker captured is written at the table's end: a
// value it cannot write is the table's error, not left out in silence.
func TestTableErrorOfHeldState(t *testing.T) {
	values := map[int]any{0: badBytes, 1: "ok", 2: map[string]int{}}
	withFakes(t, values)
	rc := tableRender(t)
	held := ID{Key: 0, Instance: "1", N: 0}
	rc.HoldState(held, &fakeSignal{id: held}, reflect.TypeFor[string]())
	_ = rc.SignalTable()
	wantTextError(t, "held state", rc.TableError(), "signal 1:0: value"+wayOut)

	rc = tableRender(t)
	rc.Hold(&fakeSignal{id: ID{Key: 2, N: 2}})
	_ = rc.SignalTable()
	if err := rc.TableError(); err == nil || !strings.Contains(err.Error(), "signal 2: type map[string]int is not a value") {
		t.Errorf("a type outside the vocabulary: %v", err)
	}

	rc = tableRender(t)
	rc.Hold(&fakeSignal{id: ID{Key: 1, N: 1}})
	if table := rc.SignalTable(); rc.TableError() != nil || table != `<!--ts= {"s":[[1,"t","ok"]]}-->` {
		t.Errorf("valid text: %s %v", table, rc.TableError())
	}
	if (&Context{}).TableError() != nil {
		t.Error("a render without a table has an error")
	}
}

// A consumer read of a result with such text is refused when it is made; a
// read that embeds nothing is not: a development render's table leaves out
// its view, which would carry it.
func TestInvalidTextOfAResource(t *testing.T) {
	withFakeResources(t)
	withViewFile(t)
	args := jsontext.Value(`[]`)
	bad := ResourceRead{Name: "logs", Args: args, Value: []resourcePoint{{1, badBytes}}}
	want := "value[0].Y" + wayOut

	rc := tableRender(t)
	rc.KeepResource(bad)
	if table := rc.SignalTable(); table != "" || rc.TableError() != nil {
		t.Errorf("a read no consumer made: %q %v", table, rc.TableError())
	}
	wantTextError(t, "a consumer read", rc.ConsumeResource("logs", args), want)
	if table := rc.SignalTable(); table != "" {
		t.Errorf("the refused read is carried: %s", table)
	}

	t.Cleanup(SwitchDev(true))
	rc, _, region := viewRender(t)
	if err := InRegion(region, func() error {
		rc.KeepResource(bad)
		return RecordView(region, "x.Index", nil)
	}); err != nil {
		t.Fatal(err)
	}
	if table := rc.SignalTable(); table != "" || rc.TableError() != nil {
		t.Errorf("a view's read: table %q, error %v", table, rc.TableError())
	}
}

// What a failed submission gives back: the field errors by field and the
// input of ui.Again by its place. An input that does not travel for its
// type, and one the page does not give back, are no error.
func TestInvalidTextOfAFormOutcome(t *testing.T) {
	type input struct {
		Title  string
		Tags   []string
		Secret string
	}
	withOutcomeSpec[input](t, "Secret")
	outcome := func(in input, errs map[string]string) *FormOutcome {
		return &FormOutcome{Name: "f", Input: reflect.ValueOf(in), Errors: errs}
	}
	wantTextError(t, "an error", outcome(input{}, map[string]string{"Tags": badBytes, "Title": "ok"}).CheckText(), `the error of field "Tags"`+wayOut)
	wantTextError(t, "the form's error", outcome(input{}, map[string]string{"": badBytes}).CheckText(), `the error of field ""`+wayOut)
	wantTextError(t, "the input", outcome(input{Tags: []string{"a", badBytes}}, nil).CheckText(), "the input shown again: value.Tags[1]"+wayOut)
	if err := outcome(input{Title: "é", Secret: badBytes}, map[string]string{"Title": "é"}).CheckText(); err != nil {
		t.Errorf("a secret, which the page does not give back: %v", err)
	}
	if err := (&FormOutcome{Name: "f"}).CheckText(); err != nil {
		t.Errorf("no input: %v", err)
	}
}
