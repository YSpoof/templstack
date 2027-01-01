// Direct uploads (direct-uploads): at a submit in place of a form whose
// marker names stored file fields, the runtime uploads each chosen file
// straight to storage, through the form's hooks (the server's
// ui/formdirecthooks.go) and the URLs they give, then submits the form with
// a stored token per file. The limits are pinned in
// browser/testdata/direct.json.

import { answerOf } from "./formExchange.js";
import { keepaliveTake } from "./procedure.js";
import { cappedLimit, limitTimer, noTimeLimit, timeLimit } from "./policy.js";
import { reading } from "./stale.js";

/**
 * directLimits are the runtime's limits of direct uploads; the tests
 * shorten the waits.
 */
export const directLimits = {
  inFlight: 4, // parts uploading at once, across the files
  waits: [1000, 2000, 4000], // ms before each try again of a part
  stallMs: 60000, // a try without upload progress this long fails
  signBatch: 32, // parts asked of sign at once
  signBelow: 4, // URLs left that make the runtime ask more
  reuseMarginMs: 600000, // a stored token expiring sooner is not reused
  keepaliveBytes: 65536,
};

/**
 * uploadFailed is the field error of a file that could not be uploaded
 * when its begin answered none (ui.ProblemText words it).
 */
export const uploadFailed = "could not be uploaded";

/**
 * fileNameBytes bounds a file's name, as the server's begin checks it.
 */
const fileNameBytes = 255;

/**
 * malformed is the error of an answer of a hook the runtime cannot read.
 */
const malformed = () => Object.assign(new Error("malformed response"), { short: "malformed response" });

/**
 * unanswered is the error of a hook request of word that got no answer:
 * cause, a network failure, ended it or the body of its answer.
 */
const unanswered = (word, cause) => Object.assign(new Error(`upload hook ${word}: network`), { short: "network", unanswered: true, cause });

/**
 * redirected is the error of a hook answered with a redirect, an answer no
 * hook gives (an authentication proxy's, say): the submission fails as for
 * a refused redirect (form.js).
 */
const redirected = (word) => Object.assign(new Error(`upload hook ${word}: redirect refused`), { short: "redirect refused", status: 0 });

/**
 * failedFor is the error that ends the uploads with the field error of
 * errors.
 */
const failedFor = (errors, cause) => Object.assign(new Error("upload failed", { cause }), { errors });

/**
 * directEntries returns the entries of data, a form's FormData, for a
 * direct submission, or null when a chosen file's name is longer than the
 * server takes.
 */
export const directEntries = (data, fields) => {
  const entries = [...data];
  const tooLong = entries.some(
    ([name, value]) => fields.includes(name) && typeof value !== "string" && new TextEncoder().encode(value.name).length > fileNameBytes,
  );
  return tooLong ? null : entries;
};

const isCount = (n) => Number.isSafeInteger(n) && n >= 0;
const isStrings = (v) => Array.isArray(v) && v.every((s) => typeof s === "string");

/**
 * isBegun reports whether a is a begin hook's answer.
 */
const isBegun = (a) =>
  typeof a.token === "string" &&
  isCount(a.partSize) &&
  isCount(a.parts) &&
  a.parts > 0 &&
  isStrings(a.urls) &&
  a.urls.length <= a.parts &&
  a.header !== null &&
  typeof a.header === "object" &&
  isStrings(Object.values(a.header)) &&
  typeof a.collect === "string" &&
  typeof a.signs === "boolean" &&
  (a.signs || a.urls.length === a.parts);

/**
 * retried lists the statuses after which a part is tried again.
 */
const retried = (status) => status >= 500 || status === 408 || status === 429;

/**
 * wait resolves after ms, or rejects with the signal's reason when it
 * aborts first.
 */
const wait = (ms, signal) => {
  const { promise, resolve, reject } = Promise.withResolvers();
  if (signal.aborted) {
    reject(signal.reason);
    return promise;
  }
  const stop = () => {
    clearTimeout(timer);
    reject(signal.reason);
  };
  const timer = setTimeout(() => {
    signal.removeEventListener("abort", stop);
    resolve();
  }, ms);
  signal.addEventListener("abort", stop, { once: true });
  return promise;
};

