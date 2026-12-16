// Browser runtime: makes a server-rendered page interactive. It reads the
// binding markers the server wrote (wire format: design decision 7 of
// add-first-page and later additions), creates the signals with the values
// the server rendered, and keeps text, attributes, effects and shards in step
// with them. No eval, no inline script: a strict Content-Security-Policy
// works. The work is split by concern: reactive.js (signals, computeds,
// effects, owners), wire.js (decoding, encoding), procedure.js (requests,
// procedures), bind.js (bindings on elements), effectMarker.js (effects);
// this module walks the document.

import { follow, navigateWith, reloadPage, text } from "./expr.js";
import { documentNavigation } from "./navigateDocument.js";
import { call, firstChild, get, insertBefore, isHtmlNoscript, listen, localName, nextSibling, precedes, nodeType, ownerDocument, parentNode, removeChild, setAttribute } from "./dom.js";
import { morph } from "./morph.js";
import { bindElement, readBuild, readDev, readToken, readWorker } from "./bind.js";
import { bindEffect } from "./effectMarker.js";
import { announce, announceFailure, windowOf } from "./appEvents.js";
import { countRequest, handOver } from "./busy.js";
import { markCurrent } from "./current.js";
import { observeLink } from "./prefetch.js";
import { readShardMarker } from "./shardMarker.js";
import { staticKept } from "./keep.js";
import { currentEntry, focusIn, mediaType, parseHtml, responseToken, restoreFocus, scopedSignals, shardArgument } from "./shardRequest.js";
import { joinShard } from "./shardRefresh.js";
import { joinLive } from "./live.js";
import { pollHeaderOf, shardTiming } from "./shardTiming.js";
import { shardDigest, unchanged, withDigest } from "./shardDigest.js";
import { sameAsShown, shardSwap } from "./transition.js";
import { holdShard } from "./shardHold.js";
import { reloadForGone, staleAnswer, staleFetch, staleText } from "./stale.js";
import { uploadFetch } from "./upload.js";
import { requestLife } from "./optimistic.js";
import { afterBindings, createOwner } from "./reactive.js";
import { post, redirectOf, shardLimitProblems } from "./procedure.js";
import { bind, check, holdScoped, own, readsKept, redeclaration, shardState, signalInfo } from "./wire.js";
import { applyCarried, carriedValues } from "./carry.js";
import { dropTable, pageTable, releaseTable, reportSkipped, takeTable } from "./signalTable.js";

export { computed, effect, runLimit, signal } from "./reactive.js";
export { safeUrl } from "./bind.js";

const elementNode = 1;
const textNode = 3;
const commentNode = 8;
const textStart = "ts$ ";
const textEnd = "/ts$";
const effectStart = "ts! ";

/**
 * commentMarker returns what follows prefix and the page's token in a
 * comment marker, or null when the comment is not a marker of this page.
 * Data can place comments (some sanitizers keep them), so a comment without
 * the token is ignored, silently but in development. ctx.token is null when
 * the page has no valid token: then no marker counts.
 */
const commentMarker = (node, prefix, ctx) => {
  const rest = node.data.slice(prefix.length);
  if (ctx.token !== null && rest.startsWith(`${ctx.token} `)) return rest.slice(ctx.token.length + 1);
  const doc = ownerDocument(node);
  if (ctx.dev && !reportedDocuments.has(doc)) {
    reportedDocuments.add(doc);
    console.error("templstack: a comment marker without the page's token ignored");
  }
  return null;
};
const reportedDocuments = new WeakSet();

/**
 * isEnd reports whether node is the end comment of a region opened with
 * end's prefix: with a token it carries the token too, so a forged end
 * comment cannot move where a region ends.
 */
const isEnd = (node, end, ctx) => {
  return nodeType(node) === commentNode && ctx.token !== null && node.data === `${end} ${ctx.token}`;
};

/**
 * isStart reports, without reporting anything, whether node opens a region
 * with prefix on this page.
 */
const isStart = (node, prefix, ctx) => {
  return nodeType(node) === commentNode && ctx.token !== null && node.data.startsWith(`${prefix}${ctx.token} `);
};

/**
 * between returns the nodes between two comments, or null when end is no
 * longer a later sibling of start: then removing "everything up to end"
 * would remove nodes that are not the binding's.
 */
const between = (start, end) => {
  if (parentNode(end) !== parentNode(start)) return null;
  const nodes = [];
  for (let n = nextSibling(start); n !== end; n = nextSibling(n)) {
    if (n === null) return null;
    nodes.push(n);
  }
  return nodes;
};

