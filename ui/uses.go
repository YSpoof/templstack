package ui

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// uses holds, by the reference of a block's function, the tables of other
// packages whose components the block renders (registerUses), and the
// fingerprint of the browser forms of each component of the generated
// packages, by qualified name (registerForms).
var uses struct {
	sync.RWMutex
	byRef map[string][]string
	forms map[string]string
}

func init() {
	link.RegisterUses = registerUses
	link.RegisterForms = registerForms
	render.ScriptUses = scriptUses
}

// registerUses records the tables of other packages that the blocks of the
// generated file whose table is key use, by table entry, and checks the
// fingerprint of each table of another package the file's blocks and views
// use, and of each component of another package whose form they copied,
// against the table or the forms as registered: generated code calls it
// from init as gen.RegisterUses, after the packages it imports registered
// theirs. A table or a form that changed since the file was generated, or
// that is gone, panics: the file's blocks would write it as it was.
func registerUses(key string, byEntry map[int][]string, fingerprints map[string]string) {
	_, _, caller := callerOrigin()
	file := cmp.Or(tableFile(caller), "table "+key)
	for _, used := range slices.Sorted(maps.Keys(fingerprints)) {
		if have, ok, name := usedFingerprint(used); !ok || have != fingerprints[used] {
			panic(fmt.Sprintf("ui/gen: RegisterUses: the blocks and views of %s were generated against %s as it was then, and %s has changed or is not generated: "+
				"generate both packages in one run (templstack generate ./...)", file, name, name))
		}
	}
	uses.Lock()
	defer uses.Unlock()
	if uses.byRef == nil {
		uses.byRef = map[string][]string{}
	}
	for n, keys := range byEntry {
		uses.byRef[key+"."+strconv.Itoa(n)] = keys
	}
}

// usedFingerprint returns the fingerprint of what key names as registered,
// whether it is, and its name for messages: the forms of a component when
// key is its qualified name, which holds a dot, else a table.
func usedFingerprint(key string) (string, bool, string) {
	if strings.Contains(key, ".") {
		uses.RLock()
		defer uses.RUnlock()
		have, ok := uses.forms[key]
		return have, ok, key
	}
	registry.Lock()
	defer registry.Unlock()
	source, ok := registry.sources[key]
	return tableFingerprint(source), ok, cmp.Or(registry.files[key], "table "+key)
}

// registerForms records the fingerprint of the browser forms of the
// components of one generated package, by qualified name: generated code
// calls it from init as gen.RegisterForms.
func registerForms(fingerprints map[string]string) {
	uses.Lock()
	defer uses.Unlock()
	if uses.forms == nil {
		uses.forms = map[string]string{}
	}
	maps.Copy(uses.forms, fingerprints)
}

// scriptUses is render.ScriptUses: the tables of other packages that the
// block whose function is ref renders components of, none for any other
// reference.
func scriptUses(ref string) []string {
	uses.RLock()
	defer uses.RUnlock()
	return uses.byRef[ref]
}

// tableFingerprint returns the fingerprint of a table's source as the
// generator writes it for RegisterUses: the first 8 hexadecimal digits of
// its SHA-256.
func tableFingerprint(source string) string {
	sum := sha256.Sum256([]byte(source))
	return hex.EncodeToString(sum[:4])
}