/**
 * uploadDirect uploads the chosen files among entries ([name, value] of a
 * form's data) of the stored file fields fields, and resolves to { entries,
 * forget }, the entries with each file replaced by its stored token and the
 * function that drops those tokens once the submission succeeded, or to
 * { errors } for field errors that end the submission: a hook's 422, or
 * for a file that could not be uploaded, a hook without an answer included,
 * the text its begin answered, uploadFailed without one. url is the form's
 * address, hookLimit the wait for each hook's answer (ui.DirectUpload's
 * HookLimit, policy.js wordLimit), texts the application's words for a
 * file not uploaded by field, which the page's table carried
 * (signalTable.js uploadTexts) and begin's answer replaces, ctx.fetch sends the hook requests and
 * ctx.loadFetch the parts, a hook's non-200 answer is read as a
 * submission's (formExchange.js answerOf), state keeps the stored tokens of
 * the page's form (reused after a failed submission), onProgress(sent,
 * total) follows the bytes.
 * Aborting controller stops everything, and the uploads begun and not
 * completed are aborted at the server, as when the page is hidden. Any
 * other failure rejects, its short reason for failed().
 */
export const uploadDirect = async ({ entries, fields, url, hookLimit = timeLimit, texts, ctx, state, controller, onProgress }) => {
  state.stored ??= new WeakMap(); // File -> Map(field -> { stored, expires })
  const run = new AbortController(); // stops every request and wait
  const { signal } = run;
  const stop = () => run.abort(controller.signal.reason);
  controller.signal.addEventListener("abort", stop, { once: true });
  const view = ctx.view;
  const hidden = () => controller.abort();
  view?.addEventListener("pagehide", hidden);
  const hookUrl = (word) => {
    const u = new URL(url);
    u.searchParams.set("_upload", word);
    return u.href;
  };
  /**
   * hook sends a hook request and reads its answer: a 200's object, else
   * as answerOf does, within the runtime's time limit: past it the request
   * is aborted and fails "timeout". A request without an answer, past its
   * limit or failed at the network, its answer's body included, rejects
   * with unanswered set; a redirect is an answer (redirected). keepalive
   * is set for the abort that outlives the uploads, without their signal
   * and without a limit, whose answer, a redirect included, nobody reads.
   */
  const hook = async (word, body, keepalive = null) => {
    const lasting = keepalive !== null;
    if (!lasting) signal.throwIfAborted();
    const timed = new AbortController();
    const both = AbortSignal.any([signal, timed.signal]); // the uploads' end, or the limit
    const timer = limitTimer({ signal: both, abort: () => timed.abort() }, lasting ? noTimeLimit : hookLimit);
    try {
      const response = await timer.bound(
        (lasting ? reading(ctx.fetch) : ctx.fetch)(hookUrl(word), {
          method: "POST",
          headers: { "Content-Type": "application/json", "X-Templstack-Request": "1" },
          body: JSON.stringify(body),
          mode: "same-origin",
          credentials: "same-origin",
          ...(lasting ? { keepalive, redirect: "error" } : { signal: both, redirect: "manual" }),
        }),
      ).catch((error) => {
        if (signal.aborted || timer.fired()) throw error;
        throw unanswered(word, error);
      });
      if (response.type === "opaqueredirect") throw redirected(word);
      if (response.status !== 200) return await timer.bound(answerOf(response));
      let answer;
      try {
        answer = await timer.bound(response.json());
      } catch (error) {
        if (error?.short === "timeout" || signal.aborted) throw error;
        throw error instanceof SyntaxError ? malformed() : unanswered(word, error);
      }
      if (answer === null || typeof answer !== "object") throw malformed();
      return answer;
    } catch (error) {
      throw timer.fired() ? Object.assign(new Error(`upload hook ${word}: no answer within ${cappedLimit(hookLimit)} ms`), { short: "timeout", unanswered: true, cause: error }) : error;
    } finally {
      timer.clear();
    }
  };
  const files = []; // the files to upload, in form order
  const tokens = new Map(); // entry index -> stored token
  let total = 0;
  let done = 0; // bytes of reused files and finished parts
  const loading = new Map(); // part key -> bytes sent so far
  const report = () => onProgress(done + [...loading.values()].reduce((a, b) => a + b, 0), total);
  const now = Date.now();
  for (const [i, [field, value]] of entries.entries()) {
    if (!fields.includes(field) || typeof value === "string") continue;
    if (value.name === "") {
      tokens.set(i, "");
      continue;
    }
    total += value.size;
    const kept = state.stored.get(value)?.get(field);
    if (kept !== undefined && kept.expires * 1000 - now > directLimits.reuseMarginMs) {
      tokens.set(i, kept.stored);
      done += value.size;
      continue;
    }
    files.push({ i, field, file: value, urls: [], tags: [], left: 0, signing: null, lapsed: null, completed: false, failed: texts?.get(field) ?? uploadFailed });
  }
  report();
  const fail = (errors, cause) => {
    throw failedFor(errors, cause);
  };
  /**
   * fileHook sends a hook request about f: a 400, or no answer, ends the
   * uploads with f's field error, a 422 with its errors (sign's with f's
   * field error).
   */
  const fileHook = async (f, word, body) => {
    const answer = await hook(word, body).catch((error) => {
      if (error?.status === 400 || error?.unanswered) fail({ [f.field]: f.failed }, error);
      throw error;
    });
    if (answer.errors !== undefined) fail(word === "sign" ? { [f.field]: f.failed } : answer.errors);
    return answer;
  };
  /**
   * sign asks URLs for the next parts of f, which come in order: the
   * parts after f.urls, one request at a time per file. A sign past its
   * time limit is never sent again: f keeps its rejection for every later
   * call (a read-ahead's included).
   */
  const sign = (f) => {
    if (f.lapsed !== null) return Promise.reject(f.lapsed);
    if (f.signing === null && f.urls.length < f.parts) {
      const first = f.urls.length + 1;
      const parts = Array.from({ length: Math.min(directLimits.signBatch, f.parts - first + 1) }, (_, j) => first + j);
      f.signing = signParts(f, parts)
        .catch((error) => {
          if (error?.cause?.short === "timeout") f.lapsed = error;
          throw error;
        })
        .finally(() => {
          f.signing = null;
        });
    }
    return f.signing ?? Promise.resolve();
  };
  const signParts = async (f, parts) => {
    const answer = await fileHook(f, "sign", { token: f.token, parts });
    if (!isStrings(answer.urls) || answer.urls.length !== parts.length) throw malformed();
    parts.forEach((n, j) => {
      f.urls[n - 1] = answer.urls[j];
    });
  };
  /**
   * tryPart sends part n of f, the bytes from start to end, once and
   * returns its answer, or null for a network error or a stall; an answer
   * reached by a redirect fails the part for good.
   */
  const tryPart = async (f, n, start, end) => {
    signal.throwIfAborted();
    const key = `${f.i}:${n}`;
    const part = new AbortController();
    const stalled = () => part.abort();
    let timer = setTimeout(stalled, cappedLimit(directLimits.stallMs));
    const stopPart = () => part.abort(signal.reason);
    signal.addEventListener("abort", stopPart, { once: true });
    try {
      // Not ctx.fetch, which forgets navigation's fetched pages: a part
      // changes nothing the server renders.
      return await ctx.loadFetch(f.urls[n - 1], {
        method: "PUT",
        headers: f.header,
        body: f.file.slice(start, end),
        signal: part.signal,
        onProgress: (sent) => {
          clearTimeout(timer);
          timer = setTimeout(stalled, cappedLimit(directLimits.stallMs));
          loading.set(key, sent);
          report();
        },
      });
    } catch (error) {
      if (signal.aborted) throw error;
      // An answer reached by a redirect is not the store's: no try again.
      if (error?.redirected) fail({ [f.field]: f.failed });
      return null;
    } finally {
      clearTimeout(timer);
      signal.removeEventListener("abort", stopPart);
      loading.delete(key);
    }
  };
  /**
   * putPart uploads part n of f, trying again as directLimits says, and
   * keeps its collected header.
   */
  const putPart = async (f, n) => {
    const start = (n - 1) * f.partSize;
    const end = f.partSize > 0 ? Math.min(n * f.partSize, f.file.size) : f.file.size;
    let tries = 0;
    let resigned = false;
    for (;;) {
      if (f.signs && f.urls.length - n < directLimits.signBelow) sign(f).catch(() => {});
      while (f.urls[n - 1] === undefined) await sign(f);
      const response = await tryPart(f, n, start, end);
      if (response?.ok) done += end - start;
      report(); // a retried part starts its count again
      if (response?.ok) {
        const tag = f.collect === "" ? "" : response.headers.get(f.collect);
        if (tag === null) {
          console.error(`templstack: the answer to part ${n} of ${f.file.name} has no ${f.collect} header: the storage's CORS configuration must expose it (ExposeHeaders: ${f.collect})`);
          fail({ [f.field]: f.failed });
        }
        f.tags[n - 1] = tag;
        return;
      }
      if (response?.status === 403 && f.signs && !resigned) {
        resigned = true;
        await signParts(f, [n]);
        continue;
      }
      if ((response !== null && !retried(response.status)) || tries >= directLimits.waits.length) fail({ [f.field]: f.failed });
      await wait(directLimits.waits[tries++], signal);
    }
  };
  const complete = async (f) => {
    const answer = await fileHook(f, "complete", f.collect === "" ? { token: f.token } : { token: f.token, tags: f.tags });
    if (typeof answer.stored !== "string" || !isCount(answer.expires)) throw malformed();
    f.completed = true;
    tokens.set(f.i, answer.stored);
    if (!state.stored.has(f.file)) state.stored.set(f.file, new Map());
    state.stored.get(f.file).set(f.field, { stored: answer.stored, expires: answer.expires });
  };
  try {
    for (const f of files) {
      const answer = await fileHook(f, "begin", { field: f.field, name: f.file.name, type: f.file.type, size: f.file.size });
      if (!isBegun(answer)) throw malformed();
      Object.assign(f, { token: answer.token, partSize: answer.partSize, parts: answer.parts, header: answer.header, collect: answer.collect, signs: answer.signs, left: answer.parts });
      if (typeof answer.failed === "string" && answer.failed !== "") f.failed = answer.failed;
      f.urls = answer.urls.slice();
    }
    const queue = files.flatMap((f) => Array.from({ length: f.parts }, (_, n) => [f, n + 1]));
    const worker = async () => {
      while (queue.length > 0) {
        const [f, n] = queue.shift();
        await putPart(f, n);
        if (--f.left === 0) await complete(f);
      }
    };
    await Promise.all(Array.from({ length: directLimits.inFlight }, worker));
  } catch (error) {
    run.abort(error);
    const begun = files.filter((f) => f.token !== undefined && !f.completed).map((f) => f.token);
    if (begun.length > 0) {
      // With keepalive when it fits directLimits and the runtime's budget
      // (procedure.js keepaliveTake).
      const body = { tokens: begun };
      const text = JSON.stringify(body);
      const release = new TextEncoder().encode(text).length <= directLimits.keepaliveBytes ? keepaliveTake(text) : null;
      hook("abort", body, release !== null)
        .catch(() => {})
        .finally(() => release?.());
    }
    if (error?.errors !== undefined && !controller.signal.aborted) return { errors: error.errors };
    throw controller.signal.aborted ? controller.signal.reason : error;
  } finally {
    controller.signal.removeEventListener("abort", stop);
    view?.removeEventListener("pagehide", hidden);
  }
  const forget = () => {
    for (const [field, value] of entries) {
      if (fields.includes(field) && typeof value !== "string") state.stored.get(value)?.delete(field);
    }
  };
  return { entries: entries.map(([name, value], i) => [name, tokens.has(i) ? tokens.get(i) : value]), forget };
};
