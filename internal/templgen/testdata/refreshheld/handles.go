// Package refreshheld has a page per shard set in a func init whose
// address is handed on: to cx.Refresh, alone or among other arguments,
// which only reads it, or to a function that may assign it.
package refreshheld

import "github.com/yspoof/templstack/ui"

var (
	alone, among, other, kept ui.Shard0
)

func init() {
	alone = ui.NewShard0("refreshheld.alone", Part)
	among = ui.NewShard0("refreshheld.among", Part)
	other = ui.NewShard0("refreshheld.other", Part)
	kept = ui.NewShard0("refreshheld.kept", Part)
}

var save = ui.NewProc0("refreshheld.save", func(cx *ui.Cx) bool {
	cx.Refresh(&alone)
	cx.Refresh(other, &among)
	keep(&kept)
	return true
})

// keep may assign the shard s points to.
func keep(s *ui.Shard0) { _ = s }
