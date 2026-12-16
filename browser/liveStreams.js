// Restarting streams on the live connection (add-server-events): an attempt
// of a stream declared with ui.Restart sends its stream request with
// X-Templstack-Attach, and its frames arrive on the page's live connection,
// routed by the stream's id (live.js): ["attach", ID, TYPE] once, then
// ["value", ID, VALUE] without the type, then ["end", ID] or ["fail", ID].
// The server's side: ui/streamattach.go.

import { liveStreams } from "./live.js";
import { failure, post, redirectOf } from "./procedure.js";
import { staleAnswer, staleText } from "./stale.js";
import { streamRequest } from "./stream.js";
import { check, decodeValue, parseValueType } from "./wire.js";

const streamPath = "/_templstack/stream/";
const attachHeader = "X-Templstack-Attach";

/**
 * attachedRequest reads a restarting stream over the page's live
 * connection, with the contract of streamRequest (browser/stream.js): it
 * attaches with the stream request plus X-Templstack-Attach, then hands
 * each value of the connection's frames for its id to fn, in order, until
 * ["end", ID]. It resolves { value: undefined, events: [] } or { redirect,
 * events: [] }, and rejects with a failure; a connection that ends rejects
 * with a failure marked planned (reconnect, hidden: restart at once,
 * quietly), serverEnded (shutdown) or plain (lost: "the stream was cut
 * off"). It reads the stream directly when doc has no window, when the
 * connection cannot open (a loss or a full server it waits after, a
 * refusal), when the attach is answered full, or stale twice (the first
 * stale makes the connection again). A stream reading directly no longer
 * wants the connection.
 */
export const attachedRequest = async (fetch, name, body, signal, fn, halted, opened, doc) => {
  const live = doc === null ? null : liveStreams(doc);
  const direct = () => streamRequest(fetch, name, body, signal, fn, halted, opened);
  if (live === null) return direct();
  const release = live.want(fetch);
  try {
    for (let stale = 0; ; ) {
      const conn = await live.opened(signal);
      if (conn === null) break;
      const answer = await attach(conn, fetch, name, body, signal, fn, halted, opened);
      if (answer === "stale" && stale++ === 0) {
        live.remake();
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
 * an attach the server refused.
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
  let refused = false; // answered without the stream: nothing to stop there
  try {
    let response;
    try {
      response = await post(fetch, streamPath + encodeURIComponent(name), JSON.stringify(body), signal, false, { [attachHeader]: `${conn.id}.${id}` });
    } catch (error) {
      throw failure(name, "network error", "network", error);
    }
    const { status } = response;
    refused = status !== 200;
    const state = response.headers.get(attachHeader);
    if (status === 409 && (state === "stale" || state === "full")) return state;
    if (status !== 200 && status !== 204) throw failure(name, `status ${status}`, staleAnswer(response) ? staleText : `status ${status}`, undefined, status);
    const to = redirectOf(response);
    if (to !== null) return { redirect: to, events: [] };
    if (status !== 200 || state !== "attached") throw failure(name, `status ${status} without the attach`, "malformed stream", undefined, status);
    route.opened();
    // A failure once attached came with the attach answer's status, as a
    // direct stream's with its answer's.
    await route.done.catch((error) => {
      throw error?.short === undefined ? error : Object.assign(error, { status });
    });
    return { value: undefined, events: [], flash: null };
  } catch (error) {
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
      return Object.assign(failure(name, "the server shut down", "stream failed"), { serverEnded: true });
    case "lost":
      return failure(name, "the stream was cut off", "stream failed");
    default: // reconnect, hidden, refused: the connection's planned end
      return Object.assign(failure(name, "the live connection ended", "stream failed"), { planned: true });
  }
};

/**
 * streamRoute returns the route of the frames of one attached stream:
 * frame(kind, fields) takes a frame of its id, which a malformed one
 * throws for (the connection ends as lost); ended(cause) takes the end of
 * the connection; stop(error) ends it at once. done settles after the
 * values before the end were handed to fn, one at a time and in order;
 * opened() calls opened once, at the answer or the attach frame; over()
 * reports whether the stream ended on the server or with its connection.
 */
const streamRoute = (name, fn, halted, opened) => {
  const { promise: done, resolve, reject } = Promise.withResolvers();
  let type = null;
  let started = false;
  let settled = false;
  let over = false;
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
    stop: settle,
    ended: (cause) => {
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
          then(() => settle(kind === "end" ? null : failure(name, "the stream failed", "stream failed")));
      }
    },
  };
};
