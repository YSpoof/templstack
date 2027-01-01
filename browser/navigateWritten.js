// The render after a write of a render key (docs/urlstatewrites.md, "Writing a
// render key"): the page on screen prepared for the address with the key
// written and shown in place, for navigatePage.js, with no history entry.
//
// Who wrote the key decides (writer.js):
//
// - a field the visitor types in: the field shows the value, so the page may
//   lag behind. The address is written, and a render that would lose
//   something entered is held back, looked at again as the page changes.
// - anything else: a move (navigateMove.js), a navigation to that address.
//   The address and the key change as its page is shown, so the page on
//   screen, its key's signal and the address never disagree.

import { noteView, restoreView } from "./carryView.js";
import { maxRedirects } from "./navigateFetch.js";
import { createMoves } from "./navigateMove.js";
import { prepareLimit } from "./navigatePending.js";
import { limitTimer } from "./policy.js";
import { whenFlushed } from "./reactive.js";
import { loopBrake } from "./refreshBrake.js";
import { createHold } from "./renderHold.js";
import { changedAt, flushWrites, writtenBy } from "./urlState.js";

/**
 * createWritten returns the render after a write of the page of document for
 * createPages, which hands it its own steps: busy() whether a navigation or
 * a refresh is under way, navigating() a navigation alone; active() whether
 * pages are shown in place, null while decided, a promise, is not settled;
 * begin and end of the pending marks, mayLeave() the leave guard's question
 * of a link; prepare(url, signal) and prepareLeaving(url, signal) a
 * navigation's preparation of url, the second with its leave, or { redirect }
 * for a redirect answer, and depart(url, page, signal) the leave alone;
 * address() the address written, rendered() the one the page on screen was
 * rendered for, behind() the render keys whose values differ between them;
 * samePage(to, url) the address of the redirect to when it is of url's page,
 * else null; move(url), which writes that address, and place(url), which
 * gives it to the history entry as its page is shown; partOf(page) the part
 * of the page that page replaces, or, for null, the part any render
 * replaces; keepOf(url) what noteKeep notes for it; keeps(page) whether
 * page takes what was entered (keepsFor); show, shown(url) which
 * names the entry's page to the driver, announce, reload,
 * loadDocument(url), which replaces the document, the driver's go, and dev;
 * renewed() gives the entry the record of the page a move showed in it
 * (snapshot.js). It returns written(fresh), moving(), whether a move is
 * under way, cancel(), drop(navigated) and left(), told as a navigation
 * replaces the page: a move written on it, after the navigation began, is
 * not the next page's.
 */
