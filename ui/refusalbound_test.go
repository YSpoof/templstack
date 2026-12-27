package ui

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

// docs/security.md: a 400 says what did not decode, quoting at most 40
// characters of what the client sent. A signal identity that is no exact
// number, and what the JSON decoder itself says of a body (a member given
// twice, whose name it quotes whole, and the path to a syntax error, up to
// 100 bytes of member names), are bounded as every other refusal is.
func TestRefusalQuotesAtMostFortyCharacters(t *testing.T) {
	name, digits := strings.Repeat("A", 5000), strings.Repeat("7", 5000)
	shard := func(shard, args string) func() (int, string) {
		return func() (int, string) {
			rw := postShard(shard, `{"instance":"1","args":[`+args+`],"signals":{}}`, nil)
			return rw.Code, rw.Body.String()
		}
	}
	assets := func(path, body string) func() (int, string) {
		return func() (int, string) {
			rw := postRuntime(Assets(), path, body, nil)
			return rw.Code, rw.Body.String()
		}
	}
	for what, post := range map[string]func() (int, string){
		"a signal identity":                  shard("uiShardTest.nested", `[`+digits+`,"t","x"]`),
		"a member twice in a shard argument": shard("uiShardTest.leaf", `{"`+name+`":1,"`+name+`":2}`),
		"the path to a syntax error":         shard("uiShardTest.leaf", `{"`+name+`":tru}`),
		"a name twice in a live body":        assets(livePath, `{"shards":{"`+name+`":1,"`+name+`":2}}`),
		"a member of a detach":               assets(detachPath, `{"conn":"x","`+name[:500]+`":1}`),
	} {
		status, text := post()
		if status != http.StatusBadRequest || !strings.HasPrefix(text, "400 bad request: ") {
			t.Errorf("%s: %d %.200q, want a 400 that says why", what, status, text)
		}
		if strings.Contains(text, name[:41]) || strings.Contains(text, digits[:41]) {
			t.Errorf("%s: the answer quotes more than 40 characters of the body: %d bytes, %.120q", what, len(text), text)
		}
	}
}

// A body that could not be read is no text of the client's: its 400 says
// so in fixed words, never the reader's own, which name the server's
// address and the peer's ("read tcp 10.0.0.5:8080->10.0.0.9:51234: i/o
// timeout").
func TestRefusalOfUnreadBodyHoldsNoAddress(t *testing.T) {
	withLiveBodyTimeout(t, 300*time.Millisecond)
	server := deadlineServer(t, false, 0)
	for path, body := range map[string]string{
		livePath:   liveBody("uiLiveTest.public"),
		detachPath: `{"conn":"AAAAAAAAAAAAAAAAAAAAAA","streams":[1]}`,
	} {
		conn, err := net.Dial("tcp", server.Listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		// The headers and half the body, then nothing: the connection's
		// body is late (liveBodyTimeout), the detach's ends early.
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		fmt.Fprintf(conn, "POST %s HTTP/1.1\r\nHost: %s\r\nContent-Type: application/json\r\nX-Templstack-Request: 1\r\nSec-Fetch-Site: same-origin\r\nContent-Length: %d\r\n\r\n%s",
			path, server.Listener.Addr(), len(body), body[:len(body)/2])
		if path == detachPath {
			_ = conn.(*net.TCPConn).CloseWrite() // its body ends early: unexpected EOF
		}
		res, err := http.ReadResponse(bufio.NewReader(conn), nil)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		text, _ := io.ReadAll(res.Body)
		conn.Close()
		if res.StatusCode != http.StatusBadRequest || string(text) != "400 bad request: the body could not be read\n" {
			t.Errorf("%s: %d %q, want the 400 of a body that could not be read", path, res.StatusCode, text)
		}
		if host, _, _ := net.SplitHostPort(server.Listener.Addr().String()); strings.Contains(string(text), host) {
			t.Errorf("%s: the answer names the server's address: %q", path, text)
		}
	}
}
