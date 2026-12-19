// Package kit declares handles whose key breaks the storage key rule, in
// every way the rule names. NewMemoryState panics for each when the package
// starts, so only the generator ever reads them: a page that uses one is an
// error at the use.
package kit

import "github.com/yspoof/templstack/rx"

var key = "storedkeyrule:variable"

// Long's key is 65 bytes.
var Long = rx.NewMemoryState("a123456789012345678901234567890123456789012345678901234567890:xxx", "")

// Longest's key is 64 bytes: the rule's limit, so no error.
var Longest = rx.NewMemoryState("a123456789012345678901234567890123456789012345678901234567890:xx", "")

// Space's key has a space.
var Space = rx.NewLocalState("a b", "")

// Framework's key starts with templstack, in any case.
var Framework = rx.NewSessionState("TemplStack:x", "")

// Digit's key starts with a digit.
var Digit = rx.NewMemoryState("1st", "")

// Accent's key has a letter outside ASCII.
var Accent = rx.NewMemoryState("café", "")

// Empty's key is empty.
var Empty = rx.NewLocalState("", "")

// Variable's key is a variable, not a constant.
var Variable = rx.NewSessionState(key, "")

// Fine's key is a constant of the rule.
var Fine = rx.NewMemoryState("storedkeyrule:fine", "")
