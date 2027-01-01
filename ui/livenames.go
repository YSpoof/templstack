package ui

import (
	"maps"
	"net/http"
	"slices"
)

// A connection's names changed in place (live-names-in-place): a page
// whose live names change while its connection is open, a page region
// swapped under kept layouts, sends POST namesPath with the connection's
// id, a random token of the update and its whole new set. The set passes
// the checks of a connection's own; the connection's goroutine then swaps
// its names between two frames and writes ["names", SHARDS, EVENTS, BOUND,
// TOKEN] there: every frame before it is of the old names, every one after
// of the new. The token tells the page the frame ends its own update, not
// one of whoever else holds the id. Its attached streams are no names and
// keep their runs.

// namesPath is where a page changes its connection's names in place.
const namesPath = livePath + "/names"

// serveNames serves POST namesPath, {"conn": CONN, "token": TOKEN,
// "shards": {NAME: GEN}, "resources": {NAME: GEN}, "events": [NAME]}: the request checks and the body of a connection, then
// the connection by its id and the session the request carried, then each
// name's tree check and chain, as a connection's. 204: the connection
// writes the names frame; 409: a connection unknown, ended, of another
// session, or with an update under way, or checks that started or ended a
// session, whose cookie the answer carries. Either carries what the guards
// of refused live shards said of the session (tellGone), or that the page is
// of another visitor (markVisitor).
func serveNames(rw http.ResponseWriter, r *http.Request, protection *http.CrossOriginProtection) {
	rw.Header().Set("Cache-Control", "no-store")
	if !checkPost(rw, r, protection, liveEndpoint, "") {
		return
	}
	body, ok := readLiveRequest(rw, r, true)
	if !ok {
		return
	}
	c := hub.claim(body.conn, body.session)
	if c == nil {
		refuseNames(rw, r)
		return
	}
	checked := false
	defer func() {
		if !checked { // a chain aborted the handler: the next update may come
			hub.unclaim(c)
		}
	}()
	kept, gone := keptNames(r, rw.Header(), body)
	kept.token = body.token
	// On the 409 of checks that ended the session too: the page's next
	// request carries none, so its guard would no longer say refresh.
	tellGone(rw.Header(), c, gone)
	markVisitor(rw, r, liveEndpoint, "")
	if answerSession(r) != c.session {
		// A chain started or ended a session: the connection belongs to
		// the one the request carried, so the page connects again, with
		// the session this answer leaves it.
		refuseNames(rw, r)
		return
	}
	checked = true
	if !hub.rename(c, kept) {
		// The connection ended, maybe with its session: the page connects
		// again and is told then (tellGone).
		rw.Header().Del(sessionGoneHeader)
		refuseNames(rw, r)
		return
	}
	rw.WriteHeader(http.StatusNoContent)
}

// refuseNames answers an update of a connection's names 409: the page
// makes its connection again.
func refuseNames(rw http.ResponseWriter, r *http.Request) {
	answerError(rw, r, "409 conflict: the live connection's names cannot change in place", http.StatusConflict)
}

// claim returns the connection connID for an update of its names by a
// request of the session id session, marked as checked; nil for one
// unknown, ended or of another session, or whose last update is checked
// or not yet applied. Every update passes here before its checks: the one
// place a limit on their rate would go.
func (h *liveHub) claim(connID, session string) *liveConn {
	h.mu.Lock()
	defer h.mu.Unlock()
	c := h.byID[connID]
	if c == nil || c.session != session || c.kick != "" || c.w == nil || c.checking || c.next != nil {
		return nil
	}
	c.checking = true
	return c
}

// unclaim frees c, which claim returned, for the next update, when its
// checks ended without rename.
func (h *liveHub) unclaim(c *liveConn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	c.checking = false
}

// rename hands kept, the names an update of c kept at its checks, to c's
// goroutine, which applies them when it wakes; c is the connection claim
// returned for that update. It reports false when c ended during the
// checks.
func (h *liveHub) rename(c *liveConn, kept liveKept) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	c.checking = false
	if c.kick != "" || h.byID[c.id] != c {
		return false
	}
	c.next = &kept
	c.wakeUp()
	return true
}

// swap applies c.next, the names an update kept, and returns the names
// frame: c stops listening to the names it no longer keeps, or keeps for
// another audience, and listens to those it did not keep; a name kept for
// the same audience is not touched, so none of its frames is lost or
// doubled. A shard whose generation for its audience is not the one the
// page listed is marked, so its refresh follows the frame, unless written,
// the refreshes before the frame, told the page that generation. The
// caller, take, holds mu.
func (h *liveHub) swap(c *liveConn, written []liveRefresh) []byte {
	k := *c.next
	c.next = nil
	for name, audience := range c.events {
		if was, kept := k.events[name]; !kept || was != audience {
			h.dropEvent(c, name, audience)
		}
	}
	for name, audience := range k.events {
		if was, had := c.events[name]; !had || was != audience {
			h.addEvent(c, name, audience)
		}
	}
	for _, name := range c.names {
		if _, kept := k.names[name]; !kept || k.audiences[name] != c.audiences[name] {
			h.dropName(c, name, c.audiences[name])
		}
	}
	for name, seen := range k.names {
		audience := k.audiences[name]
		if !slices.Contains(c.names, name) || audience != c.audiences[name] {
			h.addName(c, name, audience)
		}
		if gen := h.names[name].generationFor(audience); gen != seen && !slices.Contains(written, liveRefresh{name, gen}) {
			c.mark(name)
		}
	}
	c.names, c.audiences, c.events, c.withResources = slices.Sorted(maps.Keys(k.names)), k.audiences, k.events, k.withResources
	return keptFrame(liveFrameNames, c.names, slices.Sorted(maps.Keys(c.events)), k.token, k.withResources)
}
