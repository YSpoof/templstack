// The fake of the view navigation tests (navigate.view*.test.mjs): the
// region fake's pages (navigateRegionFake.mjs), whose page list names the
// view of viewRegion.mjs for the pattern /{} (pages.js views). A POST to a
// page is the page data request of a view navigation: by default the
// server answers the frame document, the page with its region emptied,
// with X-Templstack-View; its table carries the region's read of
// posts.list at the page's name. The template elements of the page parse
// markup the view rendered with the fake parser (blockFake.mjs), and the
// fragments the region fake set.
import * as $ from "../expr.js";
import { log, settle, setup as setupRegion, page, table } from "./navigateRegionFake.mjs";
import { comment, h, makeDocument } from "./fakeDom.mjs";
import { parseFake } from "./blockFake.mjs";
import * as viewRegion from "./viewRegion.mjs";

export { log, settle, table, text } from "./navigateRegionFake.mjs";
export { viewRegion };

export const viewFile = "view-00112233445566778899aabb.js";

/**
 * nameOf gives each view module a name of its own, viewFile for
 * viewRegion's: a view's name is its content's (the runtime keeps the
 * first module of a name in the table).
 */
const names = new Map([[viewRegion, viewFile]]);
const nameOf = (module) => {
  if (!names.has(module)) names.set(module, `view-${String(names.size).padStart(24, "0")}.js`);
  return names.get(module);
};

// The expressions of the view's markers (viewRegion.mjs).
table.e5 = [
  [(n) => n.get(), ["si"]], // e5.0: the count
  [(n) => () => n.set(n.get() + 1n), ["si"]], // e5.1: count up
  [(on) => on.get(), ["sb"]], // e5.2: Class("on", on.Get())
  [(on) => () => on.set(!on.get()), ["sb"]], // e5.3: toggle
  [(q) => q.get(), ["st"]], // e5.4: the bound text
  // e5.5: for _, t := range posts.Get(ctx, name) { <li key=t>{ t }</li> }
  [
    (list, name) => (b) => {
      let o = b.list();
      for (const t of list.get(name)) {
        b.row(o.length, t);
        o += `<li data-templstack-key="${b.esc(t)}">${b.esc(t)}</li>`;
        b.rowEnd(o.length);
      }
      return o + b.listEnd();
    },
    ["q", "t"],
  ],
  [() => async (e$, run$) => { await $.copyText(run$, "x"); log.push("copied"); }, []], // e5.6: ui.CopyText("x"), then a log
  [(save) => async () => { await save.call(); }, ["p"]], // e5.7: save.Call()
];

/** items gives the posts.list result of a page's name. */
export const items = (name) => [`${name}1`, `${name}2`];

/** pageRequest is the last request of the handle s that is a page's. */
export const pageRequest = (s) => s.requests.filter((r) => !String(r.url).includes("/_templstack/")).at(-1);

/**
 * emptied removes the content of the page region of doc, as the frame
 * document of a view answer holds it.
 */
const emptied = (doc) => {
  const walk = (node) => {
    for (const child of [...node.childNodes]) {
      if (child.nodeType === 8 && /^ts& \S+ page$/.test(child.data)) {
        while (child.nextSibling !== null && !(child.nextSibling.nodeType === 8 && child.nextSibling.data.startsWith("/ts& "))) node.removeChild(child.nextSibling);
        return true;
      }
      if (child.nodeType === 1 && walk(child)) return true;
    }
    return false;
  };
  walk(doc.body);
  return doc;
};

/**
 * filled puts the nodes of html into the empty page region of doc.
 */
const filled = (doc, html) => {
  const walk = (node) => {
    for (const child of [...node.childNodes]) {
      if (child.nodeType === 8 && /^ts& \S+ page$/.test(child.data)) {
        for (const added of parseFake(html, node).reverse()) node.insertBefore(added, child.nextSibling);
        return true;
      }
      if (child.nodeType === 1 && walk(child)) return true;
    }
    return false;
  };
  walk(doc.body);
  return doc;
};

