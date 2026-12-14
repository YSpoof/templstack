package ui

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/yspoof/templstack/internal/render"
)

// Streams that stay open (add-lasting-streams): no limit, pings, shutdown,
// restart in the payload.
var (
	// lastingOpen is told when the open stream sent its first value;
	// lastingSendErr gets what send gave once its context ended.
	lastingOpen    = make(chan struct{}, 1)
	lastingSendErr = make(chan error, 1)
)

var (
	_ = NewStream0("uiStreamLasting.minutes", func(cx *Cx, send func(int) error) error {
		for i := range 10 {
			time.Sleep(50 * time.Second)
			if err := send(i); err != nil {
				return err
			}
		}
		return nil
	}, StreamLimits{Duration: NoLimit})
	_ = NewStream0("uiStreamLasting.many", func(cx *Cx, send func(int) error) error {
		for i := range defaultStreamValues + 1 {
			if err := send(i); err != nil {
				return err
			}
		}
		return nil
	}, StreamLimits{Values: NoLimit})
	_ = NewStream0("uiStreamLasting.idle", func(cx *Cx, send func(int) error) error {
		_ = send(1)
		time.Sleep(40 * time.Second)
		return nil
	})
	_ = NewStream0("uiStreamLasting.idleThenRedirect", func(cx *Cx, send func(int) error) error {
		time.Sleep(20 * time.Second)
		cx.Redirect("/login")
		return nil
	})
	_ = NewStream0("uiStreamLasting.open", func(cx *Cx, send func(int) error) error {
		if err := send(1); err != nil {
			return err
		}
		lastingOpen <- struct{}{}
		<-cx.Done()
		lastingSendErr <- send(2)
		return nil
	}, StreamLimits{Duration: NoLimit}, Restart)
	_ = NewStream0("uiStreamLasting.overlap", func(cx *Cx, send func(int) error) error { return nil }, Overlap, Restart)
	_ = NewStream0("uiStreamLasting.drop", func(cx *Cx, send func(int) error) error { return nil }, Drop, Restart)
)

// valuesOf reads the int values of a stream's answer as uitest.Frames does,
// pings skipped.
func valuesOf(t *testing.T, rw *httptest.ResponseRecorder) ([]reflect.Value, bool) {
	t.Helper()
	values, failed, err := readFrames(rw.Code, rw.Header(), rw.Body.Bytes(), reflect.TypeFor[int](), false)
	if err != nil {
		t.Fatalf("%v: %q", err, rw.Body)
	}
	return values, failed
}

// Scenario "No time limit": over eight minutes, a value every 50 seconds,
// three pings before each; and more values than the default limit.
func TestStreamNoLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		captureCallLog(t)
		rw := postStream("uiStreamLasting.minutes", `[]`, nil)
		values, failed := valuesOf(t, rw)
		if len(values) != 10 || failed || strings.Count(rw.Body.String(), `["ping"]`) != 30 {
			t.Errorf("%d values, failed %v: %q", len(values), failed, rw.Body)
		}
	})
	rw := postStream("uiStreamLasting.many", `[]`, nil)
	if values, failed := valuesOf(t, rw); len(values) != defaultStreamValues+1 || failed {
		t.Errorf("%d values, failed %v", len(values), failed)
	}
}

// Scenario "Idle stream": a ping every 15 seconds without a frame; one
// before the first value starts the answer, so a later redirect is
// refused.
func TestStreamPing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log := captureCallLog(t)
		rw := postStream("uiStreamLasting.idle", `[]`, nil)
		if got := rw.Body.String(); got != "[\"value\",\"i\",\"1\"]\n[\"ping\"]\n[\"ping\"]\n[\"end\"]\n" {
			t.Errorf("idle: %q", got)
		}
		rw = postStream("uiStreamLasting.idleThenRedirect", `[]`, nil)
		if got := rw.Body.String(); rw.Code != http.StatusOK || got != "[\"ping\"]\n[\"fail\"]\n" || !strings.Contains(log.String(), "redirect refused") {
			t.Errorf("redirect: %d %q, log %s", rw.Code, got, log)
		}
	})
}

