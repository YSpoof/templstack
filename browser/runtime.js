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
import { call, commentNode, elementNode, firstChild, get, insertBefore, isHtmlNoscript, listen, localName, nextSibling, nodeType, ownerDocument, parentNode, removeChild, setAttribute, textNode } from "./dom.js";
import { bindElement, readBuild, readContentName, readDev, readTimeCap, readToken, readWorker } from "./bind.js";
import { bindEffect } from "./effectMarker.js";
import { announce, announceContent, documentOf, windowOf } from "./appEvents.js";
import { markCurrent, markLinks, shownUrl } from "./current.js";
import { addressForms } from "./formMarker.js";
import { observeLink } from "./prefetch.js";
import { readShardMarker } from "./shardMarker.js";
import { staticKept } from "./keep.js";
import { parseHtml, shardArgument } from "./shardRequest.js";
import { joinShard } from "./shardRefresh.js";
import { shardSend } from "./shardSend.js";
import { joinLive } from "./live.js";
import { reloadForGone, staleFetch } from "./stale.js";
import { uploadFetch } from "./upload.js";
import { createOwner } from "./reactive.js";
import { bind, check, holdScoped, own, readsKept, redeclaration } from "./wire.js";
import { applyCarried, carriedValues } from "./carry.js";
import { adoptUploads, codeNames, dropTable, pageTable, releaseTable, reportSkipped, takeTable } from "./signalTable.js";
import { importCode, installCode, loadCode, refusedCode } from "./code.js";
import { capLimits } from "./policy.js";
import { between, rerender } from "./rerender.js";
import { bindBlock, blockStart, checkView, markup, pageComments } from "./block.js";
import { bindRegion, keepShard, regionMarker, regionOf, startRegion } from "./region.js";
import { fillResources, resourceCache } from "./resource.js";
import { bindTableKeys } from "./urlState.js";
import { bindRows } from "./blockRows.js";

export { computed, effect, runLimit, signal } from "./reactive.js";
export { safeUrl } from "./bind.js";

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
 * point at the page on screen (current.js), but while ctx.marking.later:
 * start marks a page's links once it is bound. A page without its token
 * gets no mark, as it gets no binding. Links fetched ahead once visible are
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
      if (ctx.token !== null && !ctx.marking?.later) markCurrent(node, pass);
      observeLink(node, ctx.owner);
      walk(firstChild(node), null, ctx, pass);
      continue;
    }
    if (nodeType(node) !== commentNode) continue;
    for (const [prefix, bindMarker] of commentKinds) {
      if (!node.data.startsWith(prefix)) continue;
      const spec = commentMarker(node, prefix, ctx);
      if (spec !== null) node = bindMarker(node, spec, ctx, pass) ?? node;
      break;
    }
  }
};

// ---------------------------------------------------------------------------
// Shards: parts of the page the server renders again when a signal among
// their arguments changes (design decision 3 of add-server-calls).