const sameText = (nodes, s) => nodes.every((n) => nodeType(n) === textNode) && nodes.map((n) => n.data).join("") === s;

/**
 * bindText sets up the reactive text that starts at the comment start; spec
 * is its "REF PAYLOAD". The walk goes on with the next sibling: the nodes up
 * to the end comment are text on a correctly rendered page.
 */
const bindText = (start, spec, ctx) => {
  let end = nextSibling(start);
  while (end && !isEnd(end, textEnd, ctx)) end = nextSibling(end);
  if (!end) {
    console.error(`templstack: binding ${spec.split(" ", 1)[0]} skipped`, new Error("no end comment"));
    return;
  }
  bind(spec, ctx, (ref, fn, captures) => {
    let first = true;
    let skipped = false;
    let stop = null;
    stop = own(ctx, () => {
      const initial = first;
      first = false;
      const value = fn(...captures);
      // The generator never shows a struct or slice as text; a page that
      // does is malformed.
      if (typeof value === "object" && value !== null) {
        console.error(`templstack: binding ${ref} skipped`, new Error("a struct or slice cannot be shown as text"));
        skipped = true;
        stop?.();
        return;
      }
      const next = text(value);
      // The first run only subscribes: the server's text is trusted. The
      // HTML parser rewrites carriage returns and NUL, so comparing could
      // differ on a correct page. Except where the server rendered a value
      // the browser has changed since (a shard rendered again).
      if (initial && !readsKept(ctx)) return;
      const nodes = between(start, end);
      if (nodes === null) {
        console.error(`templstack: binding ${ref} stopped`, new Error("its end comment was moved"));
        stop();
        return;
      }
      if (sameText(nodes, next)) return;
      for (const node of nodes) removeChild(parentNode(start), node);
      insertBefore(parentNode(end), call(ownerDocument(start), "createTextNode", next), end);
    }, ref);
    if (skipped) stop();
  });
};

/**
 * walk binds the nodes from first up to, not including, stop (null: to the
 * last sibling), with their subtrees, and marks the links among them that
 * point at the page on screen (current.js). A page without its token gets
 * no mark, as it gets no binding. Links fetched ahead once visible are
 * watched while ctx.owner lives (prefetch.js). pass holds what the marks
 * read of the document once for the whole walk (current.js).
 */
const walk = (first, stop, ctx, pass = {}) => {
  for (let node = first; node && node !== stop; node = nextSibling(node)) {
    if (nodeType(node) === elementNode) {
      // An HTML noscript element's content is text with scripting on, as
      // here; a parser with scripting off (DOMParser) makes elements of it.
      // Neither is the application's markup. In SVG and MathML it is an
      // ordinary element. A whole kept element is static (keep.js).
      if (isHtmlNoscript(node) || staticKept(node, ctx.token, ctx.dev)) continue;
      bindElement(node, ctx);
      if (ctx.token !== null) markCurrent(node, pass);
      observeLink(node, ctx.owner);
      walk(firstChild(node), null, ctx, pass);
      continue;
    }
    if (nodeType(node) !== commentNode) continue;
    for (const [prefix, bindMarker] of commentKinds) {
      if (!node.data.startsWith(prefix)) continue;
      const spec = commentMarker(node, prefix, ctx);
      if (spec !== null) node = bindMarker(node, spec, ctx) ?? node;
      break;
    }
  }
};

// ---------------------------------------------------------------------------
// Shards: parts of the page the server renders again when a signal among
// their arguments changes (design decision 3 of add-server-calls).

const shardStart = "ts# ";
const shardEnd = "/ts#";
const shardPath = "/_templstack/shard/";

/**
 * shardEndOf returns the comment that closes the shard opened by start.
 * Shards nest, so inner pairs are skipped; comments that are not markers of
 * this page count neither as starts nor as ends.
 */
const shardEndOf = (start, ctx) => {
  let depth = 0;
  for (let n = nextSibling(start); n; n = nextSibling(n)) {
    if (isStart(n, shardStart, ctx)) depth++;
    else if (isEnd(n, shardEnd, ctx) && depth-- === 0) return n;
  }
  return null;
};

/**
 * bindShard sets up the shard that starts at the comment start and returns
 * the node the walk continues after: the end comment, since the content is
 * bound here, under the shard's own owner. A malformed shard is reported and
 * its content is bound as ordinary content.
 */
