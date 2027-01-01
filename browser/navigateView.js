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
import { get } from "./dom.js";
import { destinationForm, formless, matchesPage, segments } from "./navigateRules.js";
import { isCodeName, setOf } from "./signalTable.js";
import { regionOf } from "./region.js";
import { lookup } from "./wire.js";
import { check, decodeValue, encodeArgument, isIntText } from "./wireValues.js";
import { navigateHeaders } from "./navigateFetch.js";
import { visitorRenewed } from "./visitor.js";
import { renderView } from "./blockNavigate.js";
import { resourceName } from "./resource.js";
import { markup, pageComments } from "./block.js";
import { declaresShadow } from "./navigateSwap.js";

/** viewName matches a view module's name; its group is the module's key. */
const viewName = /^view-([0-9a-f]{24})\.js$/;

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
  if (wildcard === "{}" && (type.kind === "t" || (type.kind === "optional" && type.value.kind === "t"))) return "string";
  if (wildcard === "{}" && type.kind === "i") return "int";
  if (wildcard === "{...}" && type.kind === "slice" && type.element.kind === "t") return "[]string";
  return null;
};

/**
 * addressOf returns the address the server answers without a redirect for
 * pathname, a path of the page of pattern, as the route handler's form
 * step has it (templstackForm): in a tree whose addresses end in a slash
 * (slash: pages.js slash) every page's but the root's ends in one, in any
 * other none does. null when the browser cannot tell: in a slash tree, a
 * page whose pattern ends in a name with a dot, a file's address of one
 * form (/robots.txt) or the parent of a tail, of two. A path with an
 * escaped slash or dot, which the server never redirects, is never read
 * (readParams refuses its parameter; a literal segment holds neither).
 */
export const addressOf = (pathname, pattern, slash) => {
  const path = formless(pathname);
  if (path === "/" || !slash) return path;
  return pattern.slice(pattern.lastIndexOf("/") + 1).includes(".") && !pattern.endsWith("}") ? null : `${path}/`;
};

/**
 * readParams returns the parameters of pathname, a path pattern decides,
 * read by types, the capture types of the view's parameters in pattern
 * order; null when one is refused or the types do not fit the pattern. A
 * final slash is the form of the address, not part of a value
 * (navigateRules.js formless). An optional string, last, has a pattern
 * with its segment, where it reads as a string, and one without, where it
 * is null.
 */