const shardStart = "ts# ";
const shardEnd = "/ts#";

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
   * header; null when there is none or it is empty. stamp is resourceStamp
   * when the request was sent (resource.js). The old content's
   * bindings stop before any node changes; the new content is morphed into
   * the old (morph.js), so elements that match are kept, and bound anew from
   * their new markers, all in this one task. The answer's signal table is
   * taken out of its nodes, never put on the page, and dropped once the new
   * content is bound.
   */
  const replace = (html, sent, token, stamp) => {
    const doc = ctx.document ?? ownerDocument(start);
    const [signalTable, nodes] = takeTable(parseHtml(html, doc, parentNode(start)), token);
    try {
      return show(nodes, signalTable, sent, token, () => dropTable(parseHtml(html, doc, parentNode(start)), token)[1], stamp);
    } finally {
      releaseTable(signalTable);
    }
  };

  /**
   * show is replace once the answer is parsed: nodes and their
   * signalTable; again() gives the nodes once more, for a morph that
   * failed; stamp is replace's, or undefined for content of a page shown
   * now (fillResources). Every new content passes here, so a layout's instance notes
   * that its content is no longer the one its page was rendered with
   * (region.js).
   */
  const show = (nodes, signalTable, sent, token, again, stamp) => {
    check(between(start, end) !== null, "its end comment was moved");
    kept?.replaced();
    repeatedReported = false;
    const fresh = redeclaration(instance, sent);
    rerender({
      start,
      end,
      nodes,
      content,
      ctx,
      adopt: (owner) => (content = owner),
      label,
      fresh: again,
      options: { repeatedKey, keepReport, token },
      bind: (owner) => {
        // A signal the visitor changed while the request was under way keeps
        // its value; the bindings of the new content that read it write on
        // their first run where the server rendered another value (readsKept).
        const answerCtx = { ...ctx, owner, redeclaration: fresh, token, signalTable };
        // The answer's resource results come first: its bindings read them.
        fillResources(answerCtx, signalTable, stamp);
        walk(nextSibling(start), end, answerCtx);
        // The instance's state no marker referred to is held, and sent back.
        holdScoped(answerCtx, instance);
      },
    });
    // But the server also built content from the old value that no binding
    // covers: a branch, the rows of a loop, a nested shard's results. So the
    // shard asks again with the current values. A response in which nothing
    // was kept asks nothing, so this ends.
    if (fresh.kept.size > 0) queue();
    return fresh.kept.size === 0;
  };

  const elements = () => (between(start, end) ?? []).filter((n) => nodeType(n) === elementNode);
  const { queue, timing, ride, forget, underWay, cancel, failedNext } = shardSend({
    ctx,
    name,
    instance,
    label,
    start,
    end,
    words,
    args,
    replace,
    elements,
  });
  // x.refresh() and a procedure's answer reach the instance by its name;
  // a frame of the live connection reaches a live one (live.js).
  joinShard(ctx, name, timing.now, ride);
  const live = words.has("live") ? joinLive(ctx, start, name, words.get("live"), timing.pushed) : null;
  // An instance of the layouts, which a navigation that replaces the page
  // region alone keeps: it gets the answer's content, or asks again, when
  // its own is no longer the one the frame was rendered with (region.js).
  // The answer's content is shown as an answer of its own would be, with
  // nothing sent: the values the visitor gave the instance's signals stay,
  // and where they differ from the server's one request follows. A request
  // under way would land an older render over it: it is cancelled. A live
  // instance asks again when the destination names another generation.
  const kept = keepShard(ctx, {
    name,
    instance,
    start,
    live,
    busy: underWay,
    apply: (nodes, signalTable, token) => {
      cancel();
      place(nodes, signalTable, token, () => (timing.now(), []));
    },
    // Asks again; fallback, the destination's own content of the instance
    // (its placeholder), replaces what is shown if that request fails.
    renew: (fallback) => {
      failedNext(fallback && (() => place(fallback.nodes, fallback.signalTable, fallback.token, () => [])));
      timing.now();
    },
  });

  /**
   * place shows content of a page's answer without a request of its own,
   * and tells scripts as a shard's answer does (templstack:shard).
   */
  const place = (nodes, signalTable, token, again) => {
    forget();
    show(nodes, signalTable, {}, token, again);
    const shown = elements();
    announce(start, "templstack:shard", { name, instance, elements: shown });
    announceContent(start, "shard", shown, { name, instance });
  };

  let first = true;
  own(
    ctx,
    () => {
      for (const a of args) a.signal?.value();
      // The first run only subscribes: the content shown was rendered for
      // these values, unless, in a new page region, an argument's browser
      // value differs from the one the region's render declared (a State a
      // render-key navigation kept: wire.js decodeSignal, regionState.js
      // carryKept): then it asks once. A deferred or lazy instance's own
      // load carries the values it has; in a shard rendered again, the
      // shard's own follow-up asks instead.
      if (first) {
        first = false;
        const r = ctx.redeclaration;
        if (!r?.region || words.has("defer") || words.has("lazy") || !args.some((a) => r.kept.has(a.signal))) return;
      }
      timing.changed();
    },
    label,
  );
  timing.bound();
  return end;
};

/**
 * keepRegion keeps the markup of the page region that starts at start as
 * the server wrote it, before the walk binds it, for the development check
 * of the page's view (ctx.viewCheck, start); the first region only.
 */
const keepRegion = (start, ctx) => {
  const check = ctx.viewCheck;
  if (check === undefined || check.start !== null) return;
  let end = nextSibling(start);
  while (end !== null && !isEnd(end, `/${regionMarker}`, ctx)) end = nextSibling(end);
  if (end !== null) Object.assign(check, { start, server: markup(between(start, end), pageComments) });
};

/**
 * The comment markers and what binds each; a binder returns the node the
 * walk continues after, or nothing for the next sibling.
 */
const commentKinds = [
  [textStart, bindText],
  [effectStart, bindEffect],
  [shardStart, bindShard],
  [blockStart, (start, spec, ctx) => bindBlock(start, spec, ctx, walk)],
  [
    `${regionMarker} `,
    (start, spec, ctx) => {
      keepRegion(start, ctx);
      return bindRegion(start, ctx, walk);
    },
  ],
  ["ts%r ", (anchor, spec, ctx, pass) => bindRows(anchor, ctx, walk, pass)],
];

