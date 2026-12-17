// View navigation (design-views-navigate.md section 2): a navigation in
// place to a page whose view module is loaded renders the page in the
// browser. It sends one request, as a server navigation does: the page data
// request with the reads of the page (the view module's reads), the frame
// digest and the visitor tag on screen. The server answers the frame
// document with an empty page region and the reads' results
// (X-Templstack-View: 1), which the view fills (blockNavigate.js
// renderView) before today's swap shows it; or, when the frame or the
// visitor differ, the full page, shown as a server navigation's. Anything
// the browser cannot do ends in the server navigation of the same URL, and
// marks the route so the next one goes there at once. navigatePage.js loads
// this module only for a page list that names views (pages.js views):
// an application of server navigations (ui.ServerNavigation) never loads
// it.

import { loadCode } from "./code.js";
import { matchesPage } from "./navigateRules.js";
import { isCodeName } from "./signalTable.js";
import { regionOf } from "./region.js";
import { check, decodeValue, encodeArgument, isIntText, lookup } from "./wire.js";
import { navigateHeaders } from "./navigateFetch.js";
import { renderView, setOf } from "./blockNavigate.js";
import { resourceName } from "./resource.js";
import { markup, pageComments } from "./block.js";

/** viewName matches a view module's name; its group is the module's key. */
const viewName = /^view-([0-9a-f]{24})\.js$/;

const segmentsOf = (path) => (path === "/" ? [] : path.slice(1).split("/"));

/**
 * segmentValue returns the escaped path segment decoded as the generated
 * readers read a string (templstackString, templstackRest): a strict
 * decodeURIComponent, then refused when empty, "." or "..", or holding a
 * slash, a backslash or a NUL; null when refused.
 */
const segmentValue = (escaped) => {
  let value;
  try {
    value = decodeURIComponent(escaped);
  } catch {
    return null;
  }
  return value === "" || value === "." || value === ".." || /[/\\\0]/.test(value) ? null : value;
};

/**
 * readParam returns the value of a path parameter of kind ("string",
 * "int" or "[]string") from escaped, its segment as the address writes it
 * (for "[]string" the segments a final {...} covers, joined by slashes), in
 * the form a payload carries it: a string, an int's canonical text, a list
 * of strings. null when the server's reader would refuse it, or when the
 * browser is not sure it would not: the server navigation runs then.
 * browser/testdata/params.json pins it against the generated readers.
 */
export const readParam = (kind, escaped) => {
  switch (kind) {
    case "string":
      return segmentValue(escaped);
    case "int":
      return isIntText(escaped) ? escaped : null;
    case "[]string": {
      if (escaped === "") return [];
      const values = escaped.split("/").map(segmentValue);
      return values.includes(null) ? null : values;
    }
  }
  return null;
};

/**
 * kindOf names the parameter kind of a wildcard of a pattern ("{}" or
 * "{...}") with capture type type, or null for a pair the browser does not
 * read.
 */
const kindOf = (wildcard, type) => {
  if (wildcard === "{}" && type.kind === "t") return "string";
  if (wildcard === "{}" && type.kind === "i") return "int";
  if (wildcard === "{...}" && type.kind === "slice" && type.element.kind === "t") return "[]string";
  return null;
};

/**
 * readParams returns the parameters of pathname, a path pattern decides,
 * read by types, the capture types of the view's parameters in pattern
 * order; null when one is refused or the types do not fit the pattern.
 */
export const readParams = (pattern, pathname, types) => {
  const want = segmentsOf(pattern);
  const have = segmentsOf(pathname);
  const escaped = [];
  want.forEach((part, i) => {
    if (part === "{}") escaped.push([part, have[i]]);
    else if (part === "{...}") escaped.push([part, have.slice(i).join("/")]);
  });
  if (escaped.length !== types.length) return null;
  const values = escaped.map(([wildcard, text], i) => readParam(kindOf(wildcard, types[i]), text));
  return values.includes(null) ? null : values;
};

/**
 * viewModule checks the module of the view name and returns { key, entry,
 * handles, code, reads, types, params }: its expression table entry under
 * key, the payloads of its handles, the code module its markers need (or
 * null), the function of the page's parameters that lists its reads (null
 * for a view that navigates through the server), the capture types, and
 * those of its parameters, the captures before the handles.
 */
