// The flash a form's or a procedure's redirect carries (docs/sessions.md,
// "Flash messages"): the server keeps it in a cookie, and the destination's
// render, once, shows it. A redirect that differs from the address on screen
// only in URL state a page follows fetches that render, so the page shows
// the flash exactly once: not none (no fetch), not lost to a second fetch
// (the server's flash is gone after the first render). Both drivers.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setTimeout as sleep } from "node:timers/promises";
import { bound, h, on } from "./fakeDom.mjs";
import { SubmitEvent } from "./formFake.mjs";
import { start } from "./testStart.mjs";
import { origin, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { setup as setupApi } from "./navigateApiFake.mjs";

const wait = () => sleep(5);

// The translated form of a click handler `save.Call()`, and the text of the
// URL state.
const table = {
  c: [
    [(save) => async () => { await save.call(); }, "p"],
    [(s) => s.get(), "s"],
  ],
};

// A page whose render shows the flash, in the fake server's text.
const flashed = "|flash";

// arrange shows /a?redirect=%2F, whose key redirect the page follows, with a
// form and a button that calls a procedure, both answered with a redirect to
// `to` and a flash for the next render. The fake server keeps the flash
// until a page request has it, as the cookie does; its render writes
// the flash after the path.
const arrange = async (t, driver, to) => {
  const originals = { warn: console.warn, FormData: globalThis.FormData };
  console.warn = () => {};
  globalThis.FormData = class {
    *[Symbol.iterator]() {
      yield ["Name", "Ann"];
    }
  };
  t.after(() => {
    console.warn = originals.warn;
    globalThis.FormData = originals.FormData;
  });
  const server = { flash: false };
  const answer = (r) => {
    const text = new URL(r.url).pathname + new URL(r.url).search + (server.flash ? flashed : "");
    server.flash = false;
    return [200, "text/html", text];
  };
  let owner = null;
  const options = { answer, start: () => owner?.dispose() };
  const s = driver === "history" ? await setupHistory(t, "/a?redirect=%2F", options) : await setupApi(t, { path: "/a?redirect=%2F", ...options });
  // The page of the fake parser: the flash text becomes a flash element.
  const Parser = globalThis.DOMParser;
  globalThis.DOMParser = class {
    parseFromString(text, type) {
      const doc = new Parser().parseFromString(text.replace(flashed, ""), type);
      if (text.includes(flashed)) doc.body.appendChild(h("p", { id: "flash" }, "Saved"));
      return doc;
    }
  };
  t.after(() => (globalThis.DOMParser = Parser));
  const form = h("form", { method: "post", "data-ts-form": '["signup"]' });
  const button = h("button", { ...on("click", "c.0", ["app.save"]) });
  const shown = h("p", { id: "shown", ...bound("title", "c.1", [[0, "t", "/", ["q", "redirect", ""]]]) });
  for (const el of [shown, form, button]) s.doc.body.appendChild(el);
  const fetch = async () => {
    server.flash = true;
    const headers = { "x-templstack-redirect": to };
    return { status: 204, ok: true, headers: { get: (name) => headers[name.toLowerCase()] ?? null } };
  };
  owner = start(s.doc.body, table, { fetch });
  const senders = { form: () => form.dispatchEvent(new SubmitEvent()), procedure: () => button.dispatch("click") };
  const pages = () => s.requests.map((r) => new URL(r.url).pathname + new URL(r.url).search);
  const flashes = () => s.doc.body.querySelectorAll("p").filter((p) => p.getAttribute("id") === "flash").length;
  return { ...s, senders, pages, flashes, address: () => s.window.location.href };
};

for (const driver of ["history", "api"]) {
  for (const sender of ["form", "procedure"]) {
    test(`${driver}, ${sender}: a redirect that changes only URL state shows the flash once`, async (t) => {
      const s = await arrange(t, driver, "/a");
      assert.equal(s.flashes(), 0);
      s.senders[sender]();
      await wait();
      assert.deepEqual([s.address(), s.pages(), s.doc.body.getAttribute("class"), s.flashes()], [`${origin}/a`, ["/a"], "/a", 1]);
    });

    test(`${driver}, ${sender}: a redirect to the address on screen shows the flash once`, async (t) => {
      const s = await arrange(t, driver, "/a?redirect=%2F");
      s.senders[sender]();
      await wait();
      assert.deepEqual([s.address(), s.pages(), s.doc.body.getAttribute("class"), s.flashes()], [`${origin}/a?redirect=%2F`, ["/a?redirect=%2F"], "/a?redirect=%2F", 1]);
    });
  }
}
