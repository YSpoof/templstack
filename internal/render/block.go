package render

// Blocks: an if, a for or a switch of a template that the browser renders
// again (rx/ref.BlockOpen). While a block's body renders, the identities of
// the State calls it makes are recorded, so that the browser can give the
// signals it creates when it renders the body itself the identities the
// server's markers declared.

// OpenBlock starts the record of a block's State identities; blocks nest,
// and each identity goes to the innermost open one.
func (rc *Context) OpenBlock() {
	rc.blocks = append(rc.blocks, []any{})
}

// CloseBlock ends the innermost block's record and returns its identities,
// as Wire writes them, in call order; nil when no block is open.
func (rc *Context) CloseBlock() []any {
	if len(rc.blocks) == 0 {
		return nil
	}
	last := len(rc.blocks) - 1
	ids := rc.blocks[last]
	rc.blocks = rc.blocks[:last]
	return ids
}

// RecordState records id, the identity of a State call, in the innermost
// open block, if any.
func (rc *Context) RecordState(id ID) {
	if last := len(rc.blocks) - 1; last >= 0 {
		rc.blocks[last] = append(rc.blocks[last], id.Wire())
	}
}