const viewModule = (name, module) => {
  const key = viewName.exec(name)[1];
  const { default: entry, handles = [], code = null, reads } = module;
  if (!Array.isArray(handles) || (code !== null && !isCodeName(code)) || (reads !== null && typeof reads !== "function")) throw new Error(`${name} is no page view`);
  const [, types] = lookup(`${key}.0`, { [key]: [entry] });
  if (types.length < handles.length) throw new Error(`${name} has more handles than captures`);
  return { key, entry, handles, code, reads, types, params: types.slice(0, types.length - handles.length) };
};

/**
 * readsOf returns the reads of the page of module with params, its
 * parameters as readParams gives them: each set the module's reads list
 * for them, as [NAME, ARGS], once. A read [K, ARGS] names the capture K,
 * a resource handle; NAME is its name, ARGS encoded as the resource cache
 * keys a set (resource.js), so the request names what the render reads.
 */
const readsOf = ({ reads, types, params: kinds, handles }, params) => {
  const payload = [...params, ...handles];
  const sets = new Map();
  for (const [k, args] of reads(...params.map((value, i) => decodeValue(kinds[i], value)))) {
    check(Number.isInteger(k) && types[k]?.kind === "resource" && Array.isArray(args), () => `a read of capture ${JSON.stringify(k)}, no resource`);
    const name = resourceName(payload[k]);
    const encoded = args.map(encodeArgument);
    sets.set(setOf(name, encoded), [name, encoded]);
  }
  return sets;
};

/**
 * createViews returns the view navigation of document: list is the page
 * list, views the pages.js export views (pattern -> view module name),
 * build the program's, shown() the frame digest, visitor tag and head
 * digest of the page on screen ({ frame, visitor, head }), pageStamp and readAnswer
 * navigateFetch.js's, regionSwap(parsed, stamp) navigatePage.js's,
 * prefetched(url) prefetch.js's, importView(name) the import of a module
 * beside the runtime, dev whether failures are reported.
 *
 * - fetch(url, signal) is null when the navigation to url goes through the
 *   server, else a promise of its answer as fetchPage gives one, which
 *   holds view { key, payload, pattern, listed } for a frame document to
 *   render, listed the sets the request named. Its module not loaded yet,
 *   it starts the load and goes to the server; so does a navigation whose
 *   parameter the browser does not read, and one to a page fetched ahead.
 * - render(parsed, page, signal) renders page, a view answer, into parsed,
 *   as parseReady gave it, and returns parsed with view { prepared, live,
 *   nodes, pattern, copy } (blockNavigate.js renderView; in development
 *   copy is the markup of the nodes before they are bound, else null) and
 *   region, its region swap. Without one (the frame on screen changed
 *   meanwhile) the render is released and the view fails; the prepared
 *   region is released too when signal aborts before show shows it
 *   (view.shown).
 * - prepare(attempt, signal) returns attempt(true), the navigation's
 *   preparation by the view, or, when the browser could not render it (an
 *   error marked viewFailed), attempt(false), by the server.
 * - check(view, url), once a view rendered for url is shown: in
 *   development, the first view navigation to each route of the document
 *   is checked against the server's render (navigateCheck.js, loaded
 *   then); nothing in production.
 *
 * A failure after the request marks the route of its pattern for the
 * server and reports it in development; a miss of a read refreshed
 * meanwhile, or a network error, sends that navigation alone there.
 */
