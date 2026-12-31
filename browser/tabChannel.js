// Messages between the open tabs of the origin, over BroadcastChannel, and
// what the modules that work across tabs share: how they follow the
// back-forward cache, and what development mode says once.
//
// A page in the back-forward cache gets no message, and none waits for it.
// Browsers differ on a cached page with an open channel: some do not cache
// it, some drop it from the cache when a message arrives for it (Chrome 159
// did, in a test). So a page closes its channel when it is hidden and opens
// it again when it is shown from the cache; what the others sent meanwhile
// is lost, so it asks them again.

import { readDev } from "./ownScript.js";
import { reportOnce } from "./urlState.js";

/** format is the version of the messages: a tab of another build may send another. */
const format = 1;

/** reported holds, per window, the problems reported once. */
const reported = new WeakMap();

/**
 * reportTabs reports what, a problem of the work across tabs, once per
 * window and in development mode only: the page works, in this tab alone.
 */
export const reportTabs = (window, what, error) => {
  if (!window.document || readDev(window.document) === null) return;
  if (!reported.has(window)) reported.set(window, new Set());
  reportOnce(reported.get(window), `tabs: ${what}`, error);
};

/**
 * followPageCache calls hide when window's page is hidden, for good or into
 * the back-forward cache, and restore when it is shown again from the
 * cache. It returns what stops that.
 */
export const followPageCache = (window, { hide, restore }) => {
  const shown = (e) => {
    if (e.persisted) restore();
  };
  window.addEventListener?.("pagehide", hide);
  window.addEventListener?.("pageshow", shown);
  return () => {
    window.removeEventListener?.("pagehide", hide);
    window.removeEventListener?.("pageshow", shown);
  };
};

/**
 * connect returns an open BroadcastChannel of name whose well-formed
 * messages go to onMessage, or null where the browser has none or refuses
 * it (an opaque origin).
 */
const connect = (window, name, onMessage) => {
  try {
    if (window.BroadcastChannel === undefined) {
      reportTabs(window, "this browser has no BroadcastChannel: what the tabs would share stays in this tab");
      return null;
    }
    const channel = new window.BroadcastChannel(`templstack:${name}`);
    channel.addEventListener("message", ({ data }) => {
      if (Array.isArray(data) && data.length === 3 && data[0] === format && typeof data[1] === "string") onMessage(data[1], data[2]);
    });
    return channel;
  } catch (error) {
    reportTabs(window, "the browser refused a BroadcastChannel: what the tabs would share stays in this tab", error);
    return null;
  }
};

/**
 * openTabChannel opens the channel name between the tabs of the origin and
 * returns { post, close }.
 *
 * One channel per name and window: a second one would hear the first.
 *
 * post(kind, payload) sends to the other tabs, never back to itself, and
 * reports whether it was sent: false without a BroadcastChannel, while the
 * page is hidden, after close, and for a payload that cannot be cloned.
 *
 * onMessage(kind, payload) gets what the others sent, in no order to rely
 * on. Any script of the origin and a tab of another build can send here:
 * what is not a message of this format is dropped, and payload is as
 * untrusted as a stored value, so the caller checks it, and ignores a kind
 * it does not know.
 *
 * onRestore() runs when the page is shown again from the back-forward cache
 * and the channel is open again: the caller asks the other tabs for what it
 * missed. Without a BroadcastChannel, or when it cannot open again, neither
 * is called.
 */
export const openTabChannel = (window, name, { onMessage, onRestore }) => {
  let channel = connect(window, name, onMessage);
  if (channel === null) return { post: () => false, close: () => {} };
  const hide = () => {
    channel?.close();
    channel = null;
  };
  const stop = followPageCache(window, {
    hide,
    restore: () => {
      channel ??= connect(window, name, onMessage);
      if (channel !== null) onRestore();
    },
  });
  return {
    post: (kind, payload) => {
      if (channel === null) return false;
      try {
        channel.postMessage([format, kind, payload]);
        return true;
      } catch {
        return false; // The payload cannot be cloned.
      }
    },
    close: () => {
      stop();
      hide();
    },
  };
};
