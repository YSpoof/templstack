// The driver of the steps of the coherence suite of blocks (steps_test.go)
// and of pages (internal/coherence/pages/steps_test.go). The program starts
// with const urls, $, table and plan. Each case of the plan is a block the
// server wrote, its region (with its page's signal table, if any), and
// steps, the visitor's actions before each render after the first. The
// driver binds the block as block.js does: its first render adopts the
// identities the server's end comment lists, each later one keeps the
// signals by slot. For each render it prints one JSON line: { html,
// signals, markers } or { error }; signals are [REF, ID] of each signal its
// markers capture, in markup order, ID null for a signal the browser made;
// markers are, per marker, the [ID, TYPE] of each, as the blocks driver
// gives them (signalsMatch). Each case has a browser of its own, whose one
// tab's window the page gets: its lock manager grants in a later microtask,
// so no tab leads (rx.Leader) before the action "lead" waits for the grant.

const { renderContext } = await import(urls.render);
const { blockState } = await import(new URL("blockSlots.js", urls.render));
const { resolve, signalInfo } = await import(urls.wire);
const { decodeValue } = await import(urls.wireValues);
const { createOwner } = await import(urls.reactive);
const { takeTable } = await import(urls.table);
const { fillResources, resourceCache } = await import(urls.resource);
const { comment, h, makeDocument } = await import(urls.dom);
const { fakeBrowser } = await import(new URL("fakeTabs.mjs", urls.dom));
const { setImmediate: laterTask } = await import("node:timers/promises");
await import(urls.forms);
await import(new URL("blockMarkers.js", urls.render));

// The markers of a render: a reactive text, a data-ts-REF attribute or a
// binding, with its ref ("model" for a binding) and its entry's @N.
const markerRe = /<!--ts\$ \S+ (\S+) @(\d+)-->|data-ts-([0-9a-f]+\.[0-9]+)="\S+ \S+ \S+ @(\d+)"|data-ts-model="\S+ @(\d+)/g;

// markers returns each marker of the render b in markup order: its ref and
// its live entry, of the row that holds it or of b.live.
const markers = (b, html) =>
  [...html.matchAll(markerRe)].map((m) => {
    const row = b.lists.flat().find((r) => r.start <= m.index && m.index < r.end);
    return { ref: m[1] ?? m[3] ?? "model", entry: (row?.live ?? b.live)[Number(m[2] ?? m[4] ?? m[5])] };
  });

// set gives signal s value, as the wire carries it.
const set = (s, value) => s.set(decodeValue(signalInfo.get(s).type, value));

for (const { region, steps } of plan) {
  try {
    const signals = new Map();
    const owner = createOwner(signals);
    const ctx = { table, signals, owner, page: owner, token: region.token, procedures: new Map(), shards: new Map(), forms: new Map(), dev: false, view: fakeBrowser().open().window };
    // A page's block refers to the page's signals in its table.
    if (region.table) [ctx.signalTable] = takeTable([makeDocument(h("body", {}, comment(`ts= ${region.token} ${region.table}`)))], region.token);
    // A block that reads a resource finds the results the page's table
    // carries; the suite sends no request.
    ctx.resources = resourceCache(owner, null, () => Promise.reject(new Error("the suite sends no request")));
    if (ctx.signalTable) fillResources(ctx, ctx.signalTable);
    const [fn, captures] = resolve(region.ref, region.payload, ctx);
    const slots = blockState(ctx);
    let last = null;
    const render = (ids) => {
      slots.begin(ids);
      const b = renderContext(ctx, slots);
      const html = fn(...captures)(b);
      slots.end();
      last = markers(b, html);
      const found = last.map(({ entry }) => (entry.captures ?? entry.model ?? []).filter((c) => signalInfo.has(c)).map((c) => signalInfo.get(c)));
      const signals = found.flatMap((list, i) => list.map((info) => [last[i].ref, info.id]));
      console.log(JSON.stringify({ html, signals, markers: found.map((list) => list.map((info) => [info.id, info.typeText])) }));
    };
    render(region.states);
    for (const actions of steps) {
      // An action sets a capture of the block, types into the binding at
      // index model of the last render, or waits for the lock.
      for (const a of actions) {
        if (a.kind === "lead") await laterTask();
        else set(a.kind === "capture" ? captures[a.at] : last.filter((m) => m.ref === "model")[a.at].entry.model[0], a.value);
      }
      render(null);
    }
  } catch (error) {
    console.log(JSON.stringify({ error: String(error?.stack ?? error) }));
  }
}
