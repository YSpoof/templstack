// The requests of a shard instance (runtime.js bindShard): the request
// body, the digest, sending and its answer, the queue that makes several
// changes one request, the schedule of shardTiming.js, and the ride that
// sends the next request inside a mutation's (shardRefresh.js). replace
// shows new content; it is bindShard's.

import { follow } from "./expr.js";
import { ownerDocument, precedes } from "./dom.js";
import { loadAnswerCode } from "./code.js";
import { announce, announceContent, announceFailure } from "./appEvents.js";
import { countRequest, handOver } from "./busy.js";
import { currentEntry, mediaType, responseToken, scopedSignals } from "./shardRequest.js";
import { inlineResponse } from "./shardRefresh.js";
import { pollHeaderOf, reread, shardTiming } from "./shardTiming.js";
import { digestHeader, shardDigest, unchanged, withDigest } from "./shardDigest.js";
import { sameAsShown, shardSwap } from "./transition.js";
import { watchPress } from "./press.js";
import { holdShard } from "./shardHold.js";
import { askedBy, bindingCause, follows, led, news, notFollowed, reading, refusalText, unled } from "./stale.js";
import { requestLife } from "./optimistic.js";
import { afterBindings } from "./reactive.js";
import { post, redirectOf, shardLimitProblems } from "./procedure.js";
import { resourceStamp } from "./resource.js";
import { shardState, signalInfo } from "./wire.js";
import { limitTimer, noTimeLimit, wordLimit } from "./policy.js";

const shardPath = "/_templstack/shard/";

/**
 * shardSend sets up the requests of the instance of shard name between the
 * comments start and end, whose marker gave words and args, in ctx; label
 * names it in reports. replace(html, sent, token, stamp, cause) shows an answer's content
 * and reports whether nothing was kept (runtime.js); elements() returns the
 * content's top-level elements. It returns queue(), which asks for one
 * request, the instance's timing (shardTiming.js) and ride().
 *
 * A request of its own has a time limit (words' limit, policy.js
 * wordLimit): from its first send until its body is read whole and the
 * code modules it names are loaded, resends included. Past it the request
 * is aborted and fails "timeout", as on a network failure. A ride has its
 * mutation's limit.
 */
