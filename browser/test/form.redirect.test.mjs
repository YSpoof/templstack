// The events of a redirect answer (cx.Emit with a redirect), under the real
// History driver: a form's submission in place and a procedure call get the
// same answer, and the destination is shown in place, refused, loaded as a
// document, fails to load, or is superseded by another navigation. The
// events are for the destination's page: they are dispatched only once it is
// shown in place (browser-runtime, "Emitted events are dispatched on the
// window"; forms, "Events of a submission in place").
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle, setTimeout as sleep } from "node:timers/promises";
import { h, on } from "./fakeDom.mjs";
import { start } from "./testStart.mjs";
import { origin, pageHeader, setup } from "./navigateHistoryFake.mjs";
import { releaseDelay } from "../documentLoad.js";

const wait = () => sleep(5);

// SubmitEvent stands for the browser's: members on the prototype, as the
// runtime reads them.
class SubmitEvent {
  #prevented = false;
  get type() {
    return "submit";
  }
  get defaultPrevented() {
    return this.#prevented;
  }
  get submitter() {
    return null;
  }
  preventDefault() {
    this.#prevented = true;
  }
}

// The translated form of a click handler `save.Call()`.
const table = { c: [[(save) => async () => { await save.call(); }, "p"]] };

// arrange shows /a under the History driver with a form and a button that
// calls a procedure, both answered with a redirect to `to` that emits
// app:saved. The page on screen is released when another is shown, as the
// runtime's boot does. seen records each app:saved with the page on screen
// (the body's class) when it was dispatched. answer answers the fetches of
// the navigation; unanswered ones wait in requests.
const arrange = async (t, to, answer) => {
  const errors = [];
  const originals = { error: console.error, warn: console.warn, FormData: globalThis.FormData };
  console.error = (...args) => String(args[0]).includes("did not find its own script element") || errors.push(String(args[0]));
  console.warn = () => {};
  globalThis.FormData = class {
    *[Symbol.iterator]() {
      yield ["Name", "Ann"];
    }
  };
  t.after(() => {
    console.error = originals.error;
    console.warn = originals.warn;
    globalThis.FormData = originals.FormData;
  });
  let owner = null;
  const s = await setup(t, "/a", {
    answer,
    // The fake window's events, reached through a prototype as the runtime
    // reaches the DOM.
    before: (window) => Object.setPrototypeOf(window, { dispatchEvent: (event) => window.fire(event.type, event) }),
    start: () => owner?.dispose(),
  });
  const seen = [];
  s.window.addEventListener("app:saved", (event) => seen.push([event.detail, s.doc.body.getAttribute("class")]));
  const form = h("form", { method: "post", "data-ts-form": '["signup"]' });
  const button = h("button", { ...on("click", "c.0", ["app.save"]) });
  s.doc.body.appendChild(form);
  s.doc.body.appendChild(button);
  const posted = [];
  const fetch = async (url) => {
    posted.push(new URL(url).pathname + new URL(url).search);
    const headers = { "x-templstack-redirect": to, "x-templstack-emit": '[["app:saved","x"]]' };
    return { status: 204, ok: true, headers: { get: (name) => headers[name.toLowerCase()] ?? null } };
  };
  owner = start(s.doc.body, table, { fetch });
  const senders = {
    form: () => form.dispatchEvent(new SubmitEvent()),
    procedure: () => button.dispatch("click"),
  };
  return { ...s, seen, errors, posted, senders };
};

const page = (r) => [200, "text/html", new URL(r.url).pathname];

for (const sender of ["form", "procedure"]) {
  test(`${sender}: the events of a redirect shown in place are dispatched on the destination`, async (t) => {
    const { seen, senders, path, window } = await arrange(t, "/b", page);
    senders[sender]();
    await wait();
    assert.equal(path(), "/b");
    assert.deepEqual(seen, [["x", "/b"]]);
    assert.deepEqual(window.loads, []);
  });

  test(`${sender}: a refused destination dispatches none`, async (t) => {
    const { seen, senders, path, requests } = await arrange(t, "//evil.test/", page);
    senders[sender]();
    await wait();
    assert.equal(path(), "/a");
    assert.deepEqual(requests, []);
    assert.deepEqual(seen, []);
  });

  test(`${sender}: a destination loaded as a document dispatches none on the page left`, async (t) => {
    const { seen, senders, path, window } = await arrange(t, "https://pay.test/checkout", page);
    senders[sender]();
    await wait();
    assert.equal(path(), "/a");
    assert.deepEqual(window.loads, [["assign", "https://pay.test/checkout"]]);
    assert.deepEqual(seen, []);
  });

  test(`${sender}: a destination that fails to load dispatches none on the page left`, async (t) => {
    const { seen, senders, path, window } = await arrange(t, "/b", (r) => (new URL(r.url).pathname === "/b" ? [500, "text/plain", "down"] : page(r)));
    senders[sender]();
    await wait();
    assert.equal(path(), "/a");
    assert.deepEqual(window.loads, [["assign", `${origin}/b`]]);
    assert.deepEqual(seen, []);
  });

  // The submission stays pending while the document loads; a link followed
  // in place meanwhile cancels that load, so the page is never hidden and
  // the release comes after 30 seconds: the events are dropped, not
  // dispatched on the page now on screen.
  test(`${sender}: a redirect that loads a document dispatches none on a page shown in place before the release`, async (t) => {
    const { seen, senders, path, window, click } = await arrange(t, "https://pay.test/checkout", page);
    window.holdUnload = true;
    t.mock.timers.enable({ apis: ["setTimeout"] });
    const flush = async () => {
      for (let i = 0; i < 20; i++) await settle();
    };
    senders[sender]();
    await flush();
    assert.deepEqual(window.loads, [["assign", "https://pay.test/checkout"]]);
    click("to/c");
    await flush();
    assert.equal(path(), "/c");
    t.mock.timers.tick(releaseDelay);
    await flush();
    assert.deepEqual(seen, []);
  });

  // The visitor follows a link while the redirect's destination loads: the
  // page that link shows is not the one the events are for.
  test(`${sender}: a redirect superseded by another navigation dispatches none while the page left is on screen`, async (t) => {
    const { seen, senders, path, click, requests } = await arrange(t, "/b", (r) => (new URL(r.url).pathname === "/b" ? null : undefined));
    senders[sender]();
    await wait();
    assert.equal(requests.length, 1, "the destination is being fetched");
    click("to/c");
    await wait();
    assert.equal(path(), "/a", "the link's page is still loading");
    assert.deepEqual(seen, []);
    requests[1].respond(200, "text/html", "/c", "", pageHeader);
    await wait();
    assert.equal(path(), "/c");
    assert.deepEqual(seen, []);
  });
}
