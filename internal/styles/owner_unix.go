//go:build unix

package styles

import (
	"io/fs"
	"syscall"
)

// owner returns the user a file belongs to; ok is false where the system
// does not tell.
func owner(info fs.FileInfo) (uid int, ok bool) {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return 0, false
	}
	return int(st.Uid), true
}