export const shardSend = ({ ctx, name, instance, label, start, end, words, args, replace, elements }) => {
  watchPress(ctx.document ?? ownerDocument(start));
  const limit = wordLimit(words.get("limit"));
  let controller = null; // of the request under way
  let cancelled = null; // the request cancel stopped, which ends as no failure
  let onFailure = null; // what the next request that fails or is refused calls (failedNext)
  /**
   * failedNow calls what failedNext gave, once; a request that succeeds
   * drops it.
   */
  const failedNow = () => {
    const fn = onFailure;
    onFailure = null;
    fn?.();
  };
  let queued = false;
  let loading = false; // the next request is a load or a poll (ctx.loadFetch)
  // The causes of the next request, news while none is queued, and of the one
  // under way (stale.js).
  let cause = news;
  let causeUnderWay = news;
  let loadUnderWay = false; // the request under way is one, or a ride that took one over
  let waiting = false; // a debounced change waits for its request
  const overLimit = new Set(); // the limits reported since the last request that fit
  let refusedReported = false;
  let refusedTo = null; // a redirect destination the navigation refused, reported once
  /**
   * The shard's request state, which expressions read as x.Pending() and
   * x.Failed(): this instance is busy while a request is queued or under
   * way, until its owner is released.
   */
  const state = shardState(name, ctx);
  const requests = requestLife(ctx.owner); // what optimistic layers wait for
  let busy = false;
  /**
   * settled is the request whose answer is being put in place: idle from
   * then on, so the new content binds with the state settled.
   */
  let settled = null;
  const update = () => {
    if (waiting || queued) requests.queued();
    const now = !ctx.owner.disposed && (waiting || queued || (controller !== null && controller !== settled));
    if (now !== busy) state.busy((busy = now));
  };
  /**
   * failure marks error with short, the text x.Failed() shows for it.
   */
  const failure = (short, error) => Object.assign(error ?? new Error(String(error)), { short });
  const network = (error) => {
    throw failure("network", error);
  };
  /**
   * keeping is the part of a Component island a view wrote, bound with its
   * region (blockIsland.js, ctx.componentIslands): its first answer takes
   * the kept elements of the page left (keepPage.js holdKept); null once
   * that first load ended.
   */
  let keeping = ctx.componentIslands?.has(instance) ? (ctx.keptHold?.() ?? null) : null;
  const loaded = () => {
    keeping?.leave();
    keeping = null;
  };
  ctx.owner.onDispose(() => {
    controller?.abort();
    update();
    loaded();
  });

  /**
   * argEntries are the arguments with their current values, as a request
   * carries them.
   */
  const argEntries = () => args.map((a) => (a.signal ? [a.id, signalInfo.get(a.signal).typeText, currentEntry(a.signal)] : a.entry));
  /**
   * requestBody is what a request carries now: the arguments and the
   * signals of the instance's scope with their current values.
   */
  const requestBody = () => ({ instance, args: argEntries(), signals: scopedSignals(ctx.signals, instance) });
  /**
   * sentArgs is the text of the arguments of the latest request sent, while
   * its answer will be shown or is shown; null when there is none, it was a
   * ride, it failed, it was aborted or abandoned, or other content took its
   * place.
   */
  let sentArgs = null;
  /**
   * riding is the text of the arguments of the ride under way, which carries
   * a change to exactly those values until it ends; null for none, or once
   * a newer request, cancel or forget took its place. rideCovered: it
   * covered one, so a ride that shows nothing sends them itself.
   */
  let riding = null;
  let rideCovered = false;
  /**
   * resting is the request whose last try got no answer and that waits to
   * be sent again (reread); it is the one under way only while it is
   * controller.
   */
  let resting = null;
  /**
   * The digest of the content on the page, sent while the values are those
   * it was rendered for (shardDigest.js).
   */
  const digest = shardDigest();

  /**
   * send sends the instance's request; through, when given, is the fetch of
   * a ride (ride below), which resolves to its inline answer or to null,
   * and landed returns the stamp its entry landed with.
   */
  const send = async (through, landed = () => null) => {
    queued = false;
    // A load is part of showing the page: it does not empty the cache of
    // fetched pages, as a render again does (ctx.loadFetch).
    const fetch = through ?? (loading ? ctx.loadFetch : ctx.fetch);
    const counted = through !== undefined || !loading; // a load or a poll leaves the page's busy mark
    // A ride that takes over a load or a poll, queued or under way, stands
    // for it: what it leaves to the instance goes out as one (finally).
    const load = loading || (through !== undefined && controller !== null && loadUnderWay);
    loading = false;
    // It takes the place of the one under way; a ride is the mutation's.
    const mutation = through === undefined ? news : bindingCause(start) & unled;
    const by = cause & mutation & (controller === null ? news : causeUnderWay);
    causeUnderWay = by;
    cause = news;
    if (ctx.owner.disposed) return;
    // A newer request carries newer values; the older answer is not wanted.
    // What it was sent with covers nothing more: set again below once this
    // one is really sent.
    sentArgs = null;
    riding = null;
    controller?.abort();
    const mine = (controller = new AbortController());
    loadUnderWay = load;
    let timer = limitTimer(mine, noTimeLimit); // armed once the request is sent
    // Superseded, or the shard's owner was released: the answer sets
    // nothing and nothing is reported. Its own time limit is a failure.
    const superseded = () => controller !== mine || (mine.signal.aborted && !timer.fired());
    const body = requestBody();
    const stamp = resourceStamp(ctx); // the resources refreshed after this send keep their refresh's value
    // A request the server would refuse is not sent: the content stays as it
    // is, and each limit is reported once until a request fits again.
    const { text, problems } = shardLimitProblems(body);
    if (problems.length > 0) {
      controller = null;
      loaded();
      update();
      state.ended("too large", by);
      failedNow();
      timing.ended(false);
      // Told once when the shard goes over, as the console report is: a
      // failure handler that writes an argument of the shard would feed
      // itself without a request in between.
      if (overLimit.size === 0) announceFailure(start, "shard", name, 0, "too large");
      for (const { kind, message } of problems) {
        if (overLimit.has(kind)) continue;
        overLimit.add(kind);
        console.error(`templstack: shard ${name} (instance ${instance}) not rendered again: ${message}`);
      }
      return;
    }
    overLimit.clear();
    timer = limitTimer(mine, through === undefined ? limit : noTimeLimit);
    // A ride's answer may carry no content of the instance: its arguments
    // cover no change.
    sentArgs = through === undefined ? JSON.stringify(body.args) : null;
    riding = through === undefined ? null : JSON.stringify(body.args);
    rideCovered = false;
    let ok = false;
    let status = 0; // of the answer, 0 for none
    let poll = null; // the answer's X-Templstack-Poll, null for none
    const sent = digest.sendWith(text);
    // What scripts hear once the bookkeeping is done: the markup was
    // replaced (also when a request the update queued superseded this one),
    // or the text x.Failed() was set to.
    let replaced = false;
    let failed = null;
    const done = counted ? countRequest(start) : () => {};
    try {
      // One that got no answer is sent again while it is the latest
      // (reread); pending throughout, it fails only once that gives up.
      const attempt = () => {
        resting = null;
        return post(withDigest(askedBy(reading(fetch), by), sent), shardPath + encodeURIComponent(name), text, mine.signal).catch((error) => {
          resting = mine;
          throw error;
        });
      };
      const response = await timer.bound(reread(attempt, mine.signal)).catch(network);
      // A ride released without an answer: the instance ends as it was.
      if (response === null) {
        ok = true;
        return;
      }
      status = response.status;
      if (response.status === 400 || response.status === 413) {
        if (superseded()) return;
        state.ended((failed = `status ${response.status}`), by);
        // Server and browser limits may drift apart: say it once, clearly.
        if (!refusedReported) console.error(`templstack: shard ${name} (instance ${instance}) refused by the server with status ${response.status}; its content stays as it is (its state may exceed a server limit)`);
        refusedReported = true;
        return;
      }
      if (!response.ok) throw failure(refusalText(response), new Error(`status ${response.status}`));
      const to = redirectOf(response);
      if (to !== null) {
        // The content stays until the destination replaces the page; a
        // superseded answer is ignored, as any is. The shard stays pending
        // until the destination is shown or the page is left.
        if (superseded()) return;
        // Another tab's news led to it: it ends as one whose destination was
        // refused, the content and Failed() stay, and the next request asks
        // anew.
        if (!follows(by)) {
          notFollowed(state, `shard ${name}`, to, ctx.dev);
          return;
        }
        // A refused destination was reported once; the same answer again
        // is not.
        if (to === refusedTo) return;
        timer.clear();
        handOver(start, done); // the navigation's mark takes over
        if ((await follow(to, { replace: true, external: true, redirect: true })) === false) refusedTo = to;
        return;
      }
      if (response.status === 204) {
        // The page shows this content already: nothing changes on it.
        if (!unchanged(response, sent)) throw failure("malformed response", new Error("status 204 without the digest sent"));
        if (superseded()) return;
        poll = pollHeaderOf(response);
        state.ended("");
        ok = true;
        return;
      }
      if (mediaType(response) !== "text/html") throw failure("malformed response", new Error(`status ${response.status} without HTML`));
      const html = await timer.bound(response.text()).catch(network);
      if (superseded()) return;
      try {
        const token = responseToken(response, name, ctx.dev);
        // The code modules the answer names load first (code.js); the
        // wait ends with the request.
        const code = loadAnswerCode(ctx.document ?? ownerDocument(start), html, token, mine.signal);
        if (code !== null) {
          await timer.bound(code);
          if (superseded()) return;
        }
        timer.clear(); // read whole: the hold and the swap take no part of it
        // A listener of templstack:beforeshard, or a pointer held inside or
        // after the shard, may hold an answer that changes the page
        // (shardHold.js); without a hold it goes on in this task. A held
        // answer stays pending and is dropped as a superseded one when a
        // newer request or the instance's release aborts it.
        const held = sameAsShown(start, html, token) ? null : holdShard(start, name, instance, mine.signal, ctx.dev);
        if (held !== null) {
          timing.held(); // a frame's place guards nothing while it waits
          await held;
          if (superseded()) return;
        }
        // In a view transition when an element around the shard asked for
        // one (transition.js); the answer may be superseded until it runs.
        const swapped = shardSwap(start, end, html, token, () => {
          if (superseded()) return false;
          // Settled before the new content is bound: its bindings read
          // this instance idle and without the last failure, as the server
          // rendered it. A follow-up request (replace's queue) makes it
          // busy again.
          settled = mine;
          state.ended("");
          update();
          const clean = replace(html, body.signals, token, landed() ?? stamp, by);
          keeping?.claim(start, end, token);
          digest.applied(clean ? response : null, () => JSON.stringify(requestBody()));
          replaced = true;
        });
        if (swapped) {
          await swapped;
          if (superseded()) return;
        }
      } catch (error) {
        // A valid answer the browser could not put on the page (its end
        // comment was moved, say): not a malformed response. A code module
        // that did not load in time (code.js codeLimit) is a timeout.
        throw error?.short === "timeout" ? error : failure("update failed", error);
      }
      poll = pollHeaderOf(response);
      state.ended("");
      ok = true;
    } catch (error) {
      if (superseded()) return;
      state.ended((failed = timer.fired() ? "timeout" : (error.short ?? "malformed response")), by);
      console.error(`templstack: shard ${name} failed`, error);
    } finally {
      timer.clear();
      if (controller === mine) {
        controller = null;
        if (!ok) sentArgs = null;
        loaded();
        timing.ended(ok || mine === cancelled, status, poll);
        // Invariant: a ride that took over or covered a change either shows
        // the instance's content for the current values or sends them: one
        // that showed nothing (released, failed, not put in place) leaves
        // that change to a request of the instance's own (queue merges it
        // with one a refresh asks for). A released owner sends nothing, so
        // nothing is scheduled for it.
        const shown = replaced || (ok && status === 204);
        if (riding !== null && rideCovered && !shown && !ctx.owner.disposed) {
          loading ||= load;
          timing.now();
        }
        riding = null;
      }
      update();
      done();
      if (failed !== null) failedNow();
      else if (ok) onFailure = null;
      // Scripts set up what the markup holds (its top-level elements, as
      // they are now), or show the failure, and may ask again from their
      // listener.
      if (replaced && !ctx.owner.disposed) {
        const shown = elements();
        announce(start, "templstack:shard", { name, instance, elements: shown });
        announceContent(start, "shard", shown, { name, instance });
      }
      // A timeout reports no status: the answer did not arrive whole.
      if (failed !== null) announceFailure(start, "shard", name, failed === "timeout" ? 0 : status, failed);
    }
  };

  // queue asks for one request, sent once the bindings of the current update
  // are up to date, with the values it left; several changes make one
  // request, also a refresh followed by a signal write in one handler.
  // A ride may have taken the queued request already: nothing to send then.
  const sending = {
    anchor: start,
    before: (other) => precedes(start, other.anchor),
    run: () => {
      if (queued) requests.sent(send());
    },
  };
  const queue = (of = led) => {
    cause &= of;
    if (queued) return;
    queued = true;
    update();
    afterBindings(sending);
  };
  // When the instance asks: debounce, polling, a deferred or lazy load.
  const timing = shardTiming({
    ctx,
    label,
    start,
    end,
    words,
    queue,
    quiet: (of) => {
      loading = true;
      queue(of);
    },
    wait: (on) => {
      waiting = on;
      update();
    },
    // A request queued takes over what the optimistic layers wait for.
    dropped: () => {
      if (!queued) requests.dropped();
    },
    idle: () => !queued && controller === null,
    underWay: () => !queued && controller !== null,
    resting: () => controller !== null && resting === controller,
    // A request queued reads the arguments when it leaves; the latest one
    // sent carries them while they are the same.
    covered: () => {
      const now = JSON.stringify(argEntries());
      rideCovered ||= now === riding;
      return queued || now === sentArgs || now === riding;
    },
  });
  /**
   * ride sends the instance's next request inside a mutation's
   * (shardRefresh.js): it ends with the entry land gives, as its own answer
   * would, or as it was with release. null when the instance sends nothing
   * now: released, a lazy one not loaded, over a limit, or a ride
   * { name, text, digest } that fits() refuses (over the mutation's room).
   */
  const ride = (fits = () => true) => {
    // The work the ride takes over: a request queued, a debounced change
    // waiting, a request under way (an earlier ride's too). The ride covers
    // it as it covers a change made while it runs.
    const owed = queued || waiting || controller !== null;
    if (ctx.owner.disposed) return null;
    // One that will not ride takes over nothing: what it owes keeps its own
    // schedule.
    const text = JSON.stringify(requestBody());
    if (!fits({ name, text, digest: digest.sendWith(text) }) || !timing.ride()) return null;
    const { promise, resolve } = Promise.withResolvers();
    let sent = null;
    let landedAt = null; // the stamp of the entry's landing
    // send is synchronous up to the fetch, so sent is set on its return.
    const through = (url, init) => {
      sent = { text: init.body, digest: init.headers[digestHeader] ?? null };
      return promise;
    };
    requests.sent(send(through, () => landedAt));
    if (owed) rideCovered = true;
    update();
    if (sent === null) return null;
    const mine = controller;
    return {
      name,
      instance,
      ...sent,
      current: () => controller === mine && !mine.signal.aborted,
      land: (entry, stamp) => {
        landedAt = stamp;
        resolve(inlineResponse(entry));
      },
      release: () => resolve(null),
    };
  };
  // For content put in place without a request of its own (region.js):
  // forget drops the digest of the content shown, which it has none of;
  // underWay tells whether a request is under way, whose older answer
  // cancel keeps from landing, as an ended one, not a failure.
  return {
    queue,
    timing,
    ride,
    forget: () => {
      digest.applied(null);
      sentArgs = null;
      riding = null;
    },
    underWay: () => controller !== null,
    // failedNext(fn): fn runs when the next request fails or is refused.
    failedNext: (fn) => (onFailure = fn),
    // A cancelled ride that took over a debounced wait sends nothing: the
    // content kept stands for its answer, as for a cancelled request.
    cancel: () => {
      cancelled = controller;
      sentArgs = null;
      riding = null;
      controller?.abort();
    },
  };
};