/**
 * start binds every marker under root (and on root itself) in document
 * order. table maps script keys to expression lists, as exprs.js exports.
 * options.signals is the signal registry, keyed by the text of each id; pass
 * the one of an earlier owner to share signals with it. options.fetch replaces
 * globalThis.fetch for server requests, options.loadFetch for a deferred
 * shard's load and resource requests (default: fetch); options.token is the page's token
 * (none or null: no marker counts) and options.dev reports markers that
 * lack it; options.document creates the
 * template that parses a shard's new content (default: the shard comment's
 * document). The markers resolve their references in the signal table of
 * root (signalTable.js), which is taken out of the document before the walk
 * and dropped after it; options.live is the list of live values the @N
 * payloads name, of a root a page view rendered (blockRender.js), none for
 * the server's markup. In development (options.dev), with options.importView,
 * the import of a module beside the runtime, a page whose table names its
 * view (member v) is checked against its region once bound (blockPage.js).
 * Returns the owner of the bindings,
 * { signals, dispose() }.
 */
export const start = (root, table, options = {}) => {
  const { signals = new Map(), fetch = (...args) => globalThis.fetch(...args), loadFetch = fetch, document = null, token = null, dev = false, live, importView = null } = options;
  const owner = createOwner(signals);
  // procedures holds one procedure object per name for this page, shared by
  // its shards, so all expressions see the same pending and failed state.
  // token is the page's (see readToken in bind.js); dev reports markers
  // without it.
  // page is the page's own owner, whose release aborts its procedure calls.
  // view is the window emitted events are dispatched on (add-app-events);
  // the framework's own events go to the document of root (appEvents.js).
  // resources is the page's cache of resource results (resource.js), filled
  // from the table before the walk; its requests change nothing on the
  // server, so they keep navigation's fetched pages, as a load does.
  const signalTable = pageTable(root, token);
  adoptUploads(signalTable);
  // In development, the check of the page's view takes the region's markup
  // as the walk meets it (keepRegion), and runs once the page is bound.
  const viewCheck = dev && importView !== null && signalTable.view !== null ? { view: signalTable.view, start: null, server: null } : undefined;
  // marking.later holds the walk's marks back while the page is bound.
  const marking = { later: true };
  const ctx = { marking, table, signals, owner, page: owner, fetch, loadFetch, document, procedures: new Map(), shards: new Map(), forms: new Map(), resources: resourceCache(owner, root, loadFetch), token, dev, view: windowOf(root), root, signalTable, live, viewCheck };
  try {
    fillResources(ctx, signalTable);
    bindTableKeys(ctx); // render keys no marker reads outside the region (urlState.js)
    if (nodeType(root) === elementNode) bindElement(root, ctx);
    walk(firstChild(root), null, ctx);
    // The shards' state no marker referred to is held, and sent back: also
    // the render keys of a region the walk skipped (region.js), as the page's.
    holdScoped(ctx, "");
  } finally {
    // The links are marked once every key of the page is bound, in one pass:
    // one before the element or the region that binds its key (a layout's
    // header before the page's pager) is marked as a region swap marks it.
    // Also when the start failed half way: the links of what is bound are
    // marked, and the contexts copied from ctx (shard answers, rows, blocks,
    // regions) mark theirs again.
    marking.later = false;
    // A marking that fails on a half-bound page is logged: thrown here, it
    // would replace the error of the start.
    try {
      const shown = documentOf(root);
      // A form in an element the page before kept (keepPage.js) holds its
      // address.
      if (token !== null && shown !== null) addressForms(shown, shownUrl(shown));
      if (token !== null) markLinks(root);
    } catch (error) {
      console.error("templstack: the links of the page were not marked", error);
    }
  }
  releaseTable(signalTable);
  if (viewCheck !== undefined && regionOf(documentOf(root))?.start === viewCheck.start) checkView(ctx, viewCheck, importView);
  return owner;
};

/**
 * startPageRegion binds region, the page region a navigation showed in
 * document in place of the one on screen (navigateSwap.js swapRegion: its
 * comments and the destination's signal table), whose render announced
 * token: the old region's bindings are released, the layouts' stay
 * (region.js), and the cache takes the region's resource results before
 * its bindings run. Returns the new region's owner.
 */
export const startPageRegion = (document, region, token) => {
  // The region shown: its table's words of direct uploads are the page's.
  adoptUploads(region.signalTable);
  return startRegion(document, region, token, (first, stop, ctx) => {
    // The region's resource results come first: its bindings read them.
    // Those refreshed since the page was fetched keep their refresh's. A
    // region the browser rendered had them before its render, and binds its
    // URL state, storage and snapshot signals first (blockIsland.js).
    if (region.view === undefined) fillResources(ctx, ctx.signalTable, region.stamp);
    else region.view.bind(ctx);
    walk(first, stop, ctx);
  });
};

// ---------------------------------------------------------------------------
// Start-up in the browser. In node there is no document and nothing happens.

