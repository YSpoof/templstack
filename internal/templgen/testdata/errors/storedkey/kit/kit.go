// Package kit declares handles whose keys break the storage key rule, each
// in another way, and one whose key is no constant.
package kit

import "github.com/yspoof/templstack/rx"

var name = "storedkey:var"

// Computed's key is a variable.
var Computed = rx.NewMemoryState(name, "")

// Empty's key is empty.
var Empty = rx.NewMemoryState("", "")

// Long's key is 65 bytes long.
var Long = rx.NewMemoryState("kkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkkk", "")

// Digit's key starts with a digit.
var Digit = rx.NewLocalState("1storedkey", "")

// Spaced's key holds a space.
var Spaced = rx.NewLocalState("storedkey: x", "")

// Framework's key starts with templstack, in another case.
var Framework = rx.NewSessionState("TemplStack:x", "")
