// One tab of the origin holds a lock, by the Web Locks API: the tab that
// leads (one live connection for all, one answer to a tab that asks).

import { followPageCache, reportTabs } from "./tabChannel.js";

const lockName = (name) => `templstack:${name}`;

/**
 * locksOf returns window's lock manager, or null where there is none: plain
 * HTTP outside localhost (the API needs a secure context), an old browser.
 */
const locksOf = (window) => {
  try {
    return window.navigator.locks ?? null;
  } catch {
    return null;
  }
};

/**
 * everyTabLeads is the rule where no lock can be had (no lock manager, or
 * one that refuses, in an opaque origin): every tab leads, so each does the
 * work for itself, as it would without other tabs. lead makes this one
 * lead, in a later task, as a lock is granted: a page that asks while it is
 * bound, which is one task, starts from false with its Effects, and they run
 * when the lead comes, with locks or without. error is the refusal,
 * undefined without a lock manager.
 */
const everyTabLeads = (window, lead, error) => {
  const why = error === undefined ? "navigator.locks is not available here (it needs HTTPS or localhost)" : "the browser refused a lock (a sandboxed frame has none)";
  reportTabs(window, `${why}: every tab leads`, error);
  setTimeout(lead, 0);
};

/**
 * leadTab asks for the lock name, so that one tab of the origin leads at a
 * time, and returns { leads, release }: leads() reports whether this tab
 * does, release() gives the lead up, or the wait for it, for good.
 *
 * onChange(true) runs when this tab begins to lead and onChange(false) when
 * it stops: released, hidden, or its lock stolen by another script (this
 * module never steals; it asks again, behind the tabs that wait).
 * onChange(true) runs in a later task than the call of leadTab, also where
 * no lock can be had, and not once the lead, or the wait for it, was given up.
 *
 * A hidden page gives the lead up, and its place in the queue: a held lock
 * can keep a browser from caching the page (not Chrome 159, in a test), and
 * a cached page must not lead.
 * Shown again from the back-forward cache it asks again.
 *
 * Known limit: a background tab the browser froze may keep its lock, and
 * then leads without running; a tab that waits for the leader's answer
 * needs a timeout.
 */
export const leadTab = (window, name, onChange) => {
  let leading = false;
  let asked = null; // the request that waits or holds: { giveUp }

  const change = (next) => {
    if (leading === next) return;
    leading = next;
    try {
      onChange(next);
    } catch (error) {
      // Thrown on, it would end the lock's request as a theft does.
      console.error("templstack: tabs: a change of the leading tab failed", error);
    }
  };

  const ask = () => {
    const locks = locksOf(window);
    const waiting = new AbortController();
    const held = Promise.withResolvers();
    const mine = {
      giveUp: () => {
        waiting.abort(); // while it waits
        held.resolve(); // once it is granted
      },
    };
    asked = mine;
    const leadAlone = () => {
      if (asked === mine) change(true); // else given up meanwhile
    };
    if (locks === null) {
      everyTabLeads(window, leadAlone);
      return;
    }
    const granted = () => {
      if (asked !== mine) return undefined; // given up as it was granted
      change(true);
      return held.promise;
    };
    locks.request(lockName(name), { signal: waiting.signal }, granted).catch((error) => {
      if (asked !== mine) return; // given up
      if (error?.name !== "AbortError") {
        everyTabLeads(window, leadAlone, error);
        return;
      }
      change(false); // stolen, also before granted ran, which then does nothing
      if (asked === mine) ask();
    });
  };

  const giveUp = () => {
    const mine = asked;
    asked = null;
    mine?.giveUp();
    change(false);
  };

  const stop = followPageCache(window, {
    hide: giveUp,
    restore: () => {
      if (asked === null) ask();
    },
  });
  ask();
  return {
    leads: () => leading,
    release: () => {
      stop();
      giveUp();
    },
  };
};
