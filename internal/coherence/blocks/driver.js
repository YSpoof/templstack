// The driver of the coherence suite of blocks (blocks_test.go). The program
// starts with const urls, token, plan and table; table's source refers to $,
// the expression helpers. For each region of the plan it renders the block's
// function as the browser does, with the captures decoded from the payload
// the server wrote, and prints one JSON line: { html } or { error }.

const { renderContext, blockState, segment } = await import(urls.render);
const { resolve } = await import(urls.wire);
const { createOwner } = await import(urls.reactive);

for (const region of plan) {
  try {
    const signals = new Map();
    const owner = createOwner(signals);
    const ctx = { table, signals, owner, page: owner, token: region.token, procedures: new Map(), shards: new Map(), forms: new Map(), dev: false };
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
    console.log(JSON.stringify({ html: b.html }));
  } catch (error) {
    console.log(JSON.stringify({ error: String(error?.stack ?? error) }));
  }
}