/**
 * setup shows /a as the region fake does, with the view navigation
 * installed. options: views, the pages.js export (null for none); slash,
 * its export slash (the tree's addresses end in a slash); csr, its export
 * csr (the patterns of the ssr=false pages, none by default); module,
 * what the import of the view gives (an Error rejects it); post(path,
 * request), the answer to a page data request, null for none, undefined for the server's
 * (the frame document, or the full page for another frame); a page's
 * answer "region [PATH, HTML]" is the page of PATH whose region holds HTML,
 * "raw TEXT" a document of TEXT alone, no page; reads(path), the table's resource results of path's page;
 * words(path), the table's words of direct uploads (member u) of path's
 * page, none for null; loaded, the view module imported before the test starts, by a server
 * navigation to /b, the first to the route, which the test starts on then;
 * gate, a promise the import of pages.js waits for: the view navigation is
 * created once it settles;
 * the rest the region fake's. It returns the region fake's handle with
 * imports, the names imported so far, view, the view's name, renders,
 * each navigation's detail.render since the test started, and methods(),
 * each page request's "METHOD path" since then.
 */
export const setup = async (t, { module = viewRegion, views = { "/{}": nameOf(module) }, slash = false, csr = [], post = () => undefined, reads = (path) => [["posts.list", [path.slice(1)], "[t]", items(path.slice(1))]], words = () => null, loaded = true, gate = null, ...options } = {}) => {
  const imports = [];
  const importView = async (name) => {
    if (name === "pages.js") {
      await gate;
      return { slash, csr };
    }
    imports.push(name);
    if (module instanceof Error) throw module;
    return module;
  };
  const extra = (path) => {
    const own = options.extra?.(path) ?? {};
    const u = words(path);
    return { ...own, layout: [...(own.layout ?? []), comment(`ts= ${JSON.stringify(u === null ? { r: reads(path) } : { r: reads(path), u })}`)] };
  };
  // As the server: the frame document when the frame on screen is the
  // page's (frame1, frame2 under /c), else the full page.
  const answer = (path, request) => {
    if (request.init.method !== "POST") return options.answer?.(path, request);
    const same = request.init.headers["X-Templstack-Frame"] === (path.startsWith("/c") ? "frame2" : "frame1");
    const given = post(path, request);
    if (given !== undefined) return given;
    return same ? [200, "text/html", `view ${path}`, "", { "X-Templstack-View": "1" }] : [200, "text/html", path];
  };
  const s = await setupRegion(t, { ...options, extra, answer, navigation: { views: Promise.resolve(views), importView } });
  const { DOMParser } = globalThis;
  globalThis.DOMParser = class {
    parseFromString(text) {
      if (text.startsWith("raw ")) return makeDocument(h("html", {}, h("head"), h("body", {}, text.slice("raw ".length))));
      if (text.startsWith("region ")) {
        const [path, html] = JSON.parse(text.slice("region ".length));
        return filled(emptied(page(path)), html);
      }
      return text.startsWith("view ") ? emptied(page(text.slice("view ".length))) : new DOMParser().parseFromString(text);
    }
  };
  const fragments = s.doc.fragments;
  s.doc.fragments = { get: (html) => fragments.get(html) ?? ((context) => parseFake(html, context)), set: (html, build) => fragments.set(html, build) };
  const renders = [];
  s.doc.addEventListener("templstack:navigate", (event) => renders.push(event.detail.render));
  let from = 0;
  const methods = () => s.requests.slice(from).filter((r) => !String(r.url).includes("/_templstack/")).map((r) => `${r.init.method ?? "GET"} ${new URL(String(r.url)).pathname}`);
  if (loaded) {
    s.click("to/b");
    await settle();
    from = s.requests.length;
    renders.length = 0;
  }
  return { ...s, imports, renders, methods, view: views?.["/{}"] };
};