export const createWritten = (document, { busy, navigating, active, decided, begin, end, mayLeave, prepare, prepareLeaving, depart, address, rendered, behind, samePage, move: writeAddress, place, partOf, keepOf, keeps, show, shown, renewed, announce, reload, loadDocument, go, dev }) => {
  const hold = createHold(document, dev, () => moves.choosing(), (ended) => retry(ended));
  const loops = loopBrake(document, () => written());
  let asked = null; // the timer of the render asked for
  let current = null; // the render under way: { own, url, move }, move null for a field's
  let waiting = null; // what the render asked for waits for (renderHold.js wait)
  let held = null; // the render held back: { address, still }, still() what it would lose now, null for a failed one
  let counted = false; // whether the brake counted the last write
  let failing = false; // whether a failure was said since the last page shown
  const told = new Set(); // the pages development mode said a hold of

  const release = () => {
    held = null;
    hold.watch(false);
  };

  /** leave stops the render under way: another takes its place. */
  const leave = () => {
    if (current === null) return;
    current.left = true;
    current.own.abort();
    current = null;
    loops.ended();
  };

  /**
   * drop forgets a render asked for and stops the one under way, for the
   * navigation, move, refresh or render that begins; for a navigation, the
   * moves asked for and the choice being made too.
   */
  const drop = (navigated = false) => {
    clearTimeout(asked);
    if (navigated) moves.drop();
    waiting = null;
    release();
    leave();
    if (navigated) loops.reset();
  };

  /** cancel stops the render under way, whose page is never shown. */
  const cancel = () => {
    if (current === null) return;
    leave();
    end();
  };

  /**
   * written is told when the address was written (fresh), or the page on
   * screen or what held a render back changed. A field's render under way
   * for another address than the one written ends. When the page on screen
   * shows another value of a render key, its render is asked for: it starts
   * in a task of its own, so the write a navigation makes first renders
   * nothing.
   */
  const written = (fresh = false) => {
    if (fresh) {
      counted = false;
      waiting = null;
      release();
    }
    if (current?.move === null && current.url.href !== address().href) cancel();
    if (behind().length === 0) return;
    clearTimeout(asked);
    asked = setTimeout(start, 0);
  };

  /** retry tries a render held back again once what held it is gone; a failed one at the end of a call or a submission (ended). */
  const retry = (ended) => {
    if (held === null || (held.still === null ? !ended : held.still() !== null)) return;
    release();
    written();
  };

  /** start starts the render a field's write asked for, unless something holds it back. */
  const start = () => {
    const keys = behind();
    if (busy() || active() !== true || current !== null || waiting !== null || held?.address === address().href || keys.length === 0) return;
    if (!loops.passes(!counted, changedAt(document), keys, address().pathname)) return;
    counted = true;
    const until = hold.wait(partOf(null));
    if (until !== null) {
      waiting = until;
      until.then(() => {
        if (waiting !== until) return;
        waiting = null;
        written();
      });
      return;
    }
    const typed = writers(keys);
    const still = () => hold.loss(partOf(null), typed);
    const lost = still();
    if (lost !== null) {
      giveUp(lost, still);
      return;
    }
    begin(null, null, { written: true });
    render(address(), null);
  };

  /** writers returns the fields that wrote keys. */
  const writers = (keys) => new Set(keys.map((key) => writtenBy(document, key)));

  /** giveUp holds a field's render back until the next write, or until still() finds nothing; development mode says why, once per page. */
  const giveUp = (lost, still) => {
    held = { address: address().href, still };
    hold.watch(true);
    const { pathname } = address();
    if (!dev || lost === null || told.has(pathname)) return;
    told.add(pathname);
    console.warn(`templstack: a write of ${behind().map((key) => JSON.stringify(key)).join(", ")} changed the address of ${pathname} alone: to render the page again would lose something of the visitor's: ${lost.what}`, lost.el);
  };

  /**
   * render shows the page on screen again for the address to: the one a
   * field wrote (move null), or the one move goes to. No history entry or
   * scroll change, no view transition; what was typed into URL state since
   * stays (navigatePage.js show), but in a page of another visitor. A redirect to another address of the page
   * is rendered in its place, one to another page is a navigation to it. An
   * answer that meets work under way in the part it replaces is kept until
   * that ends (renderHold.js wait). One that is not the visitor's move is
   * then held back once more: the answer says what it replaces.
   */
  const render = async (to, move) => {
    const own = new AbortController();
    const visitor = move?.visitor === true;
    const mine = (current = { own, url: to, move, left: false });
    const typed = move === null ? writers(behind()) : null;
    let url = to;
    let lapsed = () => false;
    /** over ends the render without a swap; the leave of a move goes on in the navigation a redirect starts. */
    const over = () => {
      own.abort();
      if (current === mine) current = null;
    };
    /** keep keeps the page on screen; still() tells what a render would lose, null for one that failed. */
    const keep = (lost = null, still = null) => {
      over();
      if (move === null) giveUp(lost, still);
      else if (lost !== null) moves.refused(move.keys, lost);
      end();
    };
    const fetched = async () => {
      const timer = limitTimer(own, prepareLimit, { capped: false }); // a lapse loads the document, no timeout the page sees
      lapsed = timer.fired;
      try {
        for (let hops = 0; ; hops++) {
          const page = await timer.bound((visitor ? prepareLeaving : prepare)(url, own.signal));
          own.signal.throwIfAborted();
          const next = page.redirect === undefined || hops === maxRedirects ? null : samePage(page.redirect, url);
          if (next === null) return page;
          mine.url = url = next;
          if (move === null) writeAddress(url);
        }
      } finally {
        timer.clear();
      }
    };
    const idle = async (part) => {
      for (let until = hold.wait(part); until !== null; until = hold.wait(part)) {
        await until;
        own.signal.throwIfAborted();
      }
    };
    /** lossOf waits until page can be shown and returns what that would lose, as { lost, still }; lost null for nothing. A page of another visitor loses what another page would. */
    const lossOf = async (page) => {
      await idle(partOf(page));
      const still = () => {
        if (visitor) return null;
        return keeps(page) ? hold.comingLoss(partOf(page), page, keepOf(url), typed) : hold.lossByLeaving(partOf(page), typed);
      };
      return { lost: still(), still };
    };
    let swapping = false;
    try {
      if (move !== null) await idle(partOf(null));
      let page = await fetched();
      let found = page.redirect === undefined ? await lossOf(page) : { lost: null };
      if (move !== null && !visitor && page.redirect === undefined && found.lost === null) {
        // Nothing would be lost, so the page is left; what its handlers
        // saved first may change the answer.
        if (await depart(url, page, own.signal)) page = await fetched();
        found = page.redirect === undefined ? await lossOf(page) : { lost: null };
      }
      if (page.redirect !== undefined) {
        const still = () => (visitor ? null : hold.lossByLeaving(partOf(null), typed));
        const lost = still();
        if (lost !== null) {
          fail(`it redirects to ${page.redirect}, which would lose ${lost.what}`);
          keep(lost, still);
          return;
        }
        over();
        if (move === null) {
          giveUp(null, null);
          end();
        }
        if ((await go(page.redirect, { replace: true, external: true, redirect: true })) === false && move !== null) end();
        return;
      }
      if (found.lost !== null) {
        keep(found.lost, found.still);
        return;
      }
      swapping = true;
      current = null; // from here nothing stops it
      failing = false;
      const view = noteView(document, { writing: typed ?? new Set(), entered: !visitor });
      show({ ...page, address: url }, { skip: true, written: move === null ? to : move.base, move: move !== null, enter: () => move !== null && place(url) }, (swapped, kept) => {
        shown(url);
        if (move !== null) renewed();
        // A microtask later: the new page's mount handlers ran up to their
        // first awaited call (triggers.js); a dialog one of them opened by
        // then is left alone.
        queueMicrotask(() =>
          whenFlushed(() => {
            restoreView(document, view, kept);
            announce(url, swapped, true);
          }),
        );
      });
    } catch (error) {
      if (own.signal.aborted && !lapsed()) return;
      if (current === mine) current = null;
      if (!swapping && error.refused) {
        keep(); // the layouts' guard: the visitor stays
        return;
      }
      const still = () => (swapping || visitor ? null : hold.lossByLeaving(null, typed));
      const lost = still();
      if (error.network || lost !== null) {
        fail(error);
        keep(lost, lost === null ? null : still);
        return;
      }
      console.warn("templstack: loading the page instead", error);
      if (move !== null) {
        loadDocument(url);
        return;
      }
      flushWrites(document); // the address the document loads holds what was typed meanwhile
      reload({ ask: false });
    } finally {
      if (!mine.left) loops.ended();
    }
  };

  /** fail says that a render failed with the page kept, once until a page is shown. */
  const fail = (why) => {
    if (!failing) console.warn("templstack: the page was not rendered for the address its render key wrote", why);
    failing = true;
  };

  const moves = createMoves(document, {
    shows: active,
    decided,
    navigating,
    underWay: () => (current?.move ? { ...current.move, url: current.url } : null),
    cancel,
    rendered,
    mayLeave,
    loss: () => hold.loss(partOf(null), null),
    loops,
    make: (move) => {
      begin(null, move.visitor ? move.url : null, { move: true });
      render(move.url, move);
    },
    dev,
  });

  return { written, moving: () => current?.move != null, cancel, drop, left: () => moves.drop(true) };
};
