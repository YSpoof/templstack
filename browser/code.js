// The code of the sections behind middleware (guard-translated-code). The
// expressions of the packages behind a directory's middleware are not in
// exprs.js: they are that directory's code module, code-ID.js beside this
// module, which the server serves only through the middleware. The signal
// table of a page or shard answer names the modules its markers use (member
// m, codeNames in signalTable.js), and nothing of the answer is bound
// before they are loaded: at start-up beside exprs.js, before the swap of a
// navigation in place, before a shard answer replaces content. In
// development the same import loads a page's view (member v, blockPage.js).

import { codeNames, isCodeName } from "./signalTable.js";
import { cappedLimit } from "./policy.js";
import { parseHtml } from "./shardRequest.js";

/**
 * importCode imports the module name the server writes beside this one: a
 * code module, exprs.js or pages.js under their names by their content
 * (readContentName in ownScript.js), or in development a page's view
 * (blockPage.js), each checked against its form first.
 */
export const importCode = (name) => import(new URL(name, import.meta.url));

/** loaders holds the loader of each document a runtime started (installCode). */
const loaders = new WeakMap();

/**
 * codeLimit is how long an import that a shard answer or start-up waits
 * for may take, in milliseconds: an import cannot be aborted, and one that
 * hangs would hold them for good. Past it the import fails with an error
 * whose short is "timeout". A navigation waits within its own bound
 * (navigatePending.js).
 */
export const codeLimit = 30_000;

/**
 * installCode makes the runtime of document load code modules with
 * importModule(name) and merge the expressions each exports into table, the
 * one object every binding of the document looks expressions up in. Each
 * module is imported once per document; one that failed stays failed for
 * the document, so a later answer that names it fails too. A limited
 * wait fails alone, past codeLimit or once its signal aborts: the import
 * goes on, and serves the waits after it, a navigation's included.
 */
export const installCode = (document, table, importModule = importCode) => {
  const loads = new Map(); // name -> what startLoad returned for it
  loaders.set(document, (name, limited, signal, capped) => {
    if (!loads.has(name)) loads.set(name, startLoad(() => importModule(name), table));
    const load = loads.get(name);
    return limited ? withinLimit(name, load, signal, capped) : load.merged;
  });
};

/**
 * startLoad imports a module with load and merges its expressions into
 * table: merged is the promise of that. waits holds the limited waits not
 * yet ended, which one reaction on merged settles, so a wait that ends
 * first (a hung import polled again and again) leaves nothing on merged;
 * null once merged has settled.
 */
const startLoad = (load, table) => {
  const merged = Promise.resolve()
    .then(load)
    .then((module) => {
      Object.assign(table, module.default);
    });
  const state = { merged, waits: new Set() };
  const settle = (how) => (value) => {
    const { waits } = state;
    state.waits = null;
    for (const wait of waits) wait[how](value);
  };
  merged.then(settle("resolve"), settle("reject"));
  return state;
};

/**
 * withinLimit waits for load, the load of the code module name: it rejects
 * with short "timeout" once codeLimit (capped: a test's cap, policy.js
 * capLimits, when shorter) passed, and with signal's reason
 * (signal is optional) once it aborts. Whichever comes first clears the
 * timer and the abort listener.
 */
const withinLimit = (name, load, signal, capped) => {
  if (load.waits === null) return load.merged;
  if (signal?.aborted) return Promise.reject(signal.reason);
  const wait = Promise.withResolvers();
  const end = (how) => (value) => {
    clearTimeout(timer);
    signal?.removeEventListener("abort", aborted);
    load.waits?.delete(waiter);
    wait[how](value);
  };
  const waiter = { resolve: end("resolve"), reject: end("reject") };
  const aborted = () => waiter.reject(signal.reason);
  const ms = capped ? cappedLimit(codeLimit) : codeLimit;
  const timer = setTimeout(() => waiter.reject(Object.assign(new Error(`templstack: the code module ${name} did not load within ${ms} ms`), { short: "timeout" })), ms);
  signal?.addEventListener("abort", aborted);
  load.waits.add(waiter);
  return wait.promise;
};

/**
 * loadCode returns a promise that resolves once the code modules names are
 * loaded for document, and rejects when one fails or, limited, takes more
 * than codeLimit or signal (optional, limited only) aborts, when a name is
 * no code module's (only those are imported: the name keeps the import in
 * the runtime directory) or when no runtime installed a loader; null when
 * names is empty, so an answer without guarded code waits for nothing.
 * Only a shard answer's wait is capped (capped, loadAnswerCode): start-up's
 * and a navigation's are not a timeout the page sees.
 */
export const loadCode = (document, names, limited = true, signal = undefined, capped = false) => {
  if (names.length === 0) return null;
  const loadOne = loaders.get(document);
  const bad = names.find((name) => !isCodeName(name));
  if (bad !== undefined) return Promise.reject(new Error(`templstack: ${JSON.stringify(bad)} names no code module`));
  if (loadOne === undefined) return Promise.reject(new Error("templstack: no runtime loads code modules in this document"));
  return Promise.all(names.map((name) => loadOne(name, limited, signal, capped)));
};

/**
 * loadPageCode is loadCode of the modules that the signal table under
 * nodes, a navigation's destination with token, names: within the
 * navigation's own bound, without codeLimit.
 */
export const loadPageCode = (document, nodes, token) => loadCode(document, codeNames(nodes, token), false);

/**
 * loadAnswerCode is loadCode of the modules that the signal table of a
 * shard answer names: html is its text, token its token, doc the document
 * that parses it, signal the request's, whose abort ends the wait. Only a
 * text that holds `"m":[` is parsed for it: the server writes the member
 * so whenever it names a module. Its wait is the one a test's cap covers.
 */
export const loadAnswerCode = (doc, html, token, signal) => loadCode(doc, html.includes('"m":[') ? codeNames(parseHtml(html, doc), token) : [], true, signal, true);

/**
 * buildProbe is the code name the server reserves for refusedCode: no
 * module has it, and its 404, before any middleware, is the only one that
 * names the server's build; every other unknown name answers as a refused
 * one, without it.
 */
const buildProbe = "code-000000000000000000000000.js";

/**
 * refusedCode returns the failure to report when the code module name,
 * which failed to load at start-up on a page of build, was refused by its
 * middleware, so that no reload brings it; null when a reload may help.
 * Two probes, HEAD each: buildProbe in this runtime directory, which the
 * server answers 404 with its build; only when that build is the page's,
 * the module's own address, through its chain, decided by status alone. A
 * refusal is an answer there neither 2xx (a transient failure) nor 5xx (a
 * failing middleware), a redirect included. No answer, another build or
 * none is a deploy or the network.
 */
export const refusedCode = async (name, build, cause) => {
  const head = (file) => fetch(new URL(file, import.meta.url), { method: "HEAD", cache: "no-store", redirect: "manual", credentials: "same-origin" });
  try {
    const known = await head(buildProbe);
    if (build === null || known.headers.get("X-Templstack-Page") !== build) return null;
    const { status } = await head(name);
    if ((status >= 200 && status < 300) || status >= 500) return null;
  } catch {
    return null;
  }
  return new Error(`templstack: the code module ${name} was refused by its middleware; a page that needs no code is served with csr=false (docs/middlewarecode.md)`, { cause });
};
