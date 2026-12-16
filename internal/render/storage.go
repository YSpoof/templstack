package render

import (
	"encoding/json/v2"
	"fmt"
	"reflect"
	"regexp"
	"strings"
)

// StoredBytes is the longest JSON text a storage signal (rx.LocalStorage,
// rx.SessionStorage) keeps under its key; browser/testdata/limits.json
// holds it for both sides. The browser counts UTF-16 code units, the
// server bytes of UTF-8, which are never fewer: the stricter check.
const StoredBytes = 65536

// storageKey is the rule of the keys of storage signals: an ASCII letter,
// then ASCII letters, digits, ".", "_", "-" and ":", at most 64 bytes.
// browser/testdata/names.json (storedKeys) pins it for both sides.
var storageKey = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9._:-]{0,63}$`)

// ValidStorageKey reports whether key may name a storage signal: the rule
// of storageKey, and not starting with "templstack" in any case, the
// prefix of the framework's own keys (browser/snapshot.js).
func ValidStorageKey(key string) bool {
	return storageKey.MatchString(key) && !strings.HasPrefix(strings.ToLower(key), "templstack")
}

// StorageSignature returns the type descriptor and the encoded JSON of
// initial, the value a storage signal starts from: what every declaration
// of one key in a render must agree on. It fails for a type that cannot
// travel and for text longer than StoredBytes, which the browser would
// never store.
func StorageSignature(initial reflect.Value) (string, error) {
	d, err := Descriptor(initial.Type())
	if err == nil {
		err = checkDescriptor(d)
	}
	if err != nil {
		return "", err
	}
	encoded, err := EncodeValue(initial)
	if err != nil {
		return "", err
	}
	text, err := json.Marshal(encoded, json.Deterministic(true))
	if err != nil {
		return "", err
	}
	if len(text) > StoredBytes {
		return "", fmt.Errorf("its initial value is longer than %d bytes of JSON", StoredBytes)
	}
	return d + " " + string(text), nil
}

// DeclareStorage records that the render declares a storage signal of kind
// ("l" localStorage, "t" sessionStorage) under key with signature sig
// (StorageSignature), and reports false when an earlier declaration of the
// kind and key had another signature.
func (rc *Context) DeclareStorage(kind, key, sig string) bool {
	if known, ok := rc.storageKeys[kind+" "+key]; ok {
		return known == sig
	}
	if rc.storageKeys == nil {
		rc.storageKeys = map[string]string{}
	}
	rc.storageKeys[kind+" "+key] = sig
	return true
}