const bindShard = (start, spec, ctx) => {
  const [name, instance] = spec.split(" ", 2);
  const label = `shard ${name}`;
  let end, args, words;
  try {
    end = shardEndOf(start, ctx);
    check(end !== null, "no end comment");
    const marker = readShardMarker(spec);
    words = marker.words;
    args = marker.payload.map((entry) => shardArgument(entry, ctx));
  } catch (error) {
    reportSkipped(`templstack: ${label} skipped`, error);
    return start;
  }

  /**
   * The content's bindings have an owner of their own, a child of the
   * shard's, so disposing the page disposes them and a new render replaces
   * them alone.
   */
  let content = createOwner(ctx.signals, ctx.owner);
  walk(nextSibling(start), end, { ...ctx, owner: content });

  let controller = null; // of the request under way
  let queued = false;
  let loading = false; // the next request is a load or a poll (ctx.loadFetch)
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
  const failure = (short, error) => Object.assign(error, { short });
  const network = (error) => {
    throw failure("network", error);
  };
  ctx.owner.onDispose(() => {
    controller?.abort();
    update();
  });

  // A repeated key is reported once per update, in development, without
  // the key: it is content.
  let repeatedReported = false;
  const repeatedKey = (parent) => {
    if (!ctx.dev || repeatedReported) return;
    repeatedReported = true;
    console.error(`templstack: shard ${name}: keys repeat among the children of a ${localName(parent)} element; they match by position`);
  };
  // What data-templstack-keep does unexpectedly, once per instance.
  let keepReported = false;
  const keepReport = (message) => {
    if (!ctx.dev || keepReported) return;
    keepReported = true;
    console.error(`templstack: shard ${name}: ${message}`);
  };

  /**
   * replace shows the server's new content. sent holds the signal values the
   * request carried, which decide whose value wins for the scope's signals.
   * token is the one of the response's own render, from its X-Templstack-Token
   * header; null when there is none or it is empty. The old content's
   * bindings stop before any node changes; the new content is morphed into
   * the old (morph.js), so elements that match are kept, and bound anew from
   * their new markers, all in this one task. The answer's signal table is
   * taken out of its nodes, never put on the page, and dropped once the new
   * content is bound.
   */
  const replace = (html, sent, token) => {
    const doc = ctx.document ?? ownerDocument(start);
    const [signalTable, nodes] = takeTable(parseHtml(html, doc), token);
    check(between(start, end) !== null, "its end comment was moved");
    const focus = focusIn(start, end);
    content.dispose();
    repeatedReported = false;
    try {
      morph(parentNode(start), start, end, nodes, { repeatedKey, keepReport, token });
    } catch (error) {
      // The morph may have left any mix of old and new nodes: the content is
      // replaced by a fresh parse of the answer.
      console.error(`templstack: shard ${name} could not be updated in place; its content is replaced`, error);
      const old = between(start, end);
      check(old !== null, "its end comment was moved");
      for (const node of old) removeChild(parentNode(start), node);
      for (const node of dropTable(parseHtml(html, doc), token)[1]) insertBefore(parentNode(end), node, end);
    }
    content = createOwner(ctx.signals, ctx.owner);
    const fresh = redeclaration(instance, sent);
    // A signal the visitor changed while the request was under way keeps its
    // value; the bindings of the new content that read it write on their
    // first run where the server rendered another value (readsKept).
    const answerCtx = { ...ctx, owner: content, redeclaration: fresh, token, signalTable };
    walk(nextSibling(start), end, answerCtx);
    // The instance's state no marker referred to is held, and sent back.
    holdScoped(answerCtx, instance);
    releaseTable(signalTable);
    restoreFocus(focus);
    // But the server also built content from the old value that no binding
    // covers: a branch, the rows of a loop, a nested shard's results. So the
    // shard asks again with the current values. A response in which nothing
    // was kept asks nothing, so this ends.
    if (fresh.kept.size > 0) queue();
    return fresh.kept.size === 0;
  };

  /**
   * requestBody is what a request carries now: the arguments and the
   * signals of the instance's scope with their current values.
   */
  const requestBody = () => ({
    instance,
    args: args.map((a) => (a.signal ? [a.id, signalInfo.get(a.signal).typeText, currentEntry(a.signal)] : a.entry)),
    signals: scopedSignals(ctx.signals, instance),
  });
  /**
   * The digest of the content on the page, sent while the values are those
   * it was rendered for (shardDigest.js).
   */
  const digest = shardDigest();

  const send = async () => {
    queued = false;
    // A load is part of showing the page: it does not empty the cache of
    // fetched pages, as a render again does (ctx.loadFetch).
    const fetch = loading ? ctx.loadFetch : ctx.fetch;
    const counted = !loading; // a load or a poll leaves the page's busy mark
    loading = false;
    if (ctx.owner.disposed) return;
    // A newer request carries newer values; the older answer is not wanted.
    controller?.abort();
    const mine = (controller = new AbortController());
    const body = requestBody();
    // A request the server would refuse is not sent: the content stays as it
    // is, and each limit is reported once until a request fits again.
    const { text, problems } = shardLimitProblems(body);
    if (problems.length > 0) {
      controller = null;
      update();
      state.ended("too large");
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
      const response = await post(withDigest(fetch, sent), shardPath + encodeURIComponent(name), text, mine.signal).catch(network);
      status = response.status;
      if (response.status === 400 || response.status === 413) {
        // A superseded request sets nothing, as any superseded answer.
        if (controller !== mine || mine.signal.aborted) return;
        state.ended((failed = `status ${response.status}`));
        // Server and browser limits may drift apart: say it once, clearly.
        if (!refusedReported) console.error(`templstack: shard ${name} (instance ${instance}) refused by the server with status ${response.status}; its content stays as it is (its state may exceed a server limit)`);
        refusedReported = true;
        return;
      }
      if (!response.ok) throw failure(staleAnswer(response) ? staleText : `status ${response.status}`, new Error(`status ${response.status}`));
      const to = redirectOf(response);
      if (to !== null) {
        // The content stays until the destination replaces the page; a
        // superseded answer is ignored, as any is. The shard stays pending
        // until the destination is shown or the page is left.
        if (controller !== mine || mine.signal.aborted) return;
        // A refused destination was reported once; the same answer again
        // is not.
        if (to === refusedTo) return;
        handOver(start, done); // the navigation's mark takes over
        if ((await follow(to, { replace: true, external: true, redirect: true })) === false) refusedTo = to;
        return;
      }
      if (response.status === 204) {
        // The page shows this content already: nothing changes on it.
        if (!unchanged(response, sent)) throw failure("malformed response", new Error("status 204 without the digest sent"));
        if (controller !== mine || mine.signal.aborted) return;
        poll = pollHeaderOf(response);
        state.ended("");
        ok = true;
        return;
      }
      if (mediaType(response) !== "text/html") throw failure("malformed response", new Error(`status ${response.status} without HTML`));
      const html = await response.text().catch(network);
      if (controller !== mine || mine.signal.aborted) return;
      try {
        const token = responseToken(response, name, ctx.dev);
        // A listener of templstack:beforeshard may hold an answer that
        // changes the page (shardHold.js); without a hold it goes on in this
        // task. A held answer stays pending and is dropped as a superseded
        // one when a newer request or the instance's release aborts it.
        const held = sameAsShown(start, html, token) ? null : holdShard(start, name, instance, mine.signal, ctx.dev);
        if (held !== null) {
          await held;
          if (controller !== mine || mine.signal.aborted) return;
        }
        // In a view transition when an element around the shard asked for
        // one (transition.js); the answer may be superseded until it runs.
        const swapped = shardSwap(start, end, html, token, () => {
          if (controller !== mine || mine.signal.aborted) return false;
          // Settled before the new content is bound: its bindings read
          // this instance idle and without the last failure, as the server
          // rendered it. A follow-up request (replace's queue) makes it
          // busy again.
          settled = mine;
          state.ended("");
          update();
          const clean = replace(html, body.signals, token);
          digest.applied(clean ? response : null, () => JSON.stringify(requestBody()));
          replaced = true;
        });
        if (swapped) {
          await swapped;
          if (controller !== mine || mine.signal.aborted) return;
        }
      } catch (error) {
        // A valid answer the browser could not put on the page (its end
        // comment was moved, say): not a malformed response.
        throw failure("update failed", error);
      }
      poll = pollHeaderOf(response);
      state.ended("");
      ok = true;
    } catch (error) {
      // Superseded, or the shard's owner was disposed: nothing to report.
      if (controller !== mine || mine.signal.aborted) return;
      state.ended((failed = error.short ?? "malformed response"));
      console.error(`templstack: shard ${name} failed`, error);
    } finally {
      if (controller === mine) {
        controller = null;
        timing.ended(ok, status, poll);
      }
      update();
      done();
      // Scripts set up what the markup holds (its top-level elements, as
      // they are now), or show the failure, and may ask again from their
      // listener.
      if (replaced && !ctx.owner.disposed) announce(start, "templstack:shard", { name, instance, elements: (between(start, end) ?? []).filter((n) => nodeType(n) === elementNode) });
      if (failed !== null) announceFailure(start, "shard", name, status, failed);
    }
  };

  // queue asks for one request, sent once the bindings of the current update
  // are up to date, with the values it left; several changes make one
  // request, also a refresh followed by a signal write in one handler.
  const sending = { anchor: start, before: (other) => precedes(start, other.anchor), run: () => requests.sent(send()) };
  const queue = () => {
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
    quiet: () => {
      loading = true;
      queue();
    },
    wait: (on) => {
      waiting = on;
      update();
    },
    idle: () => !queued && controller === null,
    underWay: () => !queued && controller !== null,
  });
  // x.refresh() and a procedure's answer reach the instance by its name;
  // a frame of the live connection reaches a live one (live.js).
  joinShard(ctx, name, timing.now);
  if (words.has("live")) joinLive(ctx, start, name, words.get("live"), timing.pushed);

  let first = true;
  own(
    ctx,
    () => {
      for (const a of args) a.signal?.value();
      // The first run only subscribes: the server rendered these values.
      if (first) {
        first = false;
        return;
      }
      timing.changed();
    },
    label,
  );
  timing.bound();
  return end;
};

