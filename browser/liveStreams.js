// Restarting streams on the live connection (add-server-events): an attempt
// of a stream declared with ui.Restart sends its stream request with
// X-Templstack-Attach, and its frames arrive on the page's live connection,
// routed by the stream's id (live.js): ["attach", ID, TYPE] once, then
// ["value", ID, VALUE] without the type, then ["end", ID] or ["fail", ID].
// The server's side: ui/streamattach.go.

import { liveStreams } from "./live.js";
import { failure } from "./procedure.js";
import { askedBy, led, sessionChanged } from "./stale.js";
import { serverShutDown, streamCut, streamFailed, streamPost, streamRead, streamRedirect, streamRequest } from "./stream.js";
import { check, decodeValue, parseValueType } from "./wireValues.js";

const attachHeader = "X-Templstack-Attach";

/**
 * attachedRequest reads a restarting stream over the page's live
 * connection, with the contract of streamRequest (browser/stream.js): it
 * attaches with the stream request plus X-Templstack-Attach, then hands
 * each value of the connection's frames for its id to fn, in order, until
 * ["end", ID]. It resolves { value: undefined, events: [] } or { redirect,
 * events: [] }, and rejects with a failure; a connection that ends rejects
 * with a failure marked planned (reconnect, hidden: restart at once,
 * quietly; byNews too when a reconnect followed the attach's own answer
 * that told of a session change), serverEnded (shutdown) or plain (lost:
 * "the stream was cut off"). It reads the stream directly when doc has no window, when the
 * connection cannot open (a loss or a full server it waits after, a
 * refusal), when the attach is answered full, or stale twice (the first
 * stale makes the connection again). A stream reading directly no longer
 * wants the connection. causeNow() is the cause of a request sent now
 * (streamRestart.js).
 */
export const attachedRequest = async (fetch, name, body, signal, fn, halted, opened, doc, causeNow = () => led) => {
  const live = doc === null ? null : liveStreams(doc);
  const send = (url, init) => askedBy(fetch, causeNow())(url, init);
  const direct = () => streamRequest(send, name, body, signal, fn, halted, opened);
  if (live === null) return direct();
  const release = live.want(fetch);
  try {
    for (let stale = 0; ; ) {
      const conn = await live.opened(signal);
      if (conn === null) break;
      const answer = await attach(conn, send, name, body, signal, fn, halted, opened);
      if (answer === "stale" && stale++ === 0) {
        live.remake(causeNow());
        continue;
      }
      if (answer === "stale" || answer === "full") break;
      return answer;
    }
  } finally {
    release();
  }
  return direct();
};

/**
 * attach makes one attach of the stream name on conn and reads its frames:
 * it resolves to the answer of streamRequest, or to "stale" or "full" for
 * an attach the server refused. When another tab's news ended the connection
 * meanwhile, any failure has cutByNews (streamRestart.js), and a refusal
 * is the connection's planned end: the news makes it again.
 */
const attach = async (conn, fetch, name, body, signal, fn, halted, opened) => {
  const route = streamRoute(name, fn, halted, opened);
  const id = conn.attach(route);
  // Released or replaced: the server stops the stream, whether it began or
  // not; a detach of an id it does not hold changes nothing.
  const stopped = () => {
    conn.detach(id);
    route.stop(halted() ?? signal.reason);
  };
  signal.addEventListener("abort", stopped);
  let changed = false; // the answer told of a session change
  let refused = false; // answered without the stream: nothing to stop there
  try {
    const response = await streamPost(fetch, name, body, signal, { [attachHeader]: `${conn.id}.${id}` });
    const { status } = response;
    changed = sessionChanged(response);
    refused = status !== 200;
    const state = response.headers.get(attachHeader);
    if (status === 409 && (state === "stale" || state === "full")) {
      if (route.cutByNews() !== null) await route.done;
      return state;
    }
    const redirect = streamRedirect(name, response);
    if (redirect !== null) return redirect;
    if (status !== 200 || state !== "attached") throw failure(name, `status ${status} without the attach`, "malformed stream", undefined, status);
    route.opened();
    // The attach answer's status, as a direct stream's answer's.
    return await streamRead(route.done, status);
  } catch (error) {
    if (changed && error?.reconnect === true) error.byNews = true;
    if (route.cutByNews() !== null && error?.short !== undefined) error.cutByNews = route.cutByNews();
    // A stream that may run on the server, and did not end there, is
    // stopped there, once.
    if (!refused && !route.over() && !signal.aborted) conn.detach(id);
    throw error;
  } finally {
    signal.removeEventListener("abort", stopped);
    conn.forget(id);
  }
};

/**
 * endOf returns the failure of an attached stream whose connection ended
 * with cause.
 */
const endOf = (name, cause) => {
  switch (cause) {
    case "shutdown":
      return serverShutDown(name);
    case "lost":
      return streamCut(name);
    default: // reconnect, news, hidden, refused: the connection's planned end
      return Object.assign(failure(name, "the live connection ended", "stream failed"), { planned: true, reconnect: cause === "reconnect" || cause === "news" });
  }
};

/**
 * streamRoute returns the route of the frames of one attached stream:
 * frame(kind, fields) takes a frame of its id, which a malformed one
 * throws for (the connection ends as lost); ended(cause, stands) takes the end of
 * the connection; stop(error) ends it at once. done settles after the
 * values before the end were handed to fn, one at a time and in order;
 * opened() calls opened once, at the answer or the attach frame; over()
 * reports whether the stream ended on the server or with its connection;
 * cutByNews() is stands when another tab's news ended that before the stream
 * did, else null: whether no loss came since (live.js cut).
 */
const streamRoute = (name, fn, halted, opened) => {
  const { promise: done, resolve, reject } = Promise.withResolvers();
  let type = null;
  let started = false;
  let settled = false;
  let over = false;
  let cutByNews = null;
  let queue = Promise.resolve();
  const settle = (error) => {
    if (settled) return;
    settled = true;
    if (error === null) resolve();
    else reject(error);
  };
  // Each task after the ones before: a slow fn slows its own stream only.
  const then = (task) => {
    queue = queue.then(task).catch(settle);
  };
  const start = () => {
    if (started) return;
    started = true;
    opened();
  };
  done.catch(() => {}); // settled before anyone awaits it
  return {
    done,
    opened: start,
    over: () => over,
    cutByNews: () => cutByNews,
    stop: settle,
    ended: (cause, stands) => {
      if (cause === "news" && !over) cutByNews = stands;
      over = true;
      then(() => settle(endOf(name, cause)));
    },
    frame: (kind, fields) => {
      switch (kind) {
        case "attach":
          check(type === null && fields.length === 1 && typeof fields[0] === "string", "a malformed attach frame");
          type = parseValueType(fields[0]);
          start();
          return;
        case "value": {
          check(type !== null && fields.length === 1, "a value before its attach frame");
          const value = decodeValue(type, fields[0]);
          then(async () => {
            if (settled) return;
            let stop = halted();
            if (stop) throw stop;
            const result = fn(value);
            if (typeof result?.then === "function") await result;
            stop = halted();
            if (stop) throw stop;
          });
          return;
        }
        default: // end, fail
          check(fields.length === 0, `a malformed ${kind} frame`);
          over = true;
          then(() => settle(kind === "end" ? null : streamFailed(name)));
      }
    },
  };
};
