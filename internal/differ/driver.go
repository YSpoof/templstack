package differ

// catchScript runs in every new document before the page's own scripts: it
// records uncaught errors, rejections and console.error calls in
// differErrors, the first two also in differThrown (what the page threw: a
// failed load of an image or a script has no message and is not among
// them), and counts the fetches in flight in differFetches and
// notes when the latest one ended in differFetched (performance.now()), so
// the driver knows when the page has settled.
const catchScript = `globalThis.differErrors = [];
globalThis.differThrown = [];
globalThis.differFetches = 0;
globalThis.differFetched = 0;
addEventListener(
  "error",
  (e) => {
    differErrors.push(String(e.message || e.target?.src || e.target?.localName));
    if (e.message) differThrown.push(String(e.error?.stack ?? e.message));
  },
  true,
);
addEventListener("unhandledrejection", (e) => {
  differErrors.push(String(e.reason));
  differThrown.push("unhandled rejection: " + String(e.reason?.stack ?? e.reason));
});
{
  const report = console.error.bind(console);
  console.error = (...args) => {
    differErrors.push(args.map(String).join(" "));
    report(...args);
  };
  const fetchOf = globalThis.fetch;
  globalThis.fetch = function (...args) {
    differFetches++;
    const answer = fetchOf.apply(this, args);
    const ended = () => {
      differFetches--;
      differFetched = performance.now();
    };
    answer.then(ended, ended);
    return answer;
  };
}`