export const createViews = (document, { list, views, build, shown, pageStamp, readAnswer, regionSwap, prefetched, importView, dev = false }) => {
  const failed = new Set();
  // Each view pattern, with the page list where it alone is a page: a path
  // that list matches is one the pattern decides (navigateRules.js).
  const named = Object.entries(views).flatMap(([pattern, name]) => (list.includes(pattern) && viewName.test(name) ? [[pattern, name, list.map((p) => (p === pattern ? p : `!${p.replace(/^!/, "")}`))]] : []));
  const modules = new Map(); // view name -> its checked module, null while it loads
  const checked = new Set(); // the patterns whose first view navigation was checked (development)

  const serverOnce = (pattern, why, cause) => Object.assign(new Error(`page ${pattern} ${why}; the server renders it`, { cause }), { viewFailed: true });
  const fail = (pattern, why, cause) => {
    failed.add(pattern);
    const error = serverOnce(pattern, why, cause);
    if (dev) console.error(`templstack: ${error.message}`, cause ?? "");
    return error;
  };

  /**
   * ready returns the checked module of name once it and its code module
   * are loaded, else null, starting the load once. One that fails marks
   * the route of pattern.
   */
  const ready = (pattern, name) => {
    if (modules.has(name)) return modules.get(name);
    modules.set(name, null);
    Promise.resolve()
      .then(() => importView(name))
      .then(async (module) => {
        const checked = viewModule(name, module);
        await loadCode(document, checked.code === null ? [] : [checked.code]);
        modules.set(name, checked);
      })
      .catch((error) => fail(pattern, "has no view module", error));
    return null;
  };

  const fetchView = (url, signal) => {
    const region = regionOf(document);
    const pathname = url.pathname;
    // A page fetched ahead is the server's navigation, under way already.
    if (region === null || (pathname !== "/" && pathname.endsWith("/")) || prefetched(url)) return null;
    const found = named.find(([pattern, , alone]) => !failed.has(pattern) && matchesPage(pathname, alone));
    if (found === undefined) return null;
    const [pattern, name] = found;
    const module = ready(pattern, name);
    if (module === null) return null;
    if (module.reads === null) {
      fail(pattern, "has a view whose reads are not known before rendering");
      return null;
    }
    // A parameter the browser does not read sends this URL alone to the
    // server: the route's next one is tried again.
    const params = readParams(pattern, pathname, module.params);
    if (params === null) return null;
    let reads;
    try {
      reads = readsOf(module, params);
    } catch (error) {
      fail(pattern, "did not list its reads", error);
      return null;
    }
    region.parent.table[module.key] ??= [module.entry];
    return post(url, signal, { key: module.key, payload: [...params, ...module.handles], pattern, listed: new Set(reads.keys()) }, [...reads.values()]);
  };

  /**
   * post sends the page data request of a navigation to url with reads
   * (design-views-navigate.md 2.1). An answer that is no page of this build
   * (a refusal of a POST by middleware, a 404 of a route without a view)
   * fails the view; any other is read as fetchPage reads a page's. A
   * network error sends this navigation alone to the server.
   */
  const post = async (url, signal, view, reads) => {
    const stamp = pageStamp();
    const { frame, visitor } = shown();
    let response;
    try {
      response = await fetch(url, {
        method: "POST",
        headers: {
          ...navigateHeaders(null),
          "Content-Type": "application/json",
          "X-Templstack-Request": "1",
          "X-Templstack-Data": "1",
          "X-Templstack-Frame": frame ?? "",
          "X-Templstack-Visitor": visitor ?? "",
          "X-Templstack-Page": build,
        },
        body: JSON.stringify(reads),
        credentials: "same-origin",
        redirect: "manual",
        signal,
      });
    } catch (error) {
      // Offline, say: the GET, which a service worker may answer, follows.
      if (signal?.aborted) throw error;
      throw serverOnce(view.pattern, "could not be asked for", error);
    }
    if (response.type !== "opaqueredirect" && response.headers.get("X-Templstack-Page") !== build) {
      response.body?.cancel()?.catch(() => {});
      throw fail(view.pattern, `was refused (${response.status})`);
    }
    const page = await readAnswer(response, url, null, stamp);
    return response.headers.get("X-Templstack-View") === "1" && page.text !== undefined ? { ...page, view } : page;
  };

  const render = (parsed, page, signal) => {
    const { key, payload, pattern, listed } = page.view;
    let view;
    try {
      const rendered = renderView(document, parsed, key, payload, page.stamp, listed);
      view = { ...rendered, pattern, copy: dev ? markup(rendered.nodes, pageComments) : null };
    } catch (error) {
      // A read its reads did not list is the generator's defect: said once.
      if (error.unlisted) throw fail(pattern, `has a view that ${error.message}`);
      // A transient miss: this navigation alone goes to the server.
      if (error.refreshed) throw serverOnce(pattern, "missed a read refreshed meanwhile", error);
      throw fail(pattern, "did not render", error);
    }
    const region = regionSwap({ ...parsed, view }, page.stamp);
    const drop = () => view.shown || view.prepared.owner.dispose();
    if (region === null || signal?.aborted) drop();
    if (region === null) throw fail(pattern, "has another frame than the page on screen");
    signal?.addEventListener("abort", drop, { once: true });
    return { ...parsed, view, region };
  };

  const prepare = async (attempt, signal) => {
    try {
      return await attempt(true);
    } catch (error) {
      if (!error.viewFailed || signal?.aborted) throw error;
      return attempt(false);
    }
  };

  const check = ({ pattern, copy }, url) => {
    if (!dev || checked.has(pattern)) return;
    checked.add(pattern);
    const { head } = shown();
    import("./navigateCheck.js").then(
      ({ checkNavigation }) => checkNavigation(document, { url, copy, head, readAnswer }),
      (error) => console.error("templstack: the development check of view navigations is not available", error),
    );
  };

  return { fetch: fetchView, render, prepare, check };
};
