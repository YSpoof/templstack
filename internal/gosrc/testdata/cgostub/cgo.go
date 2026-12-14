package cgostub

// #include <stdlib.h>
import "C"

// Name with cgo.
const Name = "cgo"

// Free calls C.
func Free() { C.free(nil) }
