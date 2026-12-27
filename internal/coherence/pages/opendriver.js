// The driver of TestDerivedOpensOnNavigation (derived_test.go). The
// program starts with const urls, $, exprs (the tree's expression tables),
// view (a view module's default export) and page, a page of pages_test.go.
// It renders the page's view as a navigation the browser renders does, its
// resource cache filled with the page's reads, those of member v, which
// TestPagesCoherence holds equal to the sets its reads export lists, then
// opens the region's one block as block.js renders it once bound: the
// first signal the block captures set true, the block rendered again. It
// prints { html }, the block opened, or { error }.

const { renderContext } = await import(urls.render);
const { blockState } = await import(new URL("blockSlots.js", urls.render));
const { viewSlots } = await import(urls.island);
const { resolve, signalInfo } = await import(urls.wire);
const { createOwner } = await import(urls.reactive);
const { fillResources, resourceCache } = await import(urls.resource);

const owner = createOwner(new Map());
try {
  const key = page.file.slice("view-".length, -".js".length);
  const url = new URL(page.target, "http://localhost");
  const ctx = { table: { ...exprs, [key]: [view] }, signals: owner.signals, owner, page: owner, token: page.token, procedures: new Map(), shards: new Map(), forms: new Map(), dev: false, location: { pathname: url.pathname, search: url.search } };
  ctx.resources = resourceCache(owner, null, () => Promise.reject(new Error("the suite sends no request")));
  fillResources(ctx, { problem: null, resources: page.reads });
  const [fn, captures] = resolve(`${key}.0`, page.payload, ctx);
  const b = renderContext(ctx, viewSlots(ctx, url), true);
  const html = fn(...captures)(b);
  const block = b.live[Number(/<!--ts% \S+ \S+ @(\d+)-->/.exec(html)[1])];
  block.captures.find((c) => signalInfo.has(c)).set(true);
  const slots = blockState(ctx);
  slots.begin(null);
  const opened = block.fn(...block.captures)(renderContext(ctx, slots));
  slots.end();
  console.log(JSON.stringify({ html: opened }));
} catch (error) {
  console.log(JSON.stringify({ error: String(error?.stack ?? error) }));
} finally {
  owner.dispose();
}
