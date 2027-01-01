// Requests to the framework's endpoints and procedure calls: the POST every
// endpoint takes, the limits of a shard request, and the object translated
// code uses for a procedure, with the state its calls share on a page.

import { follow, refreshPage } from "./expr.js";
import { announceFailure, announceFlash, documentOf, emitOn, emittedEvents, flashOf } from "./appEvents.js";
import { countRequest, handOver } from "./busy.js";
import { callGate, cappedLimit, procedureEntry, withTimeLimit } from "./policy.js";
import { streamRequest } from "./stream.js";
import { attachedRequest } from "./liveStreams.js";
import { restarting } from "./streamRestart.js";
import { bookkeeping, computed, signal } from "./reactive.js";
import { runtimeState } from "./reactiveReads.js";
import { callBody, envelopeOf, refreshesPage, refreshNames, releaseRides, ridersText, rideShards, settleRides } from "./shardRefresh.js";
import { resourceStamp } from "./resource.js";
import { dropUnobserved, readsText, refreshResources, releaseReads, resourceHeader, rideResources, takeLive } from "./resourceRides.js";
import { askedBy, bindingBy, bindingCause, follows, notFollowed, reading, refusalText, unled } from "./stale.js";
import { check, decodeTyped, encodeArgument } from "./wireValues.js";
import { regionOwnerOf } from "./region.js";
import { continued } from "./writer.js";

/**
 * serverUrl returns the absolute URL of the framework's path on the origin
 * the runtime was loaded from. A path-only URL would resolve against the
 * document's base, which a base element that data put in the page can point
 * at another origin. This module sits next to runtime.js, so its URL has the
 * runtime's origin.
 */
export const serverUrl = (path) => new URL(path, import.meta.url).href;

/**
 * post sends a JSON text to the server, to path on the runtime's origin. The
 * header is what the server checks against cross-site requests: a form
 * cannot set it. A request that would leave the page's origin fails instead
 * of being sent. An HTTP redirect is an error: the endpoints never answer
 * with one, and following one would send the body somewhere else. Their
 * own redirect is the 204 answer that redirectOf reads.
 * keepalive asks the request to outlive the document (a lasting call);
 * headers are more headers (an attached stream's).
 */
export const post = (fetch, path, text, signal, keepalive = false, headers = {}) =>
  fetch(serverUrl(path), {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-Templstack-Request": "1", ...headers },
    mode: "same-origin",
    credentials: "same-origin",
    redirect: "error",
    body: text,
    signal,
    keepalive,
  });

/**
 * The limits the server puts on a shard request, which it refuses beyond
 * them: maxBody in ui/endpoint.go (1 << 20 bytes, 413), MaxScopedSignals in
 * internal/render/scope.go (signals in the scope, 400) and maxValueElements
 * in internal/render/values.go and validvalue.go (slice elements and struct
 * fields of one value, recursively, 400).
 */
export const shardLimits = { bytes: 1 << 20, signals: 4096, elements: 100_000 };

/**
 * elementCount counts a wire value's slice elements and struct fields,
 * recursively, as the server's budget does: each element and each field
 * takes one, whatever it holds.
 */
export const elementCount = (value) => {
  if (Array.isArray(value)) return countItems(value);
  if (typeof value === "object" && value !== null) return countItems(Object.values(value));
  return 0;
};
const countItems = (items) => items.reduce((n, item) => n + 1 + elementCount(item), 0);

const utf8 = new TextEncoder();

/**
 * shardLimitProblems checks a shard request body against shardLimits
 * before it is sent. It returns its JSON text and the limits it exceeds,
 * each as { kind, message }; the messages name identities and sizes, never
 * values.
 */
