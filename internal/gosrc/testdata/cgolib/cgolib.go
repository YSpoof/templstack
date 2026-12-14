package cgolib

// #include <stdlib.h>
import "C"

// Name is plain Go in a package that uses cgo.
const Name = "cgo"

// Free calls C.
func Free() { C.free(nil) }