export const readParams = (pattern, pathname, types) => {
  const want = segments(pattern);
  const have = segments(formless(pathname));
  const escaped = [];
  want.forEach((part, i) => {
    if (part === "{}") escaped.push([part, have[i]]);
    else if (part === "{...}") escaped.push([part, have.slice(i).join("/")]);
  });
  const absent = escaped.length === types.length - 1 && types.at(-1).kind === "optional";
  if (escaped.length !== types.length && !absent) return null;
  const values = escaped.map(([wildcard, text], i) => readParam(kindOf(wildcard, types[i]), text));
  if (values.includes(null)) return null;
  return absent ? [...values, null] : values;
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
 * parameters as readParams gives them, and query, the URL's query without
 * "?", the reads' last input ($q: URL state starts from it): each set the
 * module's reads list for them, as [NAME, ARGS], once. A read [K, ARGS]
 * names the capture K, a resource handle; NAME is its name, ARGS encoded as
 * the resource cache keys a set (resource.js), so the request names what
 * the render reads.
 */
const readsOf = ({ reads, types, params: kinds, handles }, params, query) => {
  const payload = [...params, ...handles];
  const sets = new Map();
  for (const [k, args] of reads(...params.map((value, i) => decodeValue(kinds[i], value)), query)) {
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
 * slash whether the tree's addresses end in a slash (pages.js slash), csr
 * the patterns of the ssr=false pages (pages.js csr), which only the
 * browser renders for a load: only(url) tells one,
 * build the program's, shown() the frame digest, visitor tag and head
 * digest of the page on screen ({ frame, visitor, head }), pageStamp and readAnswer
 * navigateFetch.js's, regionSwap(parsed, stamp) navigatePage.js's,
 * importView(name) the import of a module beside the runtime, dev whether
 * failures are reported.
 *
 * - fetch(url, signal) is null when the navigation to url goes through the
 *   server, else a promise of its answer as fetchPage gives one, which
 *   holds view { key, payload, pattern, listed, url } for a frame document to
 *   render, listed the sets the request named. Its module not loaded yet,
 *   it starts the load and goes to the server; so does a navigation whose
 *   parameter the browser does not read.
 *   A URL of any page in the other form of its address (address) is
 *   answered at once, without a request, as the server answers it: a
 *   redirect answer to the tree's form, which the navigation follows.
 * - ahead(url, signal, priority), for a prefetch of url in the form
 *   address gives, is null when the navigation to url goes through the
 *   server, else fetch's request sent ahead, marked a prefetch: a page to
 *   which the browser navigates is fetched ahead as its click asks for it.
 *   Its module not loaded yet, the request waits for the load.
 * - fresh(page) whether page, an answer of ahead's, may be shown now: it
 *   was asked for the frame and visitor on screen. The click asks again
 *   for one that is not.
 * - address(url) the form of url the server answers without a redirect,
 *   the URL a prefetch asks for (prefetch.js): the click finds it there.
 * - render(parsed, page, signal) renders page, a view answer, into parsed,
 *   as parseReady gave it, and returns parsed with view { prepared, live,
 *   nodes, pattern, copy } (blockNavigate.js renderView; in development
 *   copy is the markup of the nodes before they are bound, else null) and
 *   region, its region swap. Without one (the frame on screen changed
 *   meanwhile) the render is released and the view fails; the prepared
 *   region is released too when signal aborts before show shows it
 *   (view.shown).
 * - check(view, url), once a view rendered for url is shown: in
 *   development, the first view navigation to each route of the document
 *   is checked against the server's render (navigateCheck.js, loaded
 *   then); nothing in production.
 * - route(url) and loadModule(url): the pattern of url's view, and the
 *   load of its module, for the boot of an ssr=false page (bootView.js),
 *   and for a navigation made before the view navigation (navigatePage.js).
 *
 * A failure after the request marks the route of its pattern for the
 * server and reports it in development; a miss of a read refreshed
 * meanwhile, a page on screen that became another's (a sign-in), or a network
 * error, sends that navigation alone there. Each
 * throws an error marked viewFailed, on which navigatePage.js prepares the
 * same navigation by the server.
 */
export const createViews = (document, { list, views, slash = false, csr = [], build, shown, pageStamp, readAnswer, regionSwap, importView, dev = false }) => {
  const failed = new Set();
  // Each page pattern, with the page list where it alone is a page: a path
  // that list matches is one the pattern decides (navigateRules.js).
  const pages = list.flatMap((pattern) => (pattern.startsWith("!") ? [] : [[pattern, list.map((p) => (p === pattern ? p : `!${p.replace(/^!/, "")}`))]]));
  // Each view pattern, with its view's name and that list.
  const named = pages.flatMap(([pattern, alone]) => (viewName.test(views[pattern]) ? [[pattern, views[pattern], alone]] : []));
  const modules = new Map(); // view name -> its checked module, null while it loads
  const checked = new Set(); // the patterns whose first view navigation was checked (development)

  const serverOnce = (pattern, why, cause) => Object.assign(new Error(`page ${pattern} ${why}; the server renders it`, { cause }), { viewFailed: true });
  const fail = (pattern, why, cause) => {
    failed.add(pattern);
    const error = serverOnce(pattern, why, cause);
    if (dev) console.error(`templstack: ${error.message}`, cause ?? "");
    return error;
  };
  // A prefetch's failure decides nothing: marked declined, it is dropped,
  // and the click sends its own request (prefetch.js take).
  const dropped = (pattern, why, cause) => Object.assign(serverOnce(pattern, why, cause), { declined: true });

  const loading = new Map(); // view name -> its load, settled once it ended
  /**
   * ready returns the checked module of name once it and its code module
   * are loaded, else null, starting the load once. One that fails marks
   * the route of pattern.
   */
  const ready = (pattern, name) => {
    if (modules.has(name)) return modules.get(name);
    modules.set(name, null);
    const load = Promise.resolve()
      .then(() => importView(name))
      .then(async (module) => {
        const checked = viewModule(name, module);
        // Within navigation's own bound: no code limit of its own (code.js).
        await loadCode(document, checked.code === null ? [] : [checked.code], false);
        modules.set(name, checked);
      })
      .catch((error) => fail(pattern, "has no view module", error));
    loading.set(name, load);
    return null;
  };

  /**
   * routeOf returns [pattern, name, alone] of the view that decides a
   * navigation to pathname, undefined without one or when its route failed.
   */
  const routeOf = (pathname) => named.find(([pattern, , alone]) => !failed.has(pattern) && matchesPage(pathname, alone));

  /**
   * address returns url in the form of its page's address the server
   * answers without a redirect (addressOf), the one rule a navigation and a
   * prefetch follow alike; url itself when that is its form, or when the
   * browser cannot tell.
   */
  const address = (url) => {
    const found = pages.find(([, alone]) => matchesPage(url.pathname, alone));
    const path = found === undefined ? null : addressOf(url.pathname, found[0], slash);
    if (path === null || path === url.pathname) return url;
    const formed = new URL(url);
    formed.pathname = path;
    return formed;
  };

  /**
   * viewOf returns [pattern, name] of the view a navigation to url may be
   * rendered by, the one decision fetch and ahead share; null when it goes
   * through the server: the page on screen has no region, the route of url
   * has no view or its view failed, or the browser cannot tell the address
   * the server answers for url (addressOf).
   */
  const viewOf = (url) => {
    const found = regionOf(document) === null ? undefined : routeOf(url.pathname);
    return found !== undefined && addressOf(url.pathname, found[0], slash) !== null ? found : null;
  };

  const fetchView = (url, signal) => {
    const formed = address(url);
    if (formed !== url) {
      // A destination the form rule refuses goes to the server, whose HTTP
      // redirect loads it as a document.
      const to = formed.pathname + url.search;
      return destinationForm(to) === "refused" ? null : Promise.resolve({ redirect: to, url: url.href });
    }
    const found = viewOf(url);
    if (found === null) return null;
    // A module not loaded yet starts its load: this navigation goes to the
    // server, the next one there is the browser's.
    const [pattern, name] = found;
    return request(pattern, ready(pattern, name), url, signal, null);
  };

  /**
   * ahead sends ahead, for a prefetch of url (prefetch.js) with priority,
   * the request its click sends: the page data request, once the module of
   * url's view loaded; null when the navigation to url goes through the
   * server, whose page is fetched ahead instead. The page on screen may
   * change while the module loads (a body swap to a page without a region,
   * the route failed), so it is decided again then. Without a request it is
   * dropped: the click sends its own. Given up while the module loads
   * (signal), it ends at once, dropped, and sends nothing.
   */
  const ahead = (url, signal, priority) => {
    const found = viewOf(url);
    if (found === null) return null;
    const [pattern, name] = found;
    ready(pattern, name);
    const given = Promise.withResolvers();
    signal.addEventListener("abort", () => given.reject(dropped(pattern, "was given up while its view loaded")), { once: true });
    const asked = loading.get(name).then(() => {
      const sent = !signal.aborted && viewOf(url)?.[0] === pattern ? request(pattern, modules.get(name), url, signal, priority) : null;
      return sent ?? Promise.reject(dropped(pattern, "is not fetched ahead"));
    });
    return Promise.race([asked, given.promise]);
  };

  /**
   * request sends the page data request of a navigation to url, a page of
   * pattern whose view's module is module (null while it loads), or returns
   * null when the navigation goes to the server.
   */
  const request = (pattern, module, url, signal, priority) => {
    if (module === null) return null;
    if (module.reads === null) {
      fail(pattern, "has a view whose reads are not known before rendering");
      return null;
    }
    // A parameter the browser does not read sends this URL alone to the
    // server: the route's next one is tried again.
    const params = readParams(pattern, url.pathname, module.params);
    if (params === null) return null;
    let reads;
    try {
      reads = readsOf(module, params, url.search.slice(1));
    } catch (error) {
      fail(pattern, "did not list its reads", error);
      return null;
    }
    regionOf(document).parent.table[module.key] ??= [module.entry];
    return post(url, signal, { key: module.key, payload: [...params, ...module.handles], pattern, listed: new Set(reads.keys()), url }, [...reads.values()], priority);
  };

  /**
   * post sends the page data request of a navigation to url with reads
   * (design-views-navigate.md 2.1), a prefetch's with priority not null
   * (navigateFetch.js fetchPage). An answer that is no page of this build
   * (a refusal of a POST by middleware, a 404 of a route without a view)
   * fails the view, but for the server's decline of a prefetch; any other
   * is read as fetchPage reads a page's, with asked, the frame digest and
   * visitor tag it was asked with (fresh). A network error sends this
   * navigation alone to the server. A prefetch's refusal or network error
   * is dropped: the click's own request decides (a rate limiter may refuse
   * a burst of prefetches).
   */
  const post = async (url, signal, view, reads, priority) => {
    const stamp = pageStamp();
    const { frame, visitor } = shown();
    let response;
    try {
      response = await fetch(url, {
        method: "POST",
        priority: priority ?? "auto",
        headers: {
          ...navigateHeaders(priority, document),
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
      throw (priority === null ? serverOnce : dropped)(view.pattern, "could not be asked for", error);
    }
    const declined = priority !== null && response.status === 204;
    if (!declined && response.type !== "opaqueredirect" && response.headers.get("X-Templstack-Page") !== build) {
      visitorRenewed(get(document, "defaultView"), response); // as readAnswer does
      response.body?.cancel()?.catch(() => {});
      throw (priority === null ? fail : dropped)(view.pattern, `was refused (${response.status})`);
    }
    const page = { ...(await readAnswer(response, url, priority, stamp)), asked: { frame, visitor } };
    return response.headers.get("X-Templstack-View") === "1" && page.text !== undefined ? { ...page, view } : page;
  };

  /**
   * fresh reports whether page, an answer ahead's request got, may be
   * shown now: it was asked with the frame digest and the visitor tag of
   * the page on screen, as the click's request would be. Any other answer
   * is.
   */
  const fresh = ({ asked }) => {
    const { frame, visitor } = shown();
    return asked === undefined || (asked.frame === frame && asked.visitor === visitor);
  };

  const render = (parsed, page, signal) => {
    const { key, payload, pattern, listed, url } = page.view;
    let view;
    try {
      const rendered = renderView(document, parsed, key, payload, page.stamp, listed, url);
      if (!csr.includes(pattern) && declaresShadow(rendered.nodes)) {
        // The server's page declares it too, and loads as a document (navigateSwap.js placeable).
        rendered.prepared.owner.dispose();
        throw new Error("its render declares a shadow root, which only a document load attaches");
      }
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
    // Asked for the visitor or the frame that was on screen then: this navigation alone.
    if (region === null) throw (fresh(page) ? fail : serverOnce)(pattern, "has another frame than the page on screen");
    signal?.addEventListener("abort", drop, { once: true });
    return { ...parsed, view, region };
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

  /**
   * route returns the pattern of the view that decides a navigation to url,
   * null without one or when its route failed; loadModule(url) settles once
   * the module of that view loaded or failed (bootView.js).
   */
  const route = (url) => routeOf(url.pathname)?.[0] ?? null;
  const loadModule = async (url) => {
    const found = routeOf(url.pathname);
    if (found === undefined) return;
    ready(found[0], found[1]);
    await loading.get(found[1]);
  };

  /** only reports whether a load of url shows the browser's render and no other: a page of pages.js csr, failed or not. */
  const only = (url) => csr.includes(named.find(([, , alone]) => matchesPage(url.pathname, alone))?.[0]);

  const navigation = { fetch: fetchView, ahead, fresh, address, render, check, route, loadModule, only };
  createdOf(document).resolve(navigation);
  return navigation;
};

/**
 * created holds, per document, the promise of the view navigation
 * createViews made for it: the boot of an ssr=false page waits for the
 * navigation's own (bootView.js).
 */
const created = new WeakMap();
const createdOf = (document) => {
  if (!created.has(document)) created.set(document, Promise.withResolvers());
  return created.get(document);
};

/** viewsOf returns the promise of document's view navigation (createViews). */
export const viewsOf = (document) => createdOf(document).promise;