export const shardLimitProblems = (body) => {
  const text = JSON.stringify(body);
  const problems = [];
  // Each value with the identity it is known by: signals by id, arguments
  // that are signals by id, the others by position.
  const values = [
    ...Object.entries(body.signals).map(([id, [, value]]) => [id, value]),
    ...body.args.map((arg, i) => (Array.isArray(arg) ? [arg[0], arg[2]] : [`argument ${i + 1}`, arg])),
  ];
  let largest = { id: "", bytes: -1 };
  for (const [id, value] of values) {
    const elements = elementCount(value);
    if (elements > shardLimits.elements) {
      problems.push({ kind: `elements ${id}`, message: `signal ${id} holds ${elements} slice elements and struct fields, over the server's limit of ${shardLimits.elements} in one value` });
    }
    const bytes = utf8.encode(JSON.stringify(value)).length;
    if (bytes > largest.bytes) largest = { id, bytes };
  }
  const signals = Object.keys(body.signals).length;
  if (signals > shardLimits.signals) {
    problems.push({ kind: "signals", message: `its scope holds ${signals} signals, over the server's limit of ${shardLimits.signals}; the largest is ${largest.id}` });
  }
  const bytes = utf8.encode(text).length;
  if (bytes > shardLimits.bytes) {
    problems.push({ kind: "bytes", message: `its request would be ${bytes} bytes, over the server's limit of ${shardLimits.bytes}; the largest signal is ${largest.id}` });
  }
  return { text, problems };
};

/**
 * redirectOf returns the destination of the framework's redirect answer of
 * a procedure or shard endpoint, 204 with X-Templstack-Redirect, or null.
 * The answer comes from the framework's own endpoint, reached by a request
 * that carries X-Templstack-Request and the page's build (stale.js); the
 * navigation checks the destination's form again.
 */
export const redirectOf = (response) => (response.status === 204 ? response.headers.get("X-Templstack-Redirect") : null);

const callPath = "/_templstack/call/";

/**
 * failure is the error of a failed call, or of what kind names (a
 * resource's set). short is what failed() shows, status the answer's HTTP
 * status, 0 when there was none.
 */
export const failure = (name, reason, short, cause, status = 0, kind = "procedure") =>
  Object.assign(new Error(`${kind} ${name} failed: ${reason}`, { cause }), { short, status });

/**
 * keepaliveBytes is the budget browsers give the bodies of keepalive
 * requests under way, all together; a request with keepalive beyond it
 * fails with a TypeError.
 */
const keepaliveBytes = 64 * 1024;
let keepaliveHeld = 0; // the bytes of the runtime's keepalive requests under way

/**
 * keepaliveTake takes the bytes of text from the keepalive budget for one
 * request of the runtime (a lasting call, a detach of the live connection,
 * the abort of direct uploads): it returns the function that gives them
 * back once the request ended, or null when they do not fit what the
 * runtime's keepalive requests under way leave of keepaliveBytes; the
 * request then goes without keepalive. The runtime's modules are one per
 * document, as the budget is.
 */
export const keepaliveTake = (text) => {
  const bytes = utf8.encode(text).length;
  if (keepaliveHeld + bytes > keepaliveBytes) return null;
  keepaliveHeld += bytes;
  let held = true;
  return () => {
    if (held) keepaliveHeld -= bytes;
    held = false;
  };
};

/**
 * request sends one call of procedure name and returns its result, with the
 * names of the shards its answer says are stale. A lasting call is sent with
 * keepalive when its body fits what the runtime's keepalive requests under
 * way leave of keepaliveBytes (keepaliveTake), else without; it is decided before the call is
 * sent and never sent again: a request that failed may have reached the
 * server. Keepalive requests of other scripts share the budget, so the
 * browser may still refuse one: the call fails then. ride(room), when given, starts the rides of the call's declared
 * shards and resources within room bytes (shardRefresh.js, resourceRides.js):
 * { rides, reads }. They go in the body, and the answer returns them with
 * its entries and items, or the shards' are released when the call fails.
 * limit is the call's time limit (policy.js withTimeLimit).
 */
const request = async (fetch, name, body, signal, lasting, ride, limit) => {
  const args = JSON.stringify(body);
  const { rides, reads } = ride === null || lasting ? { rides: [], reads: [] } : ride(shardLimits.bytes - utf8.encode(args).length - 256);
  try {
    return { ...(await callAnswer(fetch, name, callBody(args, rides, readsText(reads)), signal, lasting, limit)), rides, reads };
  } catch (error) {
    releaseRides(rides);
    releaseReads(reads);
    throw error;
  }
};

/**
 * callAnswer sends the call of request with the body text and reads its answer:
 * the result [TYPE, value], or {"result": RESULT, "shards": ENTRIES,
 * "resources": ITEMS, "live": GENS} with the render of shards and the items
 * of resources it refreshed, and the generations of the live ones
 * (resourceRides.js takeLive). Past limit, from the send until the answer
 * is read whole, the request is aborted and the call fails with "timeout".
 */
