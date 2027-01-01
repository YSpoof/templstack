// The pending state of a procedure call and of a form's submission whose
// answer is a redirect, when another navigation takes the place of the
// redirect's before its destination is shown: it stays until that one ended
// (its page shown, failed, refused or stopped), under both drivers.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as aTurn, setTimeout as sleep } from "node:timers/promises";
import * as $ from "../expr.js";
import { comment, h, on, testBuild } from "./fakeDom.mjs";
import { EmptyFormData, response, SubmitEvent } from "./formFake.mjs";
import { start } from "./testStart.mjs";
import { quiet, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { setup as setupApi } from "./navigateApiFake.mjs";
import { optIn, withTransitions } from "./transitionFake.mjs";

// settle lets a navigation run, the timers of an abort (0 ms) included.
const settle = async () => {
  await sleep(5);
  for (let i = 0; i < 8; i++) await aTurn();
};

const table = {
  c: [
    [(save) => async () => { await save.call(); }, "p"], // c.0
    [(save) => (save.pending() ? "busy" : "idle"), "p"], // c.1
    [(signup) => (signup.pending() ? "busy" : "idle"), "F"], // c.2
    [(dirty) => dirty.get(), "s"], // c.3, the leave guard
  ],
};
const shown = (ref, payload) => [comment(`ts$ ${ref} ${JSON.stringify(payload)}`), "idle", comment("/ts$")];

// The drivers' differences: click(path) follows a link to path (with the
// History driver the one of an id, when given), back() goes back one entry, fragment() follows a link to #x of the page.
const drivers = {
  history: async (t, options) => {
    const s = await setupHistory(t, "/a", options);
    return {
      ...s,
      click: (path, id = `link${path}`) => {
        if (s.doc.getElementById(id) === null) s.doc.body.appendChild(h("a", { href: path, id }));
        return s.click(id);
      },
      back: () => s.history.back(),
      fragment: () => s.window.followFragment("#x"),
    };
  },
  api: (t, options) => apiDriver(t, options),
  "api without precommit": (t, options) => apiDriver(t, { ...options, precommit: false }),
};
const apiDriver = async (t, options) => {
  const s = await setupApi(t, options);
  return {
    ...s,
    click: (path) => s.window.go({ url: path, sourceElement: s.doc.body.appendChild(h("a", { href: path })) }),
    back: () => s.window.go({ url: "/a", navigationType: "traverse", key: "k0", cancelable: false }),
    fragment: () => s.window.go({ url: "#x", hashChange: true }),
  };
};

// arrange shows /a, or from after a link to it, with a button that calls a
// procedure and a form, both answered with a redirect to /b that emits
// app:saved, and starts sender: the destination's request is under way, and
// waits, as every later one, for answer(path). state() is the sender's
// pending state, seen the events dispatched. released: showing a page
// releases the one on screen, as the runtime's boot does; its state is then
// frozen, so the tests that read it afterwards leave it out.
const arrange = async (t, driver, sender, { from = "/a", released = false, guard = false } = {}) => {
  quiet(t);
  const FormData = globalThis.FormData;
  globalThis.FormData = EmptyFormData;
  t.after(() => (globalThis.FormData = FormData));
  let owner = null;
  let slow = false;
  const s = await drivers[driver](t, {
    answer: (r) => (slow ? null : [200, "text/html", new URL(r.url).pathname]),
    start: () => released && owner?.dispose(),
  });
  if (from !== "/a") {
    s.click(from);
    await settle();
  }
  slow = true;
  Object.setPrototypeOf(s.window, { dispatchEvent: (event) => s.window.fire(event.type, event) });
  const seen = [];
  s.window.addEventListener("app:saved", (event) => seen.push(event.detail));
  const form = h("form", { method: "post", "data-ts-form": '["signup"]' });
  const button = h("button", on("click", "c.0", ["app.save"]));
  const texts = { procedure: h("p", {}, shown("c.1", ["app.save"])), form: h("p", {}, shown("c.2", [["signup", {}]])) };
  for (const el of [form, button, texts.procedure, texts.form]) s.doc.body.appendChild(el);
  if (guard) s.doc.body.appendChild(h("form", { "data-ts-c.3": `g leave ${JSON.stringify([[0, "b", true], "Leave?"])}` }));
  const headers = { "X-Templstack-Redirect": "/b", "X-Templstack-Emit": '[["app:saved","x"]]' };
  owner = start(s.doc.body, table, { fetch: async () => response(204, headers) });
  const body = s.doc.body;
  const state = () => texts[sender].textContent;
  const under = (path) => s.requests.findLast((r) => new URL(r.url).pathname === path && !r.aborted);
  const answer = async (path, status = 200) => {
    if (status === 200) under(path).respond(200, "text/html", path, "", { "X-Templstack-Page": testBuild });
    else under(path).respond(status, "text/plain", "down");
    await settle();
  };
  if (sender === "form") form.dispatchEvent(new SubmitEvent());
  else button.dispatch("click");
  await settle();
  assert.ok(under("/b"), "the destination is being fetched");
  assert.equal(state(), "busy");
  return { ...s, state, seen, under, answer, left: () => s.doc.body !== body };
};

const redirect = (to) => $.follow(to, { replace: true, external: true, redirect: true });

for (const driver of Object.keys(drivers)) {
  for (const sender of ["procedure", "form"]) {
    const name = `${driver}, ${sender}`;

    for (const [what, supersede] of [
      ["a link", (s) => s.click("/c")],
      ["another part's redirect", () => redirect("/c")],
    ]) {
      test(`${name}: superseded by ${what}, pending until that page is shown`, async (t) => {
        const s = await arrange(t, driver, sender);
        supersede(s);
        await settle();
        assert.equal(s.under("/b"), undefined, "the redirect's navigation was aborted");
        assert.deepEqual([s.left(), s.state()], [false, "busy"], "no page is shown yet");
        await s.answer("/c");
        assert.deepEqual([s.left(), s.state(), s.seen], [true, "idle", []]);
      });
    }

    test(`${name}: superseded twice, pending until the last page is shown`, async (t) => {
      const s = await arrange(t, driver, sender);
      redirect("/c");
      await settle();
      s.click("/d");
      await settle();
      assert.deepEqual([s.under("/c"), s.state()], [undefined, "busy"]);
      await s.answer("/d");
      assert.deepEqual([s.left(), s.state()], [true, "idle"]);
    });

    test(`${name}: the page of the navigation that took its place gets none of its events`, async (t) => {
      const s = await arrange(t, driver, sender, { released: true });
      redirect("/c");
      await settle();
      await s.answer("/c");
      assert.deepEqual([s.left(), s.seen], [true, []]);
    });

    // The destination was shown: what it starts next took no one's place.
    test(`${name}: a destination that navigates on as it is shown gets the events, and nothing waits for the next page`, async (t) => {
      for (const released of [true, false]) {
        const s = await arrange(t, driver, sender, { released });
        s.doc.addEventListener("templstack:navigate", () => $.go("/c", false), { once: true });
        await s.answer("/b");
        assert.ok(s.under("/c"), "the next page is being fetched");
        if (released) assert.deepEqual(s.seen, ["x"]);
        else assert.equal(s.state(), "idle");
        await s.answer("/c");
      }
    });

    // The runtime loads the page as a document then: pending until the page
    // is hidden, as for a redirect's own document load.
    test(`${name}: superseded by a navigation that fails, pending until the document load leaves the page`, async (t) => {
      const s = await arrange(t, driver, sender);
      s.window.holdUnload = true;
      s.click("/c");
      await settle();
      await s.answer("/c", 500);
      assert.deepEqual([s.window.loads.length, s.state()], [1, "busy"]);
      s.window.fire("pagehide", { persisted: false });
      await settle();
      assert.deepEqual([s.state(), s.seen], ["idle", []]);
    });

    // Refused after the fetch started, as a layouts' guard refuses.
    test(`${name}: superseded by a navigation that is refused, pending until then`, async (t) => {
      const s = await arrange(t, driver, sender);
      redirect("/c");
      await settle();
      assert.equal(s.state(), "busy");
      s.under("/c").respond(204, "", "", "", { "X-Templstack-Redirect": "//evil.test/", "X-Templstack-Page": testBuild });
      await settle();
      assert.deepEqual([s.left(), s.window.loads, s.state(), s.seen], [false, [], "idle", []]);
    });

    // Under the Navigation API the browser aborted the redirect's before the
    // guard was asked: nothing is under way any more. The History driver
    // asks first: the redirect's goes on.
    test(`${name}: a link the leave guard kept leaves nothing pending for good`, async (t) => {
      const s = await arrange(t, driver, sender, { guard: true });
      const asked = [];
      s.window.confirm = (message) => asked.push(message) === 0;
      s.click("/c");
      await settle();
      assert.deepEqual([asked, s.under("/c")], [["Leave?"], undefined]);
      if (driver === "history") {
        assert.equal(s.state(), "busy", "the redirect's own navigation goes on");
        await s.answer("/b");
      }
      assert.deepEqual([s.left(), s.state()], [driver === "history", "idle"]);
    });

    test(`${name}: superseded by a back, pending until its page is shown`, async (t) => {
      const s = await arrange(t, driver, sender, { from: "/z" });
      s.back();
      await settle();
      assert.deepEqual([s.under("/b"), s.left(), s.state()], [undefined, false, "busy"]);
      await s.answer("/a");
      assert.deepEqual([s.left(), s.state()], [true, "idle"]);
    });

    test(`${name}: superseded by a move within the page, no longer pending`, async (t) => {
      const s = await arrange(t, driver, sender);
      s.fragment();
      await settle();
      assert.deepEqual([s.under("/b"), s.left(), s.state()], [undefined, false, "idle"]);
    });
  }
}

// The redirect's page waits for the capture of a view transition while a link
// without one is shown first: the page on screen then is the link's. The
// Navigation API ends the aborted navigation at the click, before any swap.
for (const sender of ["procedure", "form"]) {
  test(`history, ${sender}: a page shown while the redirect's waits in its view transition gets none of its events`, async (t) => {
    const s = await arrange(t, "history", sender, { released: true });
    optIn(s);
    const calls = withTransitions(s.doc, { hold: true });
    await s.answer("/b");
    assert.deepEqual([calls.length, s.left()], [1, false], "the capture is awaited");
    s.doc.body.appendChild(h("a", { href: "/c", id: "plain", "data-templstack-transition": "off" }));
    s.click("/c", "plain");
    await settle();
    await s.answer("/c");
    assert.deepEqual([calls.length, s.doc.body.getAttribute("class")], [1, "/c"]);
    calls[0].release();
    await settle();
    assert.deepEqual([s.doc.body.getAttribute("class"), s.seen], ["/c", []]);
  });
}

// The visitor stops the navigation that took the redirect's place.
for (const sender of ["procedure", "form"]) {
  for (const driver of ["api", "api without precommit"]) {
    test(`${driver}, ${sender}: superseded by a navigation the visitor stops, pending until then`, async (t) => {
      const s = await arrange(t, driver, sender);
      const controller = new AbortController();
      s.window.go({ url: "/c", sourceElement: s.doc.body.appendChild(h("a", { href: "/c" })) }, controller);
      await settle();
      assert.equal(s.state(), "busy");
      s.window.stop(controller);
      await settle();
      assert.deepEqual([s.left(), s.state()], [false, "idle"]);
    });
  }
}

// An address outside the application loads as a document: the page is left.
for (const sender of ["procedure", "form"]) {
  for (const driver of ["api", "api without precommit"]) {
    test(`${driver}, ${sender}: superseded by ui.Go to another site, pending until the page is left`, async (t) => {
      const s = await arrange(t, driver, sender);
      s.window.holdUnload = true;
      $.go("https://pay.test/", false, true);
      await s.window.go({ url: "https://pay.test/", canIntercept: false }); // as location.assign does
      await settle();
      assert.deepEqual([s.window.loads, s.state()], [[["assign", "https://pay.test/"]], "busy"]);
      s.window.fire("pagehide", { persisted: false });
      await settle();
      assert.equal(s.state(), "idle");
    });

    test(`${driver}, ${sender}: superseded by a link the browser follows itself, no longer pending`, async (t) => {
      const s = await arrange(t, driver, sender);
      await s.window.go({ url: "https://pay.test/", canIntercept: false });
      await settle();
      assert.deepEqual([s.under("/b"), s.state()], [undefined, "idle"]);
    });
  }
}
