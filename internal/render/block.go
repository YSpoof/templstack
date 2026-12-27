package render

// Blocks: an if, a for or a switch of a template that the browser renders
// again (rx/ref.BlockOpen). While a block's body renders, the identities of
// the State and Ref calls it makes are recorded, so that the browser can
// give the signals and references it creates when it renders the body itself
// the identities the server's markers declared.

// openBlock is the record of one open block: the identities of its State
// and Ref calls, and whether the frame digest leaves its body out (live.go).
type openBlock struct {
	ids []any
	cut bool
}

// OpenBlock starts the record of a block's State and Ref identities; blocks nest,
// and each identity goes to the innermost open one. cut says that the
// frame digest leaves the block's body out, a body rendered from live
// state: the state declared in it, in nested blocks too, does not count in
// the frame either.
func (rc *Context) OpenBlock(cut bool) {
	rc.blocks = append(rc.blocks, openBlock{ids: []any{}, cut: cut})
}

// CloseBlock ends the innermost block's record and returns its identities,
// as Wire writes them, in call order; nil when no block is open.
func (rc *Context) CloseBlock() []any {
	if len(rc.blocks) == 0 {
		return nil
	}
	last := len(rc.blocks) - 1
	ids := rc.blocks[last].ids
	rc.blocks = rc.blocks[:last]
	return ids
}

// inCutBlock reports whether an open block's body is left out of the frame
// digest: what is written inside it counts not at all.
func (rc *Context) inCutBlock() bool {
	for _, b := range rc.blocks {
		if b.cut {
			return true
		}
	}
	return false
}

// RecordState records id, the identity of a State or Ref call (rx/elementref.go),
// in the innermost open block, if any. A ref's id marked in cutStates is
// harmless: a ref has no table entry.
func (rc *Context) RecordState(id ID) {
	last := len(rc.blocks) - 1
	if last < 0 {
		return
	}
	rc.blocks[last].ids = append(rc.blocks[last].ids, id.Wire())
	if rc.table != nil && rc.inCutBlock() {
		mark(&rc.table.marks.cutStates, id.Text())
	}
}
