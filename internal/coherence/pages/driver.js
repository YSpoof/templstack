// The driver of the coherence suite of page views (pages_test.go). The
// program starts with const urls, $, exprs (the tree's expression tables),
// views (each view by its module's name), readsOf (each view's reads export
// by its module's name) and plan. For each page of the plan it renders the
// page's view as the browser's development check does (blockPage.js): a
// context of its own, its resource cache filled with the reads of member v
// alone, the captures decoded from v's payload. It prints one JSON line:
// { html, ids, reads, listed } or { error }; reads are the sets the view
// read, "NAME ARGS", sorted; listed the sets its reads export gives for
// the captures, in order, each once, as a navigation sends them, or null.

const { renderContext, pageSlots } = await import(urls.render);
const { resolve, lookup, encodeArgument } = await import(urls.wire);
const { createOwner } = await import(urls.reactive);
const { fillResources, resourceCache } = await import(urls.resource);

const refuse = () => Promise.reject(new Error("the suite sends no request"));

for (const page of plan) {
  const owner = createOwner(new Map());
  try {
    const key = page.file.slice("view-".length, -".js".length);
    const table = { ...exprs, [key]: [views[page.file]] };
    const ctx = { table, signals: owner.signals, owner, page: owner, token: page.token, procedures: new Map(), shards: new Map(), forms: new Map(), dev: false };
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
    const slots = pageSlots(ctx);
    const html = fn(...watched)(renderContext(ctx, slots, true));
    let listed = null;
    if (readsOf[page.file] !== null) {
      listed = [];
      for (const [k, args] of readsOf[page.file](...captures)) {
        const name = Array.isArray(page.payload[k]) ? page.payload[k][0] : page.payload[k];
        const set = `${name} ${JSON.stringify(args.map(encodeArgument))}`;
        if (!listed.includes(set)) listed.push(set);
      }
    }
    console.log(JSON.stringify({ html, ids: slots.ids(), reads: [...reads].sort(), listed }));
  } catch (error) {
    console.log(JSON.stringify({ error: String(error?.stack ?? error) }));
  } finally {
    owner.dispose();
  }
}
