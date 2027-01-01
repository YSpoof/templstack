// The visitor the page on screen acts for: every request staleFetch (stale.js)
// stamps names it in X-Templstack-Visitor, so the server refuses an act of a
// page rendered for another visitor than the session's, and marks the answer
// to a read.
//
// The tag sent is the page's own (ownScript.js readVisitor) until an answer
// gives another: that of one of its requests, which changed the session, or
// that of a page fetched, whose request renewed it. The page is that one's
// from then on (visitorNow), for the navigation (visitorStays) and the
// snapshots too.

import { get } from "./dom.js";
import { readVisitor } from "./ownScript.js";

/** visitorHeader names the tag a request is sent with, and the one an answer gives. */
export const visitorHeader = "X-Templstack-Visitor";

/** fromHeader names, on the answer to a page's fetch, the tag of the session its request came with. */
const fromHeader = "X-Templstack-Visitor-From";

/**
 * pages holds, per window, the page on screen:
 *
 * - sent, the tag its requests name, null for one that cannot be read;
 * - tags, its own and those it adopted: all of one person (or, the first, of
 *   no one), as the server tells a tag only for a sign-in from no one and for
 *   a renewal the application declared;
 * - takes, whether it still takes another: no more once its session may have
 *   become another visitor's, or it holds another's content;
 * - mixed, whether it holds another visitor's content: it sends no act then
 *   (stale.js staleFetch), and the next page shown replaces it whole, its
 *   layouts and kept elements too (visitorStays).
 */
const pages = new WeakMap();

const asks = new WeakMap(); // answer -> the tag its request was sent with

const outdated = new WeakSet(); // the answers visitorOutdated names

const adoptions = new WeakMap(); // window -> fns

/** onVisitorAdopted adds a listener called as fn() when the page in view takes the tag of an answer (sessionGone.js, sessionNews.js). */
export const onVisitorAdopted = (view, fn) => adoptions.set(view, [...(adoptions.get(view) ?? []), fn]);

/** adopt has the page in view send tag from now on. */
const adopt = (view, tag) => {
  const page = pages.get(view);
  pages.set(view, { ...page, sent: tag, tags: [...page.tags, tag] });
  for (const fn of adoptions.get(view) ?? []) fn();
};

/**
 * lock has the page in view take no tag any more, mixed when it holds another
 * visitor's content. It names the tag asked again, which is the session's no
 * more: an older request's renewal, whose cookie is stored last, would else
 * have that content act for the first visitor.
 */
const lock = (view, asked, mixed) => {
  const page = pages.get(view);
  pages.set(view, { ...page, sent: page.takes && asked !== "" ? asked : page.sent, takes: false, mixed: page.mixed || mixed });
};

/** holds reports whether tag is one person's of page's tags, and the page still takes others: the one it sends is that person's too. */
const holds = (page, tag) => page?.takes === true && tag !== "" && page.tags.includes(tag);

/**
 * visitorShown says that the page of document, rendered for the visitor tag
 * (null: not readable), is on screen now, whole: what the page before adopted
 * ends. Not after a swap of the page region: the layouts stay, and with them
 * what the page is. Nor where the swap of the body carried something over (a
 * kept element or attribute, what was entered) from a page that takes no tag
 * any more, which may be another visitor's, or from one that took another than
 * tag since the swap was prepared: it is that one's. One rendered before a
 * renewal that the page before took is the same person's (holds), and sends
 * the new tag: the old session is the browser's no more.
 */
export const visitorShown = (document, tag = readVisitor(document), carried = false) => {
  const view = get(document, "defaultView") ?? null;
  const before = pages.get(view);
  if (carried && before !== undefined && (!before.takes || (before.sent !== "" && before.sent !== tag))) return;
  const late = tag !== before?.sent && holds(before, tag);
  const own = late ? { sent: before.sent, tags: before.tags.filter((held) => held !== "") } : { sent: tag, tags: tag === null ? [] : [tag] };
  if (view !== null) pages.set(view, { ...own, takes: true, mixed: false });
};

