// The driver of the coherence suite of blocks (blocks_test.go). The program
// starts with const urls, token, plan and table; table's source refers to $,
// the expression helpers. For each region of the plan it renders the block's
// function as the browser does, with the captures decoded from the payload
// the server wrote, and prints one JSON line: { html } or { error }. A
// block that writes forms is rendered at its page's address, with its
// page's table taken (the forms' descriptors).

const { renderContext, segment } = await import(urls.render);
const { blockState } = await import(new URL("blockSlots.js", urls.render));
const { resolve, signalInfo } = await import(urls.wire);
const { createOwner } = await import(urls.reactive);
const { takeTable } = await import(urls.table);
const { comment, h, makeDocument } = await import(urls.dom);
await import(urls.forms);
// The builder's methods of field bindings and the leave guard, which a
// module of generated code that calls them imports (ui/assets.go builderImports).
await import(new URL("blockMarkers.js", urls.render));

// markerSignals returns, for each reactive text and data-ts marker attribute of
// html in order, the [identity, type] of each signal among its entry's
// captures: an entry of the live list of the row that holds the marker, or
// of b.live.
const markerRe = /<!--ts\$ \S+ \S+ @(\d+)-->|data-ts-[0-9a-f]+\.[0-9]+="\S+ \S+ \S+ @(\d+)"|data-ts-model="\S+ @(\d+)/g;
const markerSignals = (b) => {
  const out = [];
  for (const m of b.html.matchAll(markerRe)) {
    const row = b.lists.flat().find((r) => r.start <= m.index && m.index < r.end);
    const entry = (row?.live ?? b.live)[Number(m[1] ?? m[2] ?? m[3])];
    out.push((entry.captures ?? entry.model ?? []).filter((c) => signalInfo.has(c)).map((c) => [signalInfo.get(c).id, signalInfo.get(c).typeText]));
  }
  return out;
};

for (const region of plan) {
  try {
    const signals = new Map();
    const owner = createOwner(signals);
    const ctx = { table, signals, owner, page: owner, token: region.token, procedures: new Map(), shards: new Map(), forms: new Map(), dev: false };
    if (region.table !== "") {
      // The address as the browser holds it: the path as sent, the query.
      const [pathname, query] = region.location.split(/\?(.*)/s);
      ctx.location = { pathname, search: query === undefined ? "" : `?${query}` };
      [ctx.signalTable] = takeTable([makeDocument(h("body", {}, comment(`ts= ${region.token} ${region.table}`)))], region.token);
    }
    const [fn, captures] = resolve(region.ref, region.payload, ctx);
    const slots = blockState(ctx);
    slots.begin(region.states);
    const b = renderContext(ctx, slots);
    b.html = fn(...captures)(b);
    // The rows and the skeleton are the markup cut at the rows' offsets:
    // put back together, they are the markup again, and each row is one
    // element's markup.
    segment(b);
    let joined = b.skeleton;
    for (const row of b.lists.flat()) {
      if (!row.html.startsWith("<") || row.html.startsWith("</")) throw new Error(`row ${row.key} is not an element: ${JSON.stringify(row.html)}`);
      joined = joined.slice(0, row.start) + row.html + joined.slice(row.start);
    }
    if (joined !== b.html) throw new Error("the skeleton and the rows do not join to the markup");
    console.log(JSON.stringify({ html: b.html, signals: markerSignals(b) }));
  } catch (error) {
    console.log(JSON.stringify({ error: String(error?.stack ?? error) }));
  }
}
