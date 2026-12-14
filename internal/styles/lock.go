package styles

import (
	"context"
	"crypto/rand"
	"errors"
	"io/fs"
	"os"
	"time"
)

// The lock that lets parallel runs download the compiler once. It is a file
// created with O_CREATE|O_EXCL, which works the same on every system and
// needs no system calls beyond the standard library. Its holder touches it
// while it works; a lock not touched for lockStale is taken for abandoned
// (its holder was killed) and removed. A waiter gives up after lockWait and
// goes on without the lock. Correctness never rests on the lock: every
// download goes to a temporary file of its own, is verified, and is renamed
// into place; the lock only saves bandwidth.
var (
	lockStale   = 30 * time.Second
	lockRefresh = 5 * time.Second
	lockWait    = 10 * time.Minute
	lockPoll    = 100 * time.Millisecond
)

// acquireLock takes the lock file at path and reports held. It returns
// early, without the lock, when ready reports true while it waits, or when
// it waited lockWait; release is then a no-op and held false. It fails
// only when ctx ends or the lock cannot be created for another reason than
// its existence.
func acquireLock(ctx context.Context, path string, ready func() bool) (release func(), held bool, err error) {
	token := []byte(rand.Text())
	deadline := time.Now().Add(lockWait)
	for {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
		if err == nil {
			_, err = f.Write(token)
			if closeErr := f.Close(); err == nil {
				err = closeErr
			}
			if err != nil {
				os.Remove(path)
				return nil, false, err
			}
			return holdLock(path, token), true, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, false, err
		}
		if info, err := os.Stat(path); err == nil && time.Since(info.ModTime()) > lockStale {
			os.Remove(path) // abandoned; whoever removes it first takes it next
			continue
		}
		if ready() || time.Now().After(deadline) {
			return func() {}, false, nil
		}
		select {
		case <-ctx.Done():
			return nil, false, ctx.Err()
		case <-time.After(lockPoll):
		}
	}
}

// holdLock touches the lock at path every lockRefresh until release, which
// removes it when it still holds token: a lock another process took over
// after taking ours for abandoned stays.
func holdLock(path string, token []byte) (release func()) {
	stop, done := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(lockRefresh)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case now := <-ticker.C:
				_ = os.Chtimes(path, now, now)
			}
		}
	}()
	return func() {
		close(stop)
		<-done
		if content, err := os.ReadFile(path); err == nil && string(content) == string(token) {
			os.Remove(path)
		}
	}
}
