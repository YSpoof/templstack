// The driver of the coherence suite of page views (pages_test.go). The
// program starts with const urls, $, exprs (the tree's expression tables),
// views (each view by its module's name), readsOf (each view's reads export
// by its module's name) and plan. For each page of the plan it renders the
// page's view as the browser's development check does (blockPage.js): a
// context of its own, its resource cache filled with the reads of member v
// alone, the captures decoded from v's payload. It prints one JSON line:
// { html, server, ids, shown, reads, listed, keep } or { error }: html the view's
// markup and server the region's, ids the state identities the view took
// and shown those its markers capture, the islands set aside on both
// (islandsAside); reads are the sets the view
// read, what it evaluates once bound included (blockPage.js
// evaluateDeferred), "NAME ARGS", sorted; listed the sets its reads export gives for
// the captures, in order, each once, as a navigation sends them, or null;
// head, for a page with before and after, the parts of its frame
// document's head region, the region the browser merges from them and the
// view's ui.Head blocks (viewHead.js mergeHead); keep the region's States as
// member k lists them (regionState.js viewStates). A page whose table carries
// forms is rendered at its address, with that table taken as the page's
// (the forms' descriptors, the failed submission it shows), as a first
// load takes it.

const { renderContext } = await import(urls.render);
const { islandsAside, viewSlots } = await import(urls.island);
const { resolve, lookup, signalInfo } = await import(urls.wire);
const { encodeArgument } = await import(urls.wireValues);
const { createOwner } = await import(urls.reactive);
const { fillResources, resourceCache } = await import(urls.resource);
const { headKey, mergeHead } = await import(urls.head);
const { evaluateDeferred } = await import(new URL("blockPage.js", urls.render));
const { viewStates } = await import(new URL("regionState.js", urls.render));
// The builder's methods of field bindings and the leave guard, which a
// module of generated code that calls them imports (ui/assets.go builderImports).
await import(new URL("blockMarkers.js", urls.render));

/** Element stands for a head element of the server's markup for headKey. */
class Element {
  constructor(name, attrs) {
    this.name = name;
    this.attrs = attrs;
  }
  get localName() {
    return this.name;
  }
  hasAttribute(name) {
    return this.attrs.has(name);
  }
  getAttribute(name) {
    return this.attrs.get(name) ?? null;
  }
}