// driverScript installs differ in the page: the steps of a run.
//
//   - differ.follow(path) follows a link to path in place: the first link
//     of the page whose href is path, or one the driver adds to the body
//     (outside the page region) and removes after; it resolves to what
//     templstack:navigate reported, { swap, render, timedOut, added }, and
//     check: the address the development check fetches (navigateCheck.js)
//     when the view rendered it, the first to its route in the document,
//     else "".
//   - differ.settle() resolves once no fetch is in flight and for 250 ms
//     neither the document changed nor a fetch ended (the page reads and
//     shows an answer after its fetch resolved), after 6 seconds at the
//     latest.
//   - differ.settleInput() settles after an interaction: also not before
//     the runtime wrote the URL state the interaction changed, which it
//     does queryWriteDelay ms after the change (urlState.js), with a margin.
//   - differ.installed() resolves once the runtime made its view navigation
//     (navigateView.js viewsOf), after 10 seconds at the latest, to whether
//     it did.
//   - differ.viewLoaded(name) resolves once the view module name (pages.js
//     views) of the page followed last was fetched (a link of the page to its
//     route loads it when the view navigation is made), after 5 seconds at the
//     latest, and it and its code module are loaded, after 5 more at the
//     latest, to whether they were.
//   - differ.markKept() remembers the document's elements with
//     data-templstack-keep, to tell after a navigation which stayed the
//     same node (keepPage.js).
//   - differ.snapshot() returns the page region: { raw, markup, title, path,
//     kept } with raw the region's nodes serialized, token and all, markup
//     the form the development check compares (block.js markup with
//     pageComments: no framework comment, marker or data-templstack
//     attribute) with every island's body, loaded, and its start comment as
//     both renders write it (blockIsland.js islandsAside), and kept the keys (id or data-templstack-key) of the
//     document's elements with data-templstack-keep that markKept saw, the
//     same nodes, in document order, and head the elements of the head
//     region (between <!--ts^ TOKEN--> and <!--/ts^ TOKEN-->, viewHead.js),
//     serialized in order, "" without one; or null when the page shows no
//     region.
//   - differ.interact() acts once on the region: a click on the first element
//     with a click handler (a data-ts-REF marker "TOKEN e click ..."), else
//     a value typed into the first bound input (data-ts-model, or an input or
//     change handler), a click for a checkbox or radio; it returns what it
//     did, or null when the region has neither.
const driverScript = `globalThis.differ = (() => {
  const wait = (ms) => {
    const { promise, resolve } = Promise.withResolvers();
    setTimeout(resolve, ms);
    return promise;
  };

  const regionOf = () => {
    const walker = document.createTreeWalker(document.body, NodeFilter.SHOW_COMMENT);
    let start = null;
    for (let n = walker.nextNode(); n !== null; n = walker.nextNode()) {
      if (start === null && /^ts& \S+ page$/.test(n.data)) start = n;
      else if (start !== null && n.data === "/ts& " + start.data.split(" ")[1]) {
        const nodes = [];
        for (let m = start.nextSibling; m !== n; m = m.nextSibling) nodes.push(m);
        return { token: start.data.split(" ")[1], nodes };
      }
    }
    return null;
  };

  const navigated = (action) => {
    const { promise, resolve } = Promise.withResolvers();
    const giveUp = setTimeout(() => resolve({ swap: "", render: null, timedOut: true }), 20000);
    document.addEventListener(
      "templstack:navigate",
      (event) => {
        clearTimeout(giveUp);
        resolve({ swap: event.detail.swap ?? "", render: event.detail.render ?? null, timedOut: false });
      },
      { once: true },
    );
    action();
    return promise;
  };

  let followed = null; // the address of the last link follow clicked
  const follow = async (path) => {
    let link = [...document.querySelectorAll("a[href]")].find((a) => a.getAttribute("href") === path);
    const added = link === undefined;
    if (added) {
      link = document.createElement("a");
      link.href = path;
      link.textContent = "differ";
      document.body.append(link);
    }
    followed = link.href;
    const seen = await navigated(() => link.click());
    if (added) link.remove();
    return { ...seen, added, check: await checkOf(seen.render) };
  };

  // The runtime checks the first view navigation to each route (navigateView.js check).
  const checkedRoutes = new Set();
  const checkOf = async (render) => {
    if (render !== "browser") return "";
    const route = (await views()).route(new URL(location.href));
    if (checkedRoutes.has(route)) return "";
    checkedRoutes.add(route);
    return location.pathname + location.search;
  };

  // settle resolves once settled, and least ms after it began at the earliest.
  const settle = async (least = 0) => {
    const begun = performance.now();
    let changed = begun;
    const observer = new MutationObserver(() => (changed = performance.now()));
    observer.observe(document, { subtree: true, childList: true, attributes: true, characterData: true });
    const end = begun + 6000;
    const busy = () => differFetches > 0 || performance.now() - Math.max(changed, differFetched) < 250 || performance.now() - begun < least;
    while (performance.now() < end && busy()) await wait(25);
    observer.disconnect();
  };

  const settleInput = async () => {
    const src = runtimeSrc();
    const delay = src === null ? 0 : (await import(new URL("urlState.js", src).href)).queryWriteDelay;
    await settle(delay + 200);
  };

  // settles resolves to whether promise is fulfilled within ms.
  const settles = (promise, ms) => Promise.race([promise.then(() => true, () => false), wait(ms).then(() => false)]);

  // views resolves to the view navigation once the runtime made it.
  const views = async () => (await import(new URL("navigateView.js", runtimeSrc()).href)).viewsOf(document);

  const installed = () => settles(views(), 10000);

  const viewLoaded = async (name) => {
    const fetched = () => performance.getEntriesByType("resource").some((e) => e.name.endsWith("/" + name) && e.responseEnd > 0);
    for (let i = 0; i < 200 && !fetched(); i++) await wait(25);
    // Asked for by the navigation, not by loadModule, which joins its load.
    return fetched() && settles(views().then((v) => v.loadModule(new URL(followed))), 5000);
  };

  let seenKept = new WeakSet();
  const keptOnes = () => [...document.querySelectorAll("[data-templstack-keep]")];
  const markKept = () => {
    seenKept = new WeakSet(keptOnes());
  };
  const keyOf = (el) => el.getAttribute("data-templstack-key") ?? el.id;

  const shardComment = /<!--(\/?)ts#(?: [^]*?)?-->/g;

  const runtimeSrc = () => document.querySelector('script[type="module"][src$="/runtime.js"]')?.src ?? null;

  const headOf = () => {
    const nodes = [...document.head.childNodes];
    const start = nodes.findIndex((n) => n.nodeType === Node.COMMENT_NODE && /^ts\^ \S+$/.test(n.data));
    const end = start < 0 ? -1 : nodes.findIndex((n) => n.nodeType === Node.COMMENT_NODE && n.data === "/" + nodes[start].data);
    if (end < 0) return "";
    return nodes.slice(start, end).flatMap((n) => (n.nodeType === Node.ELEMENT_NODE ? [n.outerHTML] : [])).join("");
  };

  const snapshot = async () => {
    const region = regionOf();
    if (region === null) return null;
    const box = document.createElement("div");
    for (const n of region.nodes) box.append(n.cloneNode(true));
    let markup = null;
    const src = runtimeSrc();
    if (src !== null) {
      const block = await import(new URL("block.js", src).href);
      const island = await import(new URL("blockIsland.js", src).href);
      // Every island's body stays, loaded in both runs once settled; only
      // its start comment is written as both renders write it.
      markup = block.markup(region.nodes, block.pageComments).replace(shardComment, (m, end) => (end ? "<!--/ts#-->" : island.islandsAside(m)));
    }
    return { raw: box.innerHTML, markup, title: document.title, path: location.pathname + location.search, head: headOf(), kept: keptOnes().filter((el) => seenKept.has(el)).map(keyOf) };
  };

  const marked = (el, kinds) => [...el.attributes].some((a) => a.name.startsWith("data-ts-") && kinds.test(a.value));

  const describe = (el, act, i) => act + " " + el.localName + (el.id ? "#" + el.id : "") + (el.className && typeof el.className === "string" ? "." + el.className.trim().split(/\s+/).join(".") : "") + " (element " + i + " of the region) " + JSON.stringify((el.textContent ?? "").trim().slice(0, 40));

  const interact = () => {
    const region = regionOf();
    if (region === null) return null;
    const elements = region.nodes.flatMap((n) => (n.nodeType === Node.ELEMENT_NODE ? [n, ...n.querySelectorAll("*")] : []));
    const clicked = elements.findIndex((el) => marked(el, /^\S+ e click /));
    if (clicked >= 0) {
      elements[clicked].click();
      return describe(elements[clicked], "click", clicked);
    }
    const typed = elements.findIndex((el) => (el.localName === "input" || el.localName === "textarea") && (el.hasAttribute("data-ts-model") || marked(el, /^\S+ e (input|change) /)));
    if (typed < 0) return null;
    const input = elements[typed];
    if (input.type === "checkbox" || input.type === "radio") {
      input.click();
      return describe(input, "click", typed);
    }
    input.value = "differ";
    input.dispatchEvent(new Event("input", { bubbles: true }));
    input.dispatchEvent(new Event("change", { bubbles: true }));
    return describe(input, "type into", typed);
  };

  return { follow, settle, settleInput, installed, viewLoaded, markKept, snapshot, interact };
})();
"ok"`
