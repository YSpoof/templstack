package ui

import (
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// testSecret and otherSecret are two secrets of 32 bytes.
var (
	testSecret  = []byte("0123456789abcdef0123456789abcdef")
	otherSecret = []byte("fedcba9876543210fedcba9876543210")
)

// newProcess gives the package the keys a process has when it starts, as
// init makes them: those of a random secret of its own, as another
// replica, or this program after a restart, has them. The test's end
// restores the keys before it.
func newProcess(t *testing.T) {
	t.Helper()
	keys := secretKeys.Load()
	t.Cleanup(func() { secretKeys.Store(keys) })
	key := make([]byte, minSecret)
	rand.Read(key)
	setSecret(t, key)
}

// setSecret calls Secret with key and fails the test on an error.
func setSecret(t *testing.T, key []byte) {
	t.Helper()
	if err := Secret(key); err != nil {
		t.Fatal(err)
	}
}

// redirectedFlash submits the flash form, which sets the flash Saved and
// redirects, and returns the flash's cookie as the browser sends it back.
func redirectedFlash(t *testing.T) string {
	t.Helper()
	rw := submitFlash("redirect", false)
	if rw.Code != 303 || flashOf(rw) == "" {
		t.Fatalf("redirect: %d %q", rw.Code, setCookies(rw))
	}
	return cookieOf(flashOf(rw))
}

// shown checks that the destination's render, the page /items, shows the
// flash of cookie once and deletes it.
func shown(t *testing.T, name, cookie string) {
	t.Helper()
	rw := getWith(flashPage(nil), cookie)
	if !strings.Contains(rw.Body.String(), "<p>success:Saved|success:Saved</p>") || flashOf(rw) != "flash=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax" {
		t.Errorf("%s: %q %q", name, rw.Body, setCookies(rw))
	}
}

// Scenarios "Replicas with one secret", "Replicas with different secrets"
// and "Flash of another process": a redirect answered by one process with
// a secret carries a flash that the destination, rendered by another
// process with the same secret, shows; another secret, or none, shows
// nothing.
func TestSecretFlashAcrossProcesses(t *testing.T) {
	setDev(t, true)
	newProcess(t)
	setSecret(t, testSecret)
	cookie := redirectedFlash(t)
	_, value, _ := strings.Cut(cookie, "=")

	newProcess(t)
	setSecret(t, testSecret)
	shown(t, "same secret", cookie)

	newProcess(t)
	setSecret(t, otherSecret)
	notShown(t, "another secret", value)

	newProcess(t)
	notShown(t, "no secret", value)
}

// Without a call to Secret the key is the process's own: a flash written
// before a restart is no flash after it.
func TestSecretNoneKeepsTheProcessKey(t *testing.T) {
	setDev(t, true)
	newProcess(t)
	_, value, _ := strings.Cut(redirectedFlash(t), "=")
	newProcess(t)
	notShown(t, "after a restart", value)
}

// Scenario "Short key": a key under 32 bytes is an error, and the secret
// in force before the call keeps sealing.
func TestSecretShortKey(t *testing.T) {
	setDev(t, true)
	newProcess(t)
	setSecret(t, testSecret)
	for _, key := range [][]byte{nil, {}, otherSecret[:31]} {
		if err := Secret(key); err == nil {
			t.Errorf("a key of %d bytes was accepted", len(key))
		}
	}
	cookie := redirectedFlash(t)
	newProcess(t)
	setSecret(t, testSecret)
	shown(t, "after a short key", cookie)
}

// Scenario "Key changed by the caller": Secret keeps no reference to the
// caller's slice.
func TestSecretKeepsNoReference(t *testing.T) {
	setDev(t, true)
	newProcess(t)
	key := bytes.Clone(testSecret)
	setSecret(t, key)
	for i := range key {
		key[i] = 0
	}
	cookie := redirectedFlash(t)
	newProcess(t)
	setSecret(t, testSecret)
	shown(t, "after the caller changed its slice", cookie)
}

// Scenario "Tag under the secret itself": the flash's key is
// HMAC-SHA256 under the secret of "templstack flash cookie"; a tag made
// with the secret itself as the key is no flash.
func TestSecretDerivedKey(t *testing.T) {
	setDev(t, true)
	newProcess(t)
	setSecret(t, testSecret)
	mac := hmac.New(sha256.New, testSecret)
	mac.Write([]byte("templstack flash cookie"))
	derived := mac.Sum(nil)
	body := "success%3ASaved" + flashTagSep + strconv.FormatInt(time.Now().Add(flashLife).Unix(), 10)
	shown(t, "tag under the derived key", "flash="+body+flashTagSep+tagUnder(derived, "flash", body))
	notShown(t, "tag under the secret", body+flashTagSep+tagUnder(testSecret, "flash", body))
}

// Secret may be called while requests are served; run with -race.
func TestSecretWhileServing(t *testing.T) {
	setDev(t, true)
	newProcess(t)
	var wg sync.WaitGroup
	for i := range 8 {
		key := testSecret
		if i%2 == 1 {
			key = otherSecret
		}
		wg.Go(func() {
			for range 20 {
				if err := Secret(key); err != nil {
					t.Error(err)
				}
				rw := submitFlash("redirect", false)
				getWith(flashPage(nil), cookieOf(flashOf(rw)))
			}
		})
	}
	wg.Wait()
}

// The keys of the three uses differ and none is the secret: a tag made for
// one use (a flash cookie's, a begun token's, a stored token's) is no tag
// of another, whatever text a visitor has the program seal.
func TestSecretKeysArePerUse(t *testing.T) {
	newProcess(t)
	setSecret(t, testSecret)
	keys := [][]byte{testSecret, flashKey(), begunKey(), storedKey()}
	for i, a := range keys {
		for j, b := range keys {
			if i < j && (hmac.Equal(a, b) || sealTag(a, "text") == sealTag(b, "text")) {
				t.Errorf("keys %d and %d are one", i, j)
			}
		}
	}
}