const entities = { amp: "&", lt: "<", gt: ">", quot: '"', "#34": '"', "#39": "'" };
const decode = (s) => s.replace(/&(amp|lt|gt|quot|#34|#39);/g, (_, e) => entities[e]);

/**
 * headElements returns the elements of html, a part of a head region the
 * server wrote (title, meta and link, double-quoted attributes), as
 * [KEY, HTML], KEY as the browser reads it (headKey).
 */
const headElements = (html) => {
  const out = [];
  for (const m of html.matchAll(/<title>[^]*?<\/title>|<(meta|link)((?: [^\s=>]+(?:="[^"]*")?)*)>/g)) {
    const attrs = new Map();
    for (const a of (m[2] ?? "").matchAll(/ ([^\s=>]+)(?:="([^"]*)")?/g)) if (!attrs.has(a[1].toLowerCase())) attrs.set(a[1].toLowerCase(), decode(a[2] ?? ""));
    out.push([headKey(new Element(m[1] ?? "title", attrs)), m[0]]);
  }
  if (out.map(([, h]) => h).join("") !== html) throw new Error(`a head region part the driver cannot read: ${html}`);
  return out;
};
const { takeTable } = await import(urls.table);
const { comment, h, makeDocument } = await import(urls.dom);
await import(urls.forms);

const refuse = () => Promise.reject(new Error("the suite sends no request"));

// markerRe matches each marker of a view's markup whose payload is @N,
// entry N of the render's live list: a reactive text, an effect and a
// block's start (comments), a data-ts-REF marker and a binding (attributes).
// pages_test.go markerPayload matches the same markers of the server's.
const markerRe = /<!--ts[$!%] [^>]*? @(\d+)-->|data-ts-[0-9a-f]+\.[0-9]+="[^" ]+ [^" ]+ [^" ]+ @(\d+)"|data-ts-model="[^" ]+ @(\d+)[ "]/g;

for (const page of plan) {
  const owner = createOwner(new Map());
  try {
    const key = page.file.slice("view-".length, -".js".length);
    const table = { ...exprs, [key]: [views[page.file]] };
    const ctx = { table, signals: owner.signals, owner, page: owner, token: page.token, procedures: new Map(), shards: new Map(), forms: new Map(), dev: false };
    // The address as the browser holds it: the path as sent, the query.
    const [pathname, query] = page.target.split(/\?(.*)/s);
    ctx.location = { pathname, search: query === undefined ? "" : `?${query}` };
    if (page.table !== "") [ctx.signalTable] = takeTable([makeDocument(h("body", {}, comment(`ts= ${page.token} ${page.table}`)))], page.token);
    ctx.resources = resourceCache(owner, null, refuse);
    fillResources(ctx, { problem: null, resources: page.reads });
    const [fn, captures] = resolve(`${key}.0`, page.payload, ctx);
    const [, types] = lookup(`${key}.0`, table);
    const reads = new Set();
    const watched = captures.map((capture, i) => {
      if (types[i].kind !== "resource") return capture;
      const name = Array.isArray(page.payload[i]) ? page.payload[i][0] : page.payload[i];
      return { ...capture, get: (...args) => (reads.add(`${name} ${JSON.stringify(args.map(encodeArgument))}`), capture.get(...args)) };
    });
    const url = new URL(page.target, "http://localhost");
    const slots = viewSlots(ctx, url);
    const b = renderContext(ctx, slots, true);
    const html = fn(...watched)(b);
    // What the view evaluates later counts, as in the check.
    evaluateDeferred(owner, b.live);
    const head = page.before === null ? "" : mergeHead([headElements(page.before), ...b.head, headElements(page.after)]).map(([, h]) => h).join("");
    let listed = null;
    if (readsOf[page.file] !== null) {
      listed = [];
      const listReads = readsOf[page.file];
      for (const [k, args] of listReads(...captures.slice(0, listReads.length - 1), url.search.slice(1))) {
        const name = Array.isArray(page.payload[k]) ? page.payload[k][0] : page.payload[k];
        const set = `${name} ${JSON.stringify(args.map(encodeArgument))}`;
        if (!listed.includes(set)) listed.push(set);
      }
    }
    // The identities of the signals the view's markers capture, at any
    // depth of their entries (an effect's pairs hold its captures).
    const shown = new Set();
    const collect = (v, depth) => {
      const info = signalInfo.get(v);
      if (info !== undefined) shown.add(info.id);
      else if (depth > 0 && Array.isArray(v)) for (const x of v) collect(x, depth - 1);
      else if (depth > 0 && v !== null && typeof v === "object" && Object.getPrototypeOf(v) === Object.prototype) for (const x of Object.values(v)) collect(x, depth - 1);
    };
    for (const entry of b.live) collect(entry, 4);
    // The same per marker, in the markup's order: the identities of the
    // signals the entry @N of each marker captures, sorted.
    const aside = islandsAside(html);
    const signals = [];
    for (const m of aside.matchAll(markerRe)) {
      const own = new Set();
      const gather = (v, depth) => {
        const info = signalInfo.get(v);
        if (info !== undefined) own.add(info.id);
        else if (depth > 0 && Array.isArray(v)) for (const x of v) gather(x, depth - 1);
        else if (depth > 0 && v !== null && typeof v === "object" && Object.getPrototypeOf(v) === Object.prototype) for (const x of Object.values(v)) gather(x, depth - 1);
      };
      gather(b.live[Number(m[1] ?? m[2] ?? m[3])], 4);
      signals.push([...own].sort());
    }
    const keep = viewStates(ctx.signals).map(({ id, typeText, site, keys }) => [id, typeText, site, keys]);
    console.log(JSON.stringify({ html: aside, server: islandsAside(page.region), head, ids: slots.ids(), shown: [...shown], signals, reads: [...reads].sort(), listed, keep }));
  } catch (error) {
    console.log(JSON.stringify({ error: String(error?.stack ?? error) }));
  } finally {
    owner.dispose();
  }
}