// Scenario "Shutdown with an open stream": Shutdown is not held by a
// stream without a time limit; the stream ends with ["shutdown"], send fails
// with the shutdown's error, and nothing is told to the error hook.
func TestStreamEndsAtShutdown(t *testing.T) {
	got := recordFailures(t)
	server := httptest.NewServer(newStreamHandler())
	defer server.Close()
	bodies := make(chan string, 1)
	go func() {
		r, _ := http.NewRequest(http.MethodPost, server.URL+streamPath+"uiStreamLasting.open", strings.NewReader("[]"))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Templstack-Request", "1")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		answer, err := server.Client().Do(r)
		if err != nil {
			bodies <- err.Error()
			return
		}
		defer answer.Body.Close()
		body, _ := io.ReadAll(answer.Body)
		bodies <- string(body)
	}()
	select {
	case <-lastingOpen:
	case <-time.After(10 * time.Second):
		t.Fatal("the stream did not start")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	start := time.Now()
	if err := server.Config.Shutdown(ctx); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("shutdown took %s", elapsed)
	}
	if body := <-bodies; body != "[\"value\",\"i\",\"1\"]\n[\"shutdown\"]\n" {
		t.Errorf("body %q", body)
	}
	if err := <-lastingSendErr; !errors.Is(err, errStreamShutdown) {
		t.Errorf("send after shutdown: %v", err)
	}
	wantFailures(t, "shutdown", got())
}

// Requirement "Restart reaches the browser in the payload": the entry of a
// restarting stream for each policy is the shared table's valid one, the
// name aside; a stream without Restart keeps its entry. The frames are the
// table's too.
func TestStreamRestartInPayload(t *testing.T) {
	table := readProcedures(t)
	byPolicy := map[string]string{"latest": "uiStreamLasting.open", "overlap": "uiStreamLasting.overlap", "drop": "uiStreamLasting.drop"}
	for _, c := range table.RestartEntries {
		if !c.Valid {
			continue
		}
		policy, _ := c.Value[1].(string)
		name := byPolicy[policy]
		want := `[["` + name + `","` + policy + `","restart"]]`
		if got, err := render.Payload([]any{Stream0[int]{name: name}}); err != nil || got != want || len(c.Value) != 3 || c.Value[2] != "restart" {
			t.Errorf("%v: %s %v, want %s", c.Value, got, err, want)
		}
		delete(byPolicy, policy)
	}
	if len(byPolicy) != 0 {
		t.Errorf("policies without a valid entry in the table: %v", byPolicy)
	}
	if got, err := render.Payload([]any{Stream0[int]{name: "uiStreamLasting.idle"}}); err != nil || got != `[["uiStreamLasting.idle","latest"]]` {
		t.Errorf("without Restart: %s %v", got, err)
	}
	if frames := []string{frameValue, framePing, frameEnd, frameFail, frameShutdown}; !slices.Equal(table.StreamFrames, frames) {
		t.Errorf("frames: the table %v, the server %v", table.StreamFrames, frames)
	}
}

// Scenarios "No limit on the frame size" and "Restart with a queue", and
// Restart given twice.
func TestStreamLastingDeclarationRefused(t *testing.T) {
	fn := func(cx *Cx, send func(int) error) error { return nil }
	for _, c := range []struct {
		name string
		opts []StreamOption
		want string
	}{
		{"uiStreamLasting.noLimitBytes", []StreamOption{StreamLimits{ValueBytes: NoLimit}}, "out of range"},
		{"uiStreamLasting.queue", []StreamOption{Queue, Restart}, "Restart and Queue"},
		{"uiStreamLasting.twice", []StreamOption{Restart, Restart}, "2 Restart"},
	} {
		message := func() (message string) {
			defer func() { message, _ = recover().(string) }()
			NewStream0(c.name, fn, c.opts...)
			return ""
		}()
		if !strings.Contains(message, c.name) || !strings.Contains(message, c.want) {
			t.Errorf("%s: panic %q", c.name, message)
		}
	}
}
