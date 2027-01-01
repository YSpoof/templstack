// News of a session change between the open tabs of a browser: a sign-in or
// a sign-out one tab notices reaches the others at once, whatever replica
// each is connected to. The server tells only the connections of its own
// process that carried the old session (ui/cookie.go).
//
// A tab sends when an answer says the session changed (stale.js), and when a
// document starts, whose own answer no script sees: then with the tag of the
// visitor the page was rendered for, or without a tag when a plain net/http
// handler left the mark of a change (sessionMark.js): two pages of no visitor
// would ignore each other's tags. Nothing a tab hears makes it send.

import { get } from "./dom.js";
import { readVisitor } from "./ownScript.js";
import { sessionTold } from "./sessionGone.js";
import { kind, newId, takeSessionMark } from "./sessionMark.js";
import { onSessionChange } from "./stale.js";
import { openTabChannel } from "./tabChannel.js";
import { onVisitorAdopted } from "./visitor.js";

const idForm = /^[0-9a-f]{32}$/;
/** tagForm is that of a visitor's tag (ui/snapshot.go), "" for a page that names none. */
const tagForm = /^(?:[0-9a-f]{16})?$/;
/** seenIds is how many ids of news heard a tab remembers. */
const seenIds = 64;

/**
 * pace are the waits between two acts on news, in milliseconds: the first,
 * doubling up to max, from the first again after quiet without one: any
 * script of the origin can send news, again and again, and an application
 * may change its sessions often; each act asks every live part.
 */
const pace = { first: 1000, max: 30_000, quiet: 60_000 };

const wellFormed = (news) => typeof news?.id === "string" && idForm.test(news.id) && (news.tag === null || (typeof news.tag === "string" && tagForm.test(news.tag)));

/**
 * paced returns act held to pace: at once, or once when the wait since the
 * last one is over, however often it was called meanwhile.
 */
const paced = (act) => {
  let last = -Infinity;
  let gap = 0;
  let held = null; // the timer of the act held back
  const run = () => {
    held = null;
    const now = Date.now();
    gap = now - last >= pace.quiet ? pace.first : Math.min(gap * 2, pace.max);
    last = now;
    act();
  };
  return () => {
    if (held !== null) return;
    // The clock may have been set back: no wait is longer than gap.
    const wait = Math.min(last + gap - Date.now(), gap);
    if (wait > 0) held = setTimeout(run, wait);
    else run();
  };
};

/**
 * openSessionNews sends and hears the session's news for the page of
 * document, whose window is view, as it starts. renew() makes the live
 * connection again and has every live part ask again (live.js renewLive),
 * and does nothing on a page without live parts. forget() drops the pages
 * fetched ahead, the old session's, at each news taken: no wait holds it.
 *
 * The tag of another tab's document is news when it is not the last one this
 * tab knows: its page's, or that of the news it acted on last. It knows none
 * after a change that came without a tag, nor once its page took the tag of
 * an answer (visitor.js), which a name's comes with and no word of a change
 * (ui.SnapshotVisitor without cx.SessionChanged), nor after news of a page of no
 * visitor ("" comes back at each sign-out, a session's tag never), nor on a
 * page from a shared cache, whose tag ("?") is no visitor's.
 *
 * A document that starts and finds the mark of a change keeps its page's tag,
 * mostly that of the session after the change. The page may have been asked
 * for before it, though, and a change may keep the session and so the tag: the
 * first equal tag has the page ask again, once, without counting as news for
 * the gone signal. A page of no visitor knows none: "" says too little.
 *
 * Shown again from the back-forward cache it knows none either: it missed the
 * news sent meanwhile, and a sign-in may lie in that gap, whose sign-out ("")
 * a page of no visitor would else ignore. The cost: on a site without sessions
 * such a tab acts on every later document start of another tab, paced.
 */
export const openSessionNews = (document, view, { renew, forget }) => {
  if (!view) return;
  const own = readVisitor(document);
  let known = own !== null && tagForm.test(own) ? own : null;
  let unsure = false; // the page may be older than the change whose mark it found
  const seen = new Set();
  const renewPaced = paced(renew);
  // A hidden tab holds no connection: renew only marks what it asks once
  // shown, however often.
  const askAnew = () => {
    unsure = false;
    forget();
    if (get(document, "visibilityState") === "hidden") renew();
    else renewPaced();
  };
  // The gone signal knows of the news at once, whatever the wait and whatever
  // the page asks with.
  const act = () => {
    sessionTold(document);
    askAnew();
  };

  const channel = openTabChannel(view, "session", {
    onMessage: (heard, news) => {
      if (heard !== kind || !wellFormed(news) || seen.has(news.id)) return;
      seen.add(news.id);
      if (seen.size > seenIds) seen.delete(seen.values().next().value);
      if (news.tag !== null && news.tag === known) {
        if (unsure) askAnew();
        return;
      }
      known = news.tag || null;
      act();
    },
    // What was sent while the page was in the back-forward cache is lost.
    // No document started since a plain handler left its mark: this page
    // is the one to tell of it.
    onRestore: () => {
      if (takeSessionMark(document)) changed();
      known = null;
      act();
    },
  });
  const tell = (tag) => channel.post(kind, { id: newId(), tag });
  const changed = () => {
    known = null;
    tell(null);
  };
  onSessionChange(view, changed);
  onVisitorAdopted(view, () => (known = null));
  // Two documents that start at once may both find the mark: a tab that
  // hears both acts on them paced.
  if (takeSessionMark(document)) {
    known ||= null;
    unsure = true;
    tell(null);
  } else if (known !== null) tell(known);
};
