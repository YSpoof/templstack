// A mutation's redirect is never a change of URL state alone: a form's and
// a procedure's redirect to an address that differs from the one on screen
// only in URL state fetch the destination and show it, under both drivers,
// as one to another page does; the page answered (a flash waiting in it)
// is fetched once. A redirect to exactly the address on screen reads the
// page again.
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

const answer = (r) => [200, "text/html", new URL(r.url).pathname + new URL(r.url).search];

// arrange shows /a?redirect=%2F, whose redirect key is URL state the page
// follows, with a form and a button that calls a procedure, both answered
// with a redirect to `to`.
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
  let owner = null;
  const options = { answer, start: () => owner?.dispose() };
  const s = driver === "history" ? await setupHistory(t, "/a?redirect=%2F", options) : await setupApi(t, { path: "/a?redirect=%2F", ...options });
  const form = h("form", { method: "post", "data-ts-form": '["signup"]' });
  const button = h("button", { ...on("click", "c.0", ["app.save"]) });
  const shown = h("p", { id: "shown", ...bound("title", "c.1", [[0, "t", "/", ["q", "redirect", ""]]]) });
  for (const el of [shown, form, button]) s.doc.body.appendChild(el);
  const posted = [];
  const fetch = async (url) => {
    posted.push(new URL(url).pathname);
    const headers = { "x-templstack-redirect": to };
    return { status: 204, ok: true, headers: { get: (name) => headers[name.toLowerCase()] ?? null } };
  };
  owner = start(s.doc.body, table, { fetch });
  const senders = { form: () => form.dispatchEvent(new SubmitEvent()), procedure: () => button.dispatch("click") };
  const pages = () => s.requests.map((r) => new URL(r.url).pathname + new URL(r.url).search);
  return { ...s, senders, posted, pages, address: () => s.window.location.href };
};

for (const driver of ["history", "api"]) {
  for (const sender of ["form", "procedure"]) {
    test(`${driver}, ${sender}: a redirect that changes only URL state fetches the destination once and shows it`, async (t) => {
      const s = await arrange(t, driver, "/a");
      s.senders[sender]();
      await wait();
      assert.equal(s.posted.length, 1);
      assert.deepEqual([s.address(), s.pages(), s.doc.body.getAttribute("class")], [`${origin}/a`, ["/a"], "/a"]);
    });

    test(`${driver}, ${sender}: a redirect to the address on screen reads the page again`, async (t) => {
      const s = await arrange(t, driver, "/a?redirect=%2F");
      s.senders[sender]();
      await wait();
      assert.deepEqual([s.address(), s.pages(), s.doc.body.getAttribute("class")], [`${origin}/a?redirect=%2F`, ["/a?redirect=%2F"], "/a?redirect=%2F"]);
    });
  }
}