const callAnswer = async (fetch, name, text, signal, lasting, limit) => {
  const release = lasting ? keepaliveTake(text) : null;
  try {
    return await withTimeLimit(signal, limit, (limited) => answered(fetch, name, text, limited, release !== null), (error) => failure(name, `no answer within ${cappedLimit(limit)} ms`, "timeout", error));
  } finally {
    release?.();
  }
};

/**
 * answered sends the call of callAnswer, with keepalive or without, and
 * reads its answer.
 */
const answered = async (fetch, name, text, signal, keepalive) => {
  let response;
  try {
    response = await post(fetch, callPath + encodeURIComponent(name), text, signal, keepalive);
  } catch (error) {
    throw failure(name, "network error", "network", error);
  }
  if (!response.ok) throw failure(name, `status ${response.status}`, refusalText(response), undefined, response.status);
  const to = redirectOf(response);
  /**
   * The events the procedure emitted (add-app-events), dispatched by the
   * caller when the answer is still wanted.
   */
  const events = emittedEvents(response, name);
  if (to !== null) return { redirect: to, events };
  try {
    let result = await response.json();
    let carried = { shards: [], resources: [] };
    let live = [];
    if (!Array.isArray(result)) {
      [result, live] = takeLive(result);
      carried = envelopeOf(result, ["result"]);
      result = result.result;
    }
    return { value: decodeTyped(result), refresh: refreshNames(response), resources: refreshNames(response, resourceHeader), refreshPage: refreshesPage(response), events, flash: flashOf(response), shards: carried.shards, items: carried.resources, live };
  } catch (error) {
    throw failure(name, `malformed response with status ${response.status}`, "malformed response", error, response.status);
  }
};

/**
 * disposed is the error a call rejects with when its run's life is
 * disposed while it is under way: the page for a handler's run, the part of
 * the page for an Effect's (effectMarker.js lifeOf) or a stream's (run
 * below). It stops the awaiting
 * code there; it is not a failure, so nothing reports it. device.js
 * awaitRun stops a browser call's wait with the same flag.
 */
const disposed = (name) => Object.assign(new Error(`procedure ${name}: its page part was released`), { disposed: true });

/**
 * redirected is the error a call rejects with when the server answered with
 * a redirect: it stops the awaiting handler or effect there, and is not a
 * failure either.
 */
const redirected = (name, to) => Object.assign(new Error(`procedure ${name} redirected to ${to}`), { redirected: true });

/**
 * abortSignalOf returns the signal that aborts the requests of owner, the
 * page or a stream's life, when it is disposed: one controller per owner.
 */
const controllers = new WeakMap();
const abortSignalOf = (owner) => {
  if (!controllers.has(owner)) {
    const controller = new AbortController();
    controllers.set(owner, controller);
    owner.onDispose(() => controller.abort());
  }
  return controllers.get(owner).signal;
};

/**
 * lasting holds the owners whose calls outlive the page (add-leave-hook):
 * those of leave handlers. Such a call is not aborted when the page is
 * released, and is sent with keepalive when it fits; its owner still stops
 * the handler, so a released page ignores the answer.
 */
const lasting = new WeakSet();
export const lastingOwner = (owner) => {
  lasting.add(owner);
  return owner;
};

/**
 * described names a policy, with the restart of a stream declared with
 * ui.Restart.
 */
const described = (policy, restart) => (restart ? `${policy} with ui.Restart` : policy);

/**
 * sharedProcedure holds the state of procedure name for one page: every
 * expression that captures it sees the same pending and failed state, and
 * its calls pass the same gate of its policy (policy.js). A stream with
 * restart starts again after it ends or fails (streamRestart.js).
 */
