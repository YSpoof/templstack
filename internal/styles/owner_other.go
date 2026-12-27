//go:build !unix

package styles

import "io/fs"

// owner tells nothing: the system has no user ids.
func owner(fs.FileInfo) (uid int, ok bool) { return 0, false }
