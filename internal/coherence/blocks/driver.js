// The driver of the coherence suite of blocks (blocks_test.go). The program
// starts with const urls, token, plan and table; table's source refers to $,
// the expression helpers. For each region of the plan it renders the block's
// function as the browser does, with the captures decoded from the payload
// the server wrote, and prints one JSON line: { html } or { error }.

const { renderContext, blockState } = await import(urls.render);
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
    console.log(JSON.stringify({ html: fn(...captures)(renderContext(ctx, slots)) }));
  } catch (error) {
    console.log(JSON.stringify({ error: String(error?.stack ?? error) }));
  }
}
