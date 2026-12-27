// Streams (add-streams): a server function that sends several values over
// one call. The answer is newline-delimited JSON, one frame per line:
// ["value", TYPE, VALUE] per value, ["ping"] on an idle stream (skipped),
// then ["end"], ["fail"] or ["shutdown"] (the server shut down). The server's
// side: ui/streamserve.go. browser/testdata/procedures.json pins the frame
// limit (streamLimits.frameBytes) and the frames (streamFrames) for both
// sides.

import { failure, post, redirectOf } from "./procedure.js";
import { mediaType } from "./shardRequest.js";
import { check, decodeValue, parseValueType } from "./wireValues.js";
import { refusalText } from "./stale.js";

export const streamLimits = { frameBytes: 1 << 20 };
export const streamFrames = ["value", "ping", "end", "fail", "shutdown"];

const streamPath = "/_templstack/stream/";

const utf8 = new TextEncoder();

/**
 * streamPost sends the request of the stream name with the encoded
 * arguments body, and headers (an attach's, liveStreams.js), and resolves
 * to its answer; without one it rejects with the network failure.
 */
export const streamPost = async (fetch, name, body, signal, headers) => {
  try {
    return await post(fetch, streamPath + encodeURIComponent(name), JSON.stringify(body), signal, false, headers);
  } catch (error) {
    throw failure(name, "network error", "network", error);
  }
};

/**
 * streamRedirect returns the answer of a stream request whose response
 * redirects, { redirect, events: [] }, or null; a response that is neither
 * 200 nor 204 throws its failure.
 */
export const streamRedirect = (name, response) => {
  const { status } = response;
  if (status !== 200 && status !== 204) throw failure(name, `status ${status}`, refusalText(response), undefined, status);
  const to = redirectOf(response);
  return to === null ? null : { redirect: to, events: [] };
};

/**
 * streamRead awaits reading, the read of a stream's values, and resolves to
 * the stream's answer; a failure while reading came with the answer's
 * status.
 */
export const streamRead = async (reading, status) => {
  await reading.catch((error) => {
    throw error?.short === undefined ? error : Object.assign(error, { status });
  });
  return { value: undefined, events: [], flash: null };
};

/**
 * streamRequest reads the stream name with the encoded arguments body and
 * calls fn with each value, in order. It resolves to { value: undefined,
 * events: [] } after the last frame, or { redirect, events: [] } for the
 * redirect answer; it rejects with a failure (short: what Failed() shows),
 * with fn's own error, or with the error halted() gives when the call is no
 * longer wanted. opened() is called once the answer is a stream, before its
 * first frame is read.
 */
export const streamRequest = async (fetch, name, body, signal, fn, halted, opened = () => {}) => {
  const response = await streamPost(fetch, name, body, signal);
  const { status } = response;
  const redirect = streamRedirect(name, response);
  if (redirect !== null) return redirect;
  const framed = status === 200 && mediaType(response) === "application/x-ndjson" && response.body;
  if (!framed) throw failure(name, `status ${status} without frames`, "malformed stream", undefined, status);
  opened();
  return streamRead(readFrames(response.body.getReader(), name, fn, halted), status);
};

const malformed = (name, reason, cause) => failure(name, `malformed stream: ${reason}`, "malformed stream", cause);

/**
 * The failures a stream ends with, read directly or over the live
 * connection (liveStreams.js): its function failed (a ["fail"] frame); its
 * answer or its connection was cut; the server shut down (a ["shutdown"]
 * frame), which is a failure for a stream that does not restart, and marked
 * serverEnded for one that does: it starts again quietly (streamRestart.js).
 */
export const streamFailed = (name) => failure(name, "the stream failed", "stream failed");
export const streamCut = (name, cause) => failure(name, "the stream was cut off", "stream failed", cause);
export const serverShutDown = (name) => Object.assign(failure(name, "the server shut down", "stream failed"), { serverEnded: true });

/**
 * frameOf parses one line, which must be a frame; type is the TYPE text of
 * the stream's values, null before the first. It returns { kind, type,
 * value }.
 */
const frameOf = (name, line, type) => {
  try {
    const frame = JSON.parse(line);
    check(Array.isArray(frame), "a frame is an array");
    if (frame[0] !== "value") {
      check(streamFrames.includes(frame[0]), "unknown frame");
      check(frame.length === 1, `${frame[0]} frame with more`);
      return { kind: frame[0] };
    }
    check(frame.length === 3 && typeof frame[1] === "string", "unknown frame");
    check(type === null || frame[1] === type, "a value of another type");
    return { kind: "value", type: frame[1], value: decodeValue(parseValueType(frame[1]), frame[2]) };
  } catch (error) {
    throw malformed(name, error.message, error);
  }
};

/**
 * readFrames reads the frames from reader, one chunk at a time: the next
 * chunk is read only after fn returned for every value before it, so a
 * slow function slows the stream (back-pressure). A line over the frame
 * limit is never buffered. The reader is cancelled on any way out but the
 * last frame.
 */
const readFrames = async (reader, name, fn, halted) => {
  const decoder = new TextDecoder("utf-8", { fatal: true });
  let buffered = "";
  let type = null;
  let ended = false;
  let received = false; // bytes of the body arrived
  try {
    for (;;) {
      let chunk;
      try {
        chunk = await reader.read();
      } catch (error) {
        // A connection dropped in the middle of the body cuts the stream.
        if (received) throw streamCut(name, error);
        throw failure(name, "network error", "network", error);
      }
      if (chunk.done) break;
      received ||= chunk.value.length > 0;
      try {
        buffered += decoder.decode(chunk.value, { stream: true });
      } catch (error) {
        throw malformed(name, "not UTF-8", error);
      }
      for (let newline = buffered.indexOf("\n"); newline >= 0; newline = buffered.indexOf("\n")) {
        const line = buffered.slice(0, newline);
        buffered = buffered.slice(newline + 1);
        if (ended) throw malformed(name, "data after the last frame");
        if (utf8.encode(line).length + 1 > streamLimits.frameBytes) throw malformed(name, "a frame over the limit");
        const frame = frameOf(name, line, type);
        if (frame.kind === "fail") throw streamFailed(name);
        if (frame.kind === "shutdown") throw serverShutDown(name);
        if (frame.kind === "ping") continue;
        if (frame.kind === "end") {
          ended = true;
          continue;
        }
        type = frame.type;
        // Checked before the function too: a chunk that arrived may still be
        // read after the stream was replaced or released.
        let stop = halted();
        if (stop) throw stop;
        const result = fn(frame.value);
        if (typeof result?.then === "function") await result;
        stop = halted();
        if (stop) throw stop;
      }
      // UTF-16 units never outnumber UTF-8 bytes: a longer rest is over the
      // limit already.
      if (buffered.length + 1 > streamLimits.frameBytes) throw malformed(name, "a frame over the limit");
    }
    try {
      buffered += decoder.decode();
    } catch (error) {
      throw malformed(name, "not UTF-8", error);
    }
    if (!ended || buffered !== "") throw streamCut(name);
  } catch (error) {
    reader.cancel().catch(() => {});
    throw error;
  }
};