const sharedProcedure = (name, policy, restart, shards, resources, limit, ctx) => {
  const known = ctx.procedures.get(name);
  if (known) {
    check(known.policy === policy && known.restart === restart, `procedure ${name} has the policy ${described(known.policy, known.restart)} on this page, not ${described(policy, restart)}`);
    check(known.shards.join(",") === shards.join(","), `procedure ${name} refreshes ${known.shards.join(",") || "no shard"} on this page, not ${shards.join(",") || "no shard"}`);
    check(known.resources.join(",") === resources.join(","), `procedure ${name} refreshes ${known.resources.join(",") || "no resource"} on this page, not ${resources.join(",") || "no resource"}`);
    check(known.limit === limit, `procedure ${name} has the time limit ${known.limit} on this page, not ${limit}`);
    return known;
  }
  const calls = runtimeState(signal(0)); // under way or waiting
  const failed = runtimeState(signal(""));
  const pending = computed(() => calls.get() > 0, `procedure ${name}`);
  const gate = callGate(name, policy);
  const shared = {
    policy,
    restart,
    shards,
    resources,
    limit,
    call(args, owner, life = owner) {
      // The resources take the room the shards leave.
      const ride =
        shards.length === 0 && resources.length === 0
          ? null
          : (room) => {
              const rides = rideShards(ctx, shards, room);
              return { rides, reads: rideResources(ctx, resources, room - utf8.encode(`,"shards":${ridersText(rides)},"resources":[]`).length) };
            };
      const send = (fetch, body, signal) => {
        dropUnobserved(ctx); // the call may change resource results nothing shows
        return request(fetch, name, body, signal, lasting.has(owner), ride, limit);
      };
      return shared.run("procedure", args, owner, send, life);
    },
    /**
     * each reads the stream name (stream.js), calling fn with each value; a
     * restarting one over the page's live connection (liveStreams.js).
     * Unlike a call's, a stream's request ends with life (own), the
     * handler's part of the page or an Effect's life: a stream names no
     * stale shards, and nobody reads it.
     */
    each(args, fn, owner, life = owner) {
      const read = restart ? attachedRequest : streamRequest;
      return shared.run("stream", args, owner, (fetch, body, signal, halted, own, opened, causeNow) => read(fetch, name, body, AbortSignal.any([signal, own]), fn, halted, opened, documentOf(ctx.root), causeNow), life);
    },
    /**
     * run sends one call or stream read, kind "procedure" or "stream":
     * send(fetch, body, signal, halted, own, opened, causeNow) makes the request and
     * returns the answer, { value, refresh, events } or { redirect, events }; signal
     * is the page's (and the policy's), own a stream's alone, which aborts
     * with life (below); a stream calls opened once its answer is a
     * stream. A restarting stream sends again until it stops for good,
     * within the same turn and pending state.
     * life tells, disposed, whether the awaiting code stops at the call:
     * the page for a handler's run, which a render of its part does not
     * stop (bind.js); an Effect's own, which a render that binds the Effect
     * anew does not end (effectMarker.js lifeOf); owner for the others.
     */
    async run(kind, args, owner, send, life = owner) {
      const body = args.map((arg, i) => {
        try {
          return encodeArgument(arg);
        } catch (error) {
          throw failure(name, `argument ${i + 1}: ${error.message}`, "invalid argument");
        }
      });
      // A call whose life was released is refused: a restarting trigger's
      // whose part of the page rendered again (the new content runs it
      // again), an Effect's whose part is gone (a keyed row bound anew is
      // not: effectMarker.js lifeOf), any once the page is left. The only guard
      // after such a release: code after an awaited call may still run its
      // synchronous statements once, when the answer and the release land in
      // the same tick (JavaScript resumes an await one microtask after the
      // value is delivered, and the release may fall in it). Its next call
      // then stops here.
      if (life.disposed) throw disposed(name);
      // Made by an Effect while an answer to what another tab's news asked is
      // put in place: its redirect is not followed, but its answer tells of a
      // session change.
      const cause = bindingCause(ctx.root) & unled;
      const own = kind === "stream" ? abortSignalOf(life) : null;
      // A dropped call throws here, before it counts as pending. The
      // request belongs to the page: releasing the caller's part of it (a
      // render of the shard it is in) must not drop an answer that names
      // stale shards; an Effect still stops (halted).
      // A lasting call's request outlives the page: it gets a signal of its
      // own.
      const lasts = lasting.has(owner);
      const page = ctx.page ?? ctx.owner;
      const turn = gate.begin(lasts ? new AbortController().signal : abortSignalOf(page));
      /**
       * halted returns the error of a call that is no longer wanted: its
       * life was released, or the policy dropped or replaced it.
       */
      const halted = () => (life.disposed ? disposed(name) : turn.stopped());
      /**
       * heard tells whether the page still takes the answer's own effects:
       * Failed(), the flash, the emitted events and the failure. They are
       * the page's, not the caller's: a call whose life alone was released
       * (a render of an Effect's part) still tells them while its page
       * stays. A call its policy dropped or replaced tells nothing, nor one
       * whose page was released (a navigation in place). A stream's request
       * ends with its owner, so its release is no failure of the stream.
       */
      const heard = () => turn.stopped() === null && (!life.disposed || (kind === "procedure" && !page.disposed));
      // A call may start inside an effect's apply; its bookkeeping is not a
      // read of that effect.
      bookkeeping(() => calls.set(calls.get() + 1));
      let done = countRequest(ctx.root, kind === "procedure" && !lasts ? page : null, `procedure ${name}`); // the page's busy mark, also while a turn waits
      if (lasts) {
        // A leave handler's call runs while its page is left: the
        // navigation's pending mark takes over from the busy mark, and the
        // released page's count ends with it.
        handOver(ctx.root, done);
        owner.onDispose(() => done());
      }
      let failedWith = null; // told to scripts once the bookkeeping is done
      let answered = null; // the answer of a success, whose flash and events are told then too
      try {
        if (turn.ready !== null) await turn.ready;
        let stop = halted();
        if (stop) throw stop;
        const answer = await (kind === "stream" && restart
          ? restarting({
              attempt: (opened, causeNow) => send(reading(ctx.fetch), body, turn.signal, halted, own, opened, causeNow),
              unled: !follows(cause),
              halted,
              signal: AbortSignal.any([turn.signal, own]),
              doc: documentOf(ctx.root),
              /**
               * An open restarting stream, or one waiting, is no request the
               * visitor waits for: it counts only while it connects.
               */
              busy: {
                on: () => (done = countRequest(ctx.root)),
                off: () => done(),
              },
              failed: (text) => bookkeeping(() => failed.set(text)),
              announce: (error) => announceFailure(ctx.root, kind, name, error.status ?? 0, error.short, owner),
            })
          : send(askedBy(ctx.fetch, cause), body, turn.signal, halted, own));
        // In a microtask: after the code that awaits the call wrote its
        // values, in the same update, and outside this call's success. A
        // refresh of the page renders every shard anew. The rides land
        // their entries or end in a task of their own (settleRides).
        const stays = !answer.refreshPage && answer.redirect === undefined;
        const refreshed = stays ? (answer.refresh ?? []) : [];
        const resources = stays ? (answer.resources ?? []) : [];
        // Queued before this run returns, so it runs before the code that
        // awaits the call goes on: a read of a refreshed set there gets the
        // value the answer carried, or waits for its new one (resource.js
        // fetch).
        // The resources first: the shards' content, rendered after the
        // mutation ran, then fills the cache over the refresh (resource.js
        // fillResources), riders included.
        queueMicrotask(() => bindingBy(ctx.root, cause, () => {
          refreshResources(ctx, resources, answer.reads ?? [], answer.items ?? [], answer.live ?? []);
          settleRides(ctx, answer.rides ?? [], refreshed, answer.shards ?? [], resourceStamp(ctx));
        }));
        if (answer.refreshPage) queueMicrotask(refreshPage);
        // The answer's own effects, also for a handler that stops below; a
        // redirect's events are its destination's (below).
        if (answer.redirect === undefined && heard()) {
          bookkeeping(() => failed.set(""));
          answered = answer;
        }
        stop = halted();
        if (stop) throw stop;
        // A leave handler's call answered with a redirect is done: its page
        // is being left already, and following it would replace the
        // visitor's destination and wait for this very handler.
        if (answer.redirect !== undefined && lasts) {
          bookkeeping(() => failed.set(""));
          throw redirected(name, answer.redirect);
        }
        // Nor is one another tab's news led to (stale.js, streamRestart.js): the
        // code that awaits stops here, until the visitor runs it anew.
        if (answer.redirect !== undefined && (answer.unled ?? !follows(cause))) {
          notFollowed(shared, `${kind} ${name}`, answer.redirect, ctx.dev);
          throw redirected(name, answer.redirect);
        }
        if (answer.redirect !== undefined) {
          turn.redirected();
          // Pending until the destination is shown or the page is left, or
          // the navigation that took its place ended (navigatePage.js go);
          // the failure state stays as it was. The navigation's mark takes
          // over from the busy mark.
          handOver(ctx.root, done);
          const region = regionOwnerOf(ctx);
          const shown = await follow(answer.redirect, { replace: false, external: true, redirect: true });
          // Shown in place, the destination released this page part. A
          // refused destination (shown false) or a document load leaves the
          // page as it is, and a superseding navigation shows another: their
          // handlers must not get the events, which are lost then. A call its policy
          // replaced meanwhile is ignored, its events too: the turn's own
          // stop, not the owner's release. A caller in a layout kept on
          // screen sees the region it left replaced (region.js).
          if (![false, "document", "superseded"].includes(shown) && (life.disposed || region?.disposed === true) && turn.stopped() === null) emitOn(ctx.view, answer.events);
          throw redirected(name, answer.redirect);
        }
        return answer.value;
      } catch (error) {
        if (error?.redirected || error?.disposed) throw error;
        // An error of the stream's own function is the handler's, not a
        // failure of the call.
        if (error?.short !== undefined && heard()) {
          bookkeeping(() => failed.set(error.short));
          // A restarting stream announced its run of failures already.
          if (!error.announced) failedWith = error;
        }
        const stop = halted();
        if (stop) throw stop;
        throw error;
      } finally {
        turn.end();
        bookkeeping(() => calls.set(calls.get() - 1));
        done();
        // After the bookkeeping: a listener sees the call ended and may call
        // again. The owner tells whether a flash or failure handler made it.
        if (failedWith !== null) announceFailure(ctx.root, kind, name, failedWith.status ?? 0, failedWith.short, owner);
        // The flash (ui.Flash) before the procedure's own events, both
        // before the code that awaits the call resumes.
        if (answered !== null) {
          announceFlash(ctx.root, answered.flash, owner);
          emitOn(ctx.view, answered.events);
        }
      }
    },
    pending: () => pending.get(),
    failed: () => failed.get(),
  };
  ctx.procedures.set(name, shared);
  return shared;
};

