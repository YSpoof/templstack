// The driver of TestFailedValues (failedvalues_test.go). The program starts
// with const urls, $, table and plan. Each entry of the plan is a page as the
// server wrote it in the default setup (its token, its signal table, its
// blocks and texts of the page region), the answer to a submission in place, if
// any, and the values the visitor then gives its states, by type. The
// driver binds the blocks and texts as the runtime does, submits the form
// through bindForm, whose request gets the answer, sets the states, and
// prints one JSON line: { html }, the markup of each block and each text as
// its text node holds it, or { error }.

const { renderContext } = await import(urls.render);
const { blockState } = await import(new URL("blockSlots.js", urls.render));
const { resolve, signalInfo } = await import(urls.wire);
const { createOwner } = await import(urls.reactive);
const { takeTable } = await import(urls.table);
const { resourceCache } = await import(urls.resource);
const { bindForm } = await import(urls.form);
const { comment, h, makeDocument, withWindow } = await import(urls.dom);
const { EmptyFormData, SubmitEvent, response } = await import(new URL("formFake.mjs", urls.dom));
const { settle } = await import(new URL("taskEnd.mjs", urls.dom));
await import(urls.forms);
globalThis.FormData = EmptyFormData;

for (const page of plan) {
  const owner = createOwner(new Map());
  try {
    const el = h("form", { method: "post" });
    const view = withWindow(makeDocument(h("html", {}, h("body", {}, el))), "http://localhost/failedvalues");
    const fetch = async () => response(page.answer.status, { "Content-Type": page.answer.type }, page.answer.body);
    const ctx = { table, signals: owner.signals, owner, page: owner, token: page.token, procedures: new Map(), shards: new Map(), forms: new Map(), dev: false, view, fetch };
    ctx.resources = resourceCache(owner, null, () => Promise.reject(new Error("the suite asks for no resource")));
    [ctx.signalTable] = takeTable([makeDocument(h("body", {}, comment(`ts= ${page.token} ${page.table}`)))], page.token);
    const bound = page.parts.map((part) => {
      const [fn, captures] = resolve(part.ref, part.payload, ctx);
      if (!part.block) return () => fn(...captures);
      const slots = blockState(ctx);
      return () => {
        slots.begin(null);
        const html = fn(...captures)(renderContext(ctx, slots));
        slots.end();
        return html;
      };
    });
    if (page.answer) {
      bindForm(el, page.marker, ctx);
      el.dispatchEvent(new SubmitEvent());
      await settle();
    }
    for (const s of ctx.signals.values()) {
      const typeText = signalInfo.get(s)?.typeText; // none for a derived value
      if (typeText !== undefined && Object.hasOwn(page.set, typeText)) s.set(page.set[typeText]);
    }
    console.log(JSON.stringify({ html: bound.map((render) => render()) }));
  } catch (error) {
    console.log(JSON.stringify({ error: String(error?.stack ?? error) }));
  } finally {
    owner.dispose();
  }
}
