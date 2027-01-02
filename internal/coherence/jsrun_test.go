package coherence

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/yspoof/templstack/internal/testscale"
)

//go:embed driver.js
var driver string

const outputLimit = 64 << 20

// nodeTimeout bounds one run of node; testscale lengthens it.
var nodeTimeout = testscale.Limit(90 * time.Second)

// planCase is one case as the JavaScript driver sees it.
type planCase struct {
	Key     string     `json:"key"`
	Signals []bool     `json:"signals"` // which parameters are signals
	Derived []bool     `json:"derived"` // which parameters are derived values
	Result  string     `json:"result"`  // as in shape.Result
	Outer   int        `json:"outer"`   // as in shape.Outer: form S passes the handler the inputs after these
	Inputs  [][]value  `json:"inputs"`
	Forms   []planForm `json:"forms"`
}

type planForm struct {
	Name     string `json:"name"`
	Source   string `json:"source"`
	Captures []int  `json:"captures"` // parameter index of each capture
	// Fields is parallel to Captures: the fields a field path capture
	// selects from its parameter, none for the parameter itself.
	Fields [][]string `json:"fields,omitempty"`
	Async  bool       `json:"async"` // the source returns a promise to await
}

// jsLine is the driver's output for one case and form. Error is set when the
// translation could not be loaded at all.
type jsLine struct {
	Key      string    `json:"key"`
	Form     string    `json:"form"`
	Error    string    `json:"error,omitzero"`
	Outcomes []outcome `json:"outcomes"`
}

// module is the whole program for node: the helper URL and the plan as
// constants, then the driver.
func module(plan []planCase) (string, error) {
	helper, err := filepath.Abs("../../browser/expr.js")
	if err != nil {
		return "", err
	}
	helperURL, err := json.Marshal((&url.URL{Scheme: "file", Path: helper}).String())
	if err != nil {
		return "", err
	}
	planJSON, err := json.Marshal(plan)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("const helperURL = %s;\nconst plan = %s;\n%s", helperURL, planJSON, driver), nil
}

// runNode sends the module to node on standard input, so no file is written,
// and decodes one jsLine per output line.
func runNode(ctx context.Context, plan []planCase) ([]jsLine, error) {
	program, err := module(plan)
	if err != nil {
		return nil, err
	}
	node, err := exec.LookPath("node")
	if err != nil {
		return nil, fmt.Errorf("node is not installed or not on PATH; the coherence test needs it and never skips: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, nodeTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "--input-type=module", "-")
	cmd.Stdin = strings.NewReader(program)
	stdout := &cappedBuffer{limit: outputLimit}
	stderr := &cappedBuffer{limit: 64 << 10}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	cmd.WaitDelay = 5 * time.Second
	err = cmd.Run()
	switch {
	case ctx.Err() != nil:
		return nil, fmt.Errorf("node did not finish within %s", nodeTimeout)
	case stdout.over:
		return nil, fmt.Errorf("node wrote more than %d bytes", outputLimit)
	case err != nil:
		return nil, fmt.Errorf("node failed: %w\n%s", err, stderr.String())
	}

	var lines []jsLine
	for text := range strings.Lines(stdout.String()) {
		var line jsLine
		// A JavaScript string may hold a lone surrogate. Decoding it as U+FFFD
		// turns it into an ordinary mismatch instead of a harness failure.
		if err := json.Unmarshal([]byte(text), &line, jsontext.AllowInvalidUTF8(true)); err != nil {
			return nil, fmt.Errorf("decoding node output line %.200q: %w", text, err)
		}
		lines = append(lines, line)
	}
	return lines, nil
}

// cappedBuffer stops accepting output at its limit, which also makes node's
// next write fail, so a runaway driver cannot fill the memory.
type cappedBuffer struct {
	bytes.Buffer
	limit int
	over  bool
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	if b.Len()+len(p) > b.limit {
		b.over = true
		return 0, errors.New("output limit reached")
	}
	return b.Buffer.Write(p)
}
