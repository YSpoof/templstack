package ui

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"sync/atomic"
)

// minSecret is the shortest secret Secret accepts, in bytes.
const minSecret = 32

// derivedKeys are the keys the framework derives from the program's
// secret, one per use; it never uses the secret itself as a key.
type derivedKeys struct {
	flash []byte // seals the flash's cookie
	// begun and stored seal the references of direct uploads: begun ones
	// between the hooks, stored ones in a submission (formdirect.go).
	begun, stored []byte
}

// secretKeys holds the keys derived from the last secret Secret set: at
// first a random one of the process (init).
var secretKeys atomic.Pointer[derivedKeys]

// init gives the process a random secret, so that without a call of
// Secret each process seals with keys of its own.
func init() {
	key := make([]byte, minSecret)
	rand.Read(key)
	Secret(key)
}

// Secret sets the program's secret, from which the framework derives the
// keys of what it seals: the flash's cookie and the references of direct
// uploads (Direct). Without it each process seals with a random key of its
// own, so a flash written before a redirect by one replica of a program is
// not shown when another replica, or the program after a restart, renders
// the destination, and an upload begun on one replica cannot be completed
// or submitted on another. Call Secret at start,
// before serving, with the same value in every replica, such as 32 random
// bytes from the application's secret store; keep it out of the
// repository. Give each program and each environment its own secret: a
// flash sealed by one opens in every program that has it. key must be at
// least 32 bytes; a shorter one is an error and sets nothing. Length is
// all Secret checks: a passphrase can be guessed from one flash cookie, so
// use random bytes. Secret keeps no reference to key. A later call
// replaces the earlier secret, and the flashes sealed under it are lost.
// It is safe for concurrent use.
func Secret(key []byte) error {
	if len(key) < minSecret {
		return fmt.Errorf("ui.Secret: the key is %d bytes; at least %d are needed", len(key), minSecret)
	}
	secretKeys.Store(&derivedKeys{
		flash:  derivedKey(key, "templstack flash cookie"),
		begun:  derivedKey(key, "templstack directUpload begun"),
		stored: derivedKey(key, "templstack directUpload stored"),
	})
	return nil
}

// derivedKey returns the key of purpose derived from secret: HMAC-SHA256
// under secret of purpose, so each purpose has its own key and none is the
// secret.
func derivedKey(secret []byte, purpose string) []byte {
	mac := hmac.New(sha256.New, secret)
	mac.Write([]byte(purpose))
	return mac.Sum(nil)
}

// sealTag returns the tag of text under key, one of the derived keys: its
// HMAC-SHA256, computed as derivedKey computes one, in unpadded base64url.
func sealTag(key []byte, text string) string {
	return base64.RawURLEncoding.EncodeToString(derivedKey(key, text))
}
