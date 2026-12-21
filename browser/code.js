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
import { parseHtml } from "./shardRequest.js";

/**
 * importCode imports the module name the server writes beside this one: a
 * code module, exprs.js or pages.js under their names by their content
 * (readContentName in bind.js), or in development a page's view
 * (blockPage.js), each checked against its form first.
 */
export const importCode = (name) => import(new URL(name, import.meta.url));

/** loaders holds the loader of each document a runtime started (installCode). */
const loaders = new WeakMap();

/**
 * installCode makes the runtime of document load code modules with
 * importModule(name) and merge the expressions each exports into table, the
 * one object every binding of the document looks expressions up in. Each
 * module is imported once per document; one that failed stays failed for
 * the document, so a later answer that names it fails too.
 */
export const installCode = (document, table, importModule = importCode) => {
  const loads = new Map(); // name -> the promise of its merge
  loaders.set(document, (name) => {
    if (!loads.has(name)) {
      const merged = Promise.resolve()
        .then(() => importModule(name))
        .then((module) => {
          Object.assign(table, module.default);
        });
      loads.set(name, merged);
    }
    return loads.get(name);
  });
};

/**
 * loadCode returns a promise that resolves once the code modules names are
 * loaded for document, and rejects when one fails, when a name is no code
 * module's (only those are imported: the name keeps the import in the
 * runtime directory) or when no runtime installed a loader; null when names
 * is empty, so an answer without guarded code waits for nothing.
 */
export const loadCode = (document, names) => {
  if (names.length === 0) return null;
  const load = loaders.get(document);
  const bad = names.find((name) => !isCodeName(name));
  if (bad !== undefined) return Promise.reject(new Error(`templstack: ${JSON.stringify(bad)} names no code module`));
  if (load === undefined) return Promise.reject(new Error("templstack: no runtime loads code modules in this document"));
  return Promise.all(names.map(load));
};

/**
 * loadPageCode is loadCode of the modules that the signal table under
 * nodes, a page's with token, names.
 */
export const loadPageCode = (document, nodes, token) => loadCode(document, codeNames(nodes, token));

/**
 * loadAnswerCode is loadCode of the modules that the signal table of a
 * shard answer names: html is its text, token its token, doc the document
 * that parses it. Only a text that holds `"m":[` is parsed for it: the
 * server writes the member so whenever it names a module.
 */
export const loadAnswerCode = (doc, html, token) => loadCode(doc, html.includes('"m":[') ? codeNames(parseHtml(html, doc), token) : []);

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