/**
 * The comment markers and what binds each; a binder returns the node the
 * walk continues after, or nothing for the next sibling.
 */
const commentKinds = [
  [textStart, bindText],
  [effectStart, bindEffect],
  [shardStart, bindShard],
];

/**
 * start binds every marker under root (and on root itself) in document
 * order. table maps script keys to expression lists, as exprs.js exports.
 * options.signals is the signal registry, keyed by the text of each id; pass
 * the one of an earlier owner to share signals with it. options.fetch replaces
 * globalThis.fetch for server requests, options.loadFetch for a deferred
 * shard's load (default: fetch); options.token is the page's token
 * (none or null: no marker counts) and options.dev reports markers that
 * lack it; options.document creates the
 * template that parses a shard's new content (default: the shard comment's
 * document). The markers resolve their references in the signal table of
 * root (signalTable.js), which is taken out of the document before the walk
 * and dropped after it. Returns the owner of the bindings,
 * { signals, dispose() }.
 */
export const start = (root, table, options = {}) => {
  const { signals = new Map(), fetch = (...args) => globalThis.fetch(...args), loadFetch = fetch, document = null, token = null, dev = false } = options;
  const owner = createOwner(signals);
  // procedures holds one procedure object per name for this page, shared by
  // its shards, so all expressions see the same pending and failed state.
  // token is the page's (see readToken in bind.js); dev reports markers
  // without it.
  // page is the page's own owner, whose release aborts its procedure calls.
  // view is the window emitted events are dispatched on (add-app-events);
  // the framework's own events go to the document of root (appEvents.js).
  const signalTable = pageTable(root, token);
  const ctx = { table, signals, owner, page: owner, fetch, loadFetch, document, procedures: new Map(), shards: new Map(), forms: new Map(), token, dev, view: windowOf(root), root, signalTable };
  if (nodeType(root) === elementNode) bindElement(root, ctx);
  walk(firstChild(root), null, ctx);
  // The shards' state no marker referred to is held, and sent back.
  holdScoped(ctx, "");
  releaseTable(signalTable);
  return owner;
};