/**
 * procedure returns the object translated code uses for procedure name:
 * (await p.call(a, b)), p.pending() and p.failed(). The state is the page's;
 * the object is the owner's and its run's life (ctx.life, bind.js), so a
 * call knows whose disposal stops the code that awaits it.
 *
 * The name comes from the payload, unchecked against what the expression
 * expects. That is safe only because a payload cannot be forged: on a page
 * with a token every marker, attribute and comment, carries it, and data
 * cannot know it. Without the token a page's data could make a handler call
 * any procedure of the application with arguments of its choosing.
 */
const views = new WeakMap(); // owner -> name -> object
export const procedure = (entry, ctx) => {
  const { name, policy, restart, shards, resources, limit } = procedureEntry(entry);
  // Asked each time, so an entry with another policy fails here.
  const shared = sharedProcedure(name, policy, restart, shards, resources, limit, ctx);
  if (!views.has(ctx.owner)) views.set(ctx.owner, new Map());
  const byName = views.get(ctx.owner);
  // A handler's object and an Effect's of one owner differ by their life.
  const life = ctx.life ?? ctx.owner;
  const key = life === ctx.owner ? name : `${name} page`;
  if (!byName.has(key)) {
    const view = (life, reader) => ({
      // The code that awaits either goes on as the run it is of (writer.js).
      call: (...args) => continued(shared.call(args, ctx.owner, life)),
      /**
       * Each translates to each(args..., fn); reader's release ends it.
       */
      each: (...args) => continued(shared.each(args.slice(0, -1), args.at(-1), ctx.owner, reader)),
      pending: shared.pending,
      failed: shared.failed,
      /**
       * forLife is the object for an Effect's function: life, { disposed,
       * onDispose }, tells its calls and streams when to stop it, whoever
       * decoded the capture (the Effect's marker, or the block that
       * rendered it).
       */
      forLife: (life) => view(life, life),
    });
    byName.set(key, view(life, ctx.owner));
  }
  return byName.get(key);
};