/** visitorMixed reports whether the page in view holds another visitor's content. */
export const visitorMixed = (view) => pages.get(view)?.mixed === true;

/** visitorSent returns the tag a request of the page in view names, null for none. */
export const visitorSent = (view) => pages.get(view)?.sent ?? null;

/**
 * visitorNow returns the tag of the visitor the page in view is of by now,
 * whose is what was entered there: the one it took from an answer, else the
 * one it was rendered for; null for one that cannot be read, undefined for a
 * page with another visitor's content, of which nothing stays.
 */
export const visitorNow = (view) => (visitorMixed(view) ? undefined : visitorSent(view));

/**
 * visitorSame reports whether a page rendered for tag is of the visitor the
 * page in view is of by now: of the same person, whose session may have been
 * renewed since either was rendered, but where the page takes no tag any more:
 * it goes on sending the one it has. Never where the page holds another
 * visitor's content.
 */
export const visitorSame = (view, tag) => !visitorMixed(view) && (tag === visitorSent(view) || holds(pages.get(view), tag));

/**
 * visitorStays reports whether what the server rendered on the page in view,
 * the layouts and the kept elements, stays for a page rendered for tag: the
 * same visitor's (visitorSame). Not that of a page of no one that took a tag:
 * it shows what no one sees, also in what the frame digest leaves out (a
 * deferred or live shard).
 */
export const visitorStays = (view, tag) => {
  const { tags = [], sent } = pages.get(view) ?? {};
  return (tags[0] !== "" || sent === "") && visitorSame(view, tag);
};

/**
 * visitorAnswered takes the tag that response, the answer to a request of the
 * page in view sent with the tag asked, gives. Of two requests in flight the
 * answer that arrives last counts, whichever was sent first: the browser
 * stores the cookies of answers in that order, so its session is the last
 * one's. So asked may be any tag the page holds, not the last alone; but no
 * one's ("") only while the page is no one's: two sign-ins may be two people's.
 * A tag asked that is none of the page on screen's is that of a page which
 * left: its answer gives nothing.
 *
 * content says that the answer brought another visitor's content, moved that
 * its request changed the session: without a tag given the page is locked.
 */
export const visitorAnswered = (view, asked, response, { content, moved }) => {
  asks.set(response, asked);
  const page = pages.get(view);
  const own = page?.tags.includes(asked) === true;
  if (own) {
    const given = response.headers.get(visitorHeader);
    if (given && page.takes && (asked !== "" || page.sent === "")) adopt(view, given);
    else if ((given || content || moved) && page.sent !== "") lock(view, asked, content);
  }
  const locks = own && content && visitorMixed(view);
  if (asked !== visitorSent(view) && !locks) outdated.add(response);
};

/**
 * visitorBrought says that the live connection that response, an answer marked
 * changed, opened brought content to the page in view: another visitor's,
 * unless a page of that one is on screen by now. It returns whether that
 * locked the page, which was not before.
 */
export const visitorBrought = (view, response) => {
  const asked = asks.get(response);
  const page = pages.get(view);
  if (asked === "" || page?.mixed || !page?.tags.includes(asked)) return false;
  lock(view, asked, true);
  return true;
};

/**
 * visitorRenewed takes the tag that response, the answer to the fetch of a
 * page for view, shown or not, a redirect and a refusal too, gives: when
 * middleware renewed the session on it, and the one renewed is that of a tag
 * the page holds: of two fetches in flight that both renewed it the last to
 * arrive counts, as for visitorAnswered. Such a request names no visitor the
 * server compares, so the answer says whose session it came with: that of
 * another visitor gives this page nothing.
 */
export const visitorRenewed = (view, response) => {
  const given = response.headers.get(visitorHeader);
  const page = pages.get(view);
  if (given && page?.takes && page.tags.includes(response.headers.get(fromHeader))) adopt(view, given);
};

/**
 * visitorOutdated reports whether response answers a request sent with a tag
 * the page no longer sends: its word on the visitor is not about the page as
 * it is now. Not one that brought another visitor's content to a locked page:
 * the page says why its acts fail.
 */
export const visitorOutdated = (response) => outdated.has(response);