// ---------------------------------------------------------------------------
// Start-up in the browser. In node there is no document and nothing happens.

/**
 * boot makes document interactive. load(name) imports a module beside this
 * one; tests pass their own. The page's bindings start as soon as the
 * expressions are there; navigation and the development reload come after,
 * each on its own, so a module that fails to load costs only its feature.
 * started marks a document a runtime is working on. A symbol, which the
 * page's elements cannot name, shared by every copy of this module.
 */
const started = Symbol.for("templstack.started");

/**
 * modules are the modules boot loads, each by a literal specifier, so the
 * embed test can see them.
 */
const modules = {
  "exprs.js": () => import("./exprs.js"),
  "navigate.js": () => import("./navigate.js"),
  "pages.js": () => import("./pages.js"),
  "dev.js": () => import("./dev.js"),
  "workerRegister.js": () => import("./workerRegister.js"),
};

export const boot = async (document, load = (name) => modules[name]()) => {
  // A second copy of the runtime (this module under another URL) must not
  // start again: it finds no script of its own, and its navigation would
  // take the links a second time.
  if (document[started]) return null;
  document[started] = true;
  // Every runtime request carries the page's build; one of another build
  // reloads the page (stale.js): through the navigation once installed, so a
  // leave guard asks once and the browser does not ask again; before that,
  // the browser's reload. So does a start-up module that fails to load, the
  // runtime of a deploy that upgraded the framework (reloadForGone), once.
  const view = get(document, "defaultView");
  const reload = async () => reloadPage() ?? (view.location.reload(), true);
  // The page list loads alongside; navigation waits for it on its own and
  // reports a failure.
  const patterns = Promise.resolve()
    .then(() => load("pages.js"))
    .then((module) => module.default);
  patterns.catch(() => reloadForGone(document, reload));
  let table;
  try {
    ({ default: table } = await load("exprs.js"));
  } catch (error) {
    // Without expressions nothing binds: reload, or fail as before.
    if (await reloadForGone(document, reload)) return null;
    throw error;
  }
  // Development mode is announced on the runtime's own script element, as
  // the token, build and head digest are.
  const devIdentity = readDev(document);
  const dev = devIdentity !== null;
  // Navigation's fetched pages are forgotten when a procedure call or a
  // shard request is sent and again when it is answered: it may change what
  // the server renders (a login, a logout).
  let forget = () => {};
  // A multipart form's submission follows its upload (init.onProgress),
  // which only XMLHttpRequest reports (upload.js).
  const transport = (url, init) => (init?.onProgress ? uploadFetch : globalThis.fetch)(url, init);
  const stale = staleFetch(transport, readBuild(document), view, reload);
  const fetch = async (...args) => {
    forget();
    try {
      return await stale(...args);
    } finally {
      forget();
    }
  };
  // A deferred shard's load goes around the forgetting: it changes nothing
  // on the server that a page fetch would not.
  const loadFetch = stale;
  // Until navigate.js installs its navigation, and for good when it fails,
  // a redirect answer or ui.Go loads its destination as a document: the
  // page reacts to input before that module has loaded.
  navigateWith(documentNavigation(document));
  let page = start(document, table, { token: readToken(document), dev, fetch, loadFetch });
  // Storage signals were read while the page was bound (storageState.js):
  // styles may show what they hid until now. A navigation's swap copies the
  // html element's attributes from the new page, so each page marks it.
  const root = get(document, "documentElement");
  const stored = () => root !== null && setAttribute(root, "data-templstack-stored", "");
  stored();
  try {
    const { install, forgetPages } = await load("navigate.js");
    if (forgetPages) forget = () => forgetPages(document);
    // A page reached by navigation is bound like a loaded one, with fresh
    // signals, after the old page's bindings are released. token is the
    // one the destination's document announced. A refresh of the page
    // keeps what the visitor entered into bound controls (carry.js).
    install(
      document,
      (body, token, refresh = false) => {
        const carried = refresh ? carriedValues(page) : null;
        page.dispose();
        page = start(body, table, { token, dev, fetch, loadFetch });
        stored();
        if (carried !== null) applyCarried(page, carried);
      },
      patterns,
    );
  } catch (error) {
    // Links keep working: they load documents, and so do redirects, also
    // when an install that failed half way had set its own navigation. The
    // page reloads once into the served runtime, or stays so.
    navigateWith(documentNavigation(document));
    if (await reloadForGone(document, reload)) return null;
    console.error("templstack: navigation is not available", error);
  }
  // Lets styles and tests tell that the page reacts to input now.
  if (root !== null) setAttribute(root, "data-templstack", "ready");
  // The service worker of ui.ServiceWorker: only a page that announces it
  // loads the module, which registers after the page's load event.
  if (readWorker(document) !== null) {
    load("workerRegister.js").then(
      ({ register }) => register(document, view),
      (error) => console.error("templstack: the service worker is not available", error),
    );
  }
  // Development reload: only a page in development mode loads the module,
  // so a production page never fetches it or opens a connection.
  if (dev) {
    try {
      const { install: watch } = await load("dev.js");
      watch(document, devIdentity);
    } catch (error) {
      console.error("templstack: development reload is not available", error);
    }
  }
  return page;
};

if (typeof document !== "undefined") {
  const go = () => boot(document).catch((error) => console.error("templstack: start failed", error));
  // A module script runs after parsing already; this covers being loaded
  // some other way.
  if (get(document, "readyState") === "loading") listen(document, "DOMContentLoaded", go, { once: true });
  else go();
}