/**
 * boot makes document interactive. load(name) imports a module beside this
 * one, a code module too; tests pass their own. The page's bindings start
 * as soon as the expressions are there, exprs.js and the code modules the
 * page names; navigation and the development reload come after,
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

/**
 * loader returns the load of document's boot: exprs.js and pages.js under
 * the names by their content the page announces (readContentName), through
 * importModule, the import of a code module; without such a name, and for
 * every other module of modules, by its literal specifier; any other name
 * is a code module's.
 */
export const loader =
  (document, importModule = importCode) =>
  (name) => {
    const named = readContentName(document, name);
    if (named !== null) return importModule(named);
    return Object.hasOwn(modules, name) ? modules[name]() : importModule(name);
  };

export const boot = async (document, load = loader(document)) => {
  // A second copy of the runtime (this module under another URL) must not
  // start again: it finds no script of its own, and its navigation would
  // take the links a second time.
  if (document[started]) return null;
  document[started] = true;
  // A test's cap of the limit timers (uitest.CapTimeLimits), read once.
  capLimits(readTimeCap(document));
  // Every runtime request carries the page's build; one of another build
  // reloads the page (stale.js): through the navigation once installed, so a
  // leave guard asks once and the browser does not ask again; before that,
  // the browser's reload. So does a start-up module that fails to load, the
  // runtime of a deploy that upgraded the framework (reloadForGone), once.
  const view = get(document, "defaultView");
  const reload = async () => reloadPage() ?? (view.location.reload(), true);
  // The page list loads alongside; navigation waits for it on its own and
  // reports a failure.
  const list = Promise.resolve().then(() => load("pages.js"));
  const patterns = list.then((module) => module.default);
  patterns.catch(() => reloadForGone(document, reload));
  // The pages whose views navigation renders in the browser (pages.js
  // views): none under ui.ServerNavigation, and navigation then loads
  // nothing for them (navigatePage.js). A page list that failed to load
  // names none; its failure is the list's.
  const views = list.then(
    (module) => module.views ?? null,
    () => null,
  );
  // The code modules the page names load beside exprs.js, into one table
  // (code.js).
  const table = {};
  installCode(document, table, load);
  const token = readToken(document);
  const names = codeNames([document], token);
  const [exprs, ...code] = await Promise.allSettled([load("exprs.js"), ...names.map((name) => loadCode(document, [name]))]);
  const failed = code.findIndex((result) => result.status === "rejected");
  if (exprs.status === "rejected" || failed >= 0) {
    // Without expressions nothing binds: reload, or fail as before. A code
    // module that the server of the page's build refuses at its address
    // (refusedCode) fails at once: no reload brings it.
    const error = exprs.status === "rejected" ? exprs.reason : code[failed].reason;
    const refused = exprs.status === "fulfilled" && (await refusedCode(names[failed], readBuild(document), error));
    if (refused) throw refused;
    if (await reloadForGone(document, reload)) return null;
    throw error;
  }
  Object.assign(table, exprs.value.default);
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
  let page = start(document, table, { token, dev, fetch, loadFetch, importView: load });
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
    // keeps what the visitor entered into bound controls (carry.js). A
    // destination of the same frame brings its region alone (region, with
    // its signal table): the region is bound again, the layouts stay.
    install(
      document,
      (body, token, refresh = false, region = null) => {
        const carried = refresh ? carriedValues(page) : null;
        if (region === null) {
          page.dispose();
          page = start(body, table, { token, dev, fetch, loadFetch });
        } else startPageRegion(document, region, token);
        stored();
        if (carried !== null) applyCarried(page, carried);
      },
      patterns,
      { views, importView: load },
    );
    // An ssr=false page (pages.js csr) comes with its region empty: the
    // browser renders it before it is ready (bootView.js, loaded for it
    // alone), else the server navigation of the same URL does.
    const region = regionOf(document);
    const csr = await list.then((module) => module.csr?.length > 0, () => false);
    if (csr && region !== null && nextSibling(region.start) === region.end) {
      await load("bootView.js").then(({ bootView }) => bootView(document, list), () => follow(Object.assign(new URL(view.location.href), { hash: "" }), { replace: true }));
    }
  } catch (error) {
    // Links keep working: they load documents, and so do redirects, also
    // when an install that failed half way had set its own navigation. The
    // page reloads once into the served runtime, or stays so.
    navigateWith(documentNavigation(document));
    if (await reloadForGone(document, reload)) return null;
    console.error("templstack: navigation is not available", error);
  }
  // Lets styles, tests and the page's own scripts tell that the page reacts
  // to input now: the attribute, and templstack:ready once per document.
  if (root !== null) setAttribute(root, "data-templstack", "ready");
  announce(document, "templstack:ready");
  announceContent(document, "ready", [get(document, "body")].filter(Boolean));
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
