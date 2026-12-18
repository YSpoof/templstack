package render

import (
	"context"
	"strings"
	"testing"
)

// shardTable is browser/testdata/shards.json, the forms of a shard's
// comments that the server writes and the runtime reads.
type shardTable struct {
	Starts []struct {
		Name     string   `json:"name"`
		Instance string   `json:"instance"`
		Words    []string `json:"words"`
		Payload  string   `json:"payload"`
		Comment  string   `json:"comment"`
	} `json:"starts"`
	End string `json:"end"`
	// Start comments whose arguments refer to a signal table, and what
	// each resolves to (add-signal-table).
	Resolved []struct {
		Name     string `json:"name"`
		Table    string `json:"table"`
		Payload  string `json:"payload"`
		Resolves string `json:"resolves"`
	} `json:"resolved"`
	// The limits of the option words, read by ui's tests and the runtime.
	Limits map[string]int64 `json:"limits"`
	// Read by the runtime's test only: the server never writes them.
	Malformed []string `json:"malformed"`
	// The frames of a live connection, checked by ui's TestLiveFrames and
	// the runtime's test.
	LiveFrames []string `json:"liveFrames"`
	// An update of a live connection's names and its frame, without and
	// with live resources, checked by ui's TestLiveNamesToken and the
	// runtime's test.
	LiveUpdate struct {
		Conn           string `json:"conn"`
		Token          string `json:"token"`
		Frame          string `json:"frame"`
		ResourcesFrame string `json:"resourcesFrame"`
	} `json:"liveUpdate"`
	// The digests of shard answers, checked by ui's TestDigestSharedTable.
	Digests []struct {
		HTML   string `json:"html"`
		Token  string `json:"token"`
		Nonce  string `json:"nonce"`
		Digest string `json:"digest"`
	} `json:"digests"`
}

func TestShardCommentsSharedTable(t *testing.T) {
	var table shardTable
	readShared(t, "shards.json", &table)
	rc := &Context{}
	ctx := With(context.Background(), rc)
	token := rc.Token()
	if len(table.Starts) < 2 {
		t.Fatalf("%d start forms", len(table.Starts))
	}
	for _, row := range table.Starts {
		start, end := ShardComments(ctx, row.Name, row.Instance, row.Words, row.Payload)
		if want := "<!--" + strings.ReplaceAll(row.Comment, "TOKEN", token) + "-->"; start != want {
			t.Errorf("%s: wrote %s, want %s", row.Name, start, want)
		}
		if want := "<!--" + strings.ReplaceAll(table.End, "TOKEN", token) + "-->"; end != want {
			t.Errorf("%s: end %s, want %s", row.Name, end, want)
		}
	}
}
