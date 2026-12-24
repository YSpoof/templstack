// Clauses of the reactivity specification that other tests do not assert:
// toggles beside the page's own classes and styles, fields that follow
// their signal, procedure state across retries and pages, foreign tokens,
// redirects and equal derived slices.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { computed, effect, signal } from "../runtime.js";
import { captureErrors, start } from "./testStart.mjs";
import { readToken, runtimeUrl } from "../ownScript.js";
import { serverUrl } from "../procedure.js";
import { clobber, comment, fakeFetch, h, makeDocument } from "./fakeDom.mjs";

const marker = (kind, name, ref, payload) => ({ [`data-ts-${ref}`]: `${kind} ${name} ${JSON.stringify(payload)}` });
const text = (ref, payload, shown) => [comment(`ts$ ${ref} ${JSON.stringify(payload)}`), shown, comment("/ts$")];

test("a class a script of the page added survives a toggle switching off", async () => {
  const el = h("p", { class: "card", ...marker("c", "active", "a.0", [[0, "b", true]]) });
  const { signals } = start(makeDocument(el), { a: [[(s) => s.get(), "s"]] });
  el.classList.toggle("fromScript", true);
  signals.get("0").set(false);
  await settle();
  assert.equal(el.getAttribute("class"), "card fromScript");
});

test("another style property stays when a style toggle changes", async () => {
  const el = h("p", { style: "margin: 1px", ...marker("y", "color", "a.0", [[0, "t", "blue"]]) });
  el.style.setProperty("margin", "1px");
  const { signals } = start(makeDocument(el), { a: [[(s) => s.get(), "s"]] });
  signals.get("0").set("red");
  await settle();
  assert.equal(el.style.getPropertyValue("color"), "red");
  assert.equal(el.style.getPropertyValue("margin"), "1px");
});

test("a checkbox follows its signal to false", async () => {
  const el = h("input", { type: "checkbox", checked: "", "data-ts-model": JSON.stringify([[0, "b", true]]) });
  const { signals } = start(makeDocument(el), {});
  assert.equal(el.checked, true);
  signals.get("0").set(false);
  await settle();
  assert.equal(el.checked, false);
});

test("a select whose selected option disagrees with the signal: the signal wins at start", () => {
  const options = [h("option", { value: "x" }, "X"), h("option", { value: "y", selected: "" }, "Y")];
  const el = h("select", { "data-ts-model": JSON.stringify([[0, "t", "x"]]) }, ...options);
  assert.equal(el.value, "y", "as parsed");
  start(makeDocument(el), {});
  assert.equal(el.value, "x");
  assert.deepEqual(options.map((o) => o.selected), [true, false]);
});

// The procedure "save" with a button calling it and a text showing failed().
const procedureTable = {
  d: [
    [(p) => async () => { await p.call(); }, "p"],
    [(p) => p.failed(), "p"],
    [(p, out) => () => out.set(p.failed()), "ps"],
  ],
};
const procedurePage = (fetch) => {
  const button = h("button", marker("e", "click", "d.0", ["save"]));
  const doc = makeDocument(button, ...text("d.1", ["save"], ""));
  start(doc, procedureTable, { fetch });
  return { button, failed: () => doc.childNodes[2].data };
};

test("failed() stays set while a retry is under way and is cleared only by a success", async (t) => {
  captureErrors(t);
  const { fetch, requests } = fakeFetch();
  const { button, failed } = procedurePage(fetch);
  button.dispatch("click");
  await settle();
  requests[0].respond(500, "text/plain", "500");
  await settle();
  assert.equal(failed(), "status 500");
  button.dispatch("click");
  await settle();
  assert.equal(failed(), "status 500", "the retry is under way");
  requests[1].respond(200, "application/json", '["b",true]');
  await settle();
  assert.equal(failed(), "");
});

test("after an in-place navigation failed() is empty for the same procedure", async (t) => {
  captureErrors(t);
  const { fetch, requests } = fakeFetch();
  const first = procedurePage(fetch);
  first.button.dispatch("click");
  await settle();
  requests[0].respond(500, "text/plain", "500");
  await settle();
  assert.equal(first.failed(), "status 500");
  // The next page, started as boot starts a page reached in place.
  const probe = h("button", marker("e", "click", "d.2", ["save", [9, "t", "x"]]));
  const next = makeDocument(probe, ...text("d.1", ["save"], ""));
  const { signals } = start(next, procedureTable, { fetch });
  probe.dispatch("click");
  await settle();
  assert.equal(signals.get("9").get(), "");
});

test("markers carrying the token of an element that is not the runtime's script do not bind", async () => {
  const own = "AAAAAAAAAAAAAAAAAAAAAAAAAA";
  const other = "BBBBBBBBBBBBBBBBBBBBBBBBBB";
  const counter = (token) =>
    h("button", { "data-ts-a.0": `${token} e click [[0,"i","0"]]`, "data-ts-a.1": `${token} b title [[0,"i","0"]]` });
  const good = counter(own);
  const forged = counter(other);
  const doc = makeDocument(
    h("html", {}, h("head", {}, h("script", { src: runtimeUrl, "data-templstack-token": own })), h("body", { "data-templstack-token": other }, good, forged)),
  );
  const token = readToken(doc);
  assert.equal(token, own);
  start(doc, { a: [[(n) => () => n.set(n.get() + 1n), "s"], [(n) => n.get(), "s"]] }, { token });
  good.dispatch("click");
  forged.dispatch("click");
  await settle();
  assert.equal(good.getAttribute("title"), "1");
  assert.equal(forged.getAttribute("title"), null);
});

test("an image named firstChild on the document does not stop the walk", () => {
  const doc = makeDocument(...text("a.0", [[0, "t", "x"]], "x"));
  clobber(doc, "firstChild", h("img", { name: "firstChild" }));
  const { signals } = start(doc, { a: [[(s) => s.get(), "s"]] });
  assert.equal(signals.size, 1);
});

test("a procedure call answered with a redirect fails as a network failure; nothing follows it", async (t) => {
  const errors = captureErrors(t);
  // As a browser does: with redirect "error" the fetch rejects; otherwise it
  // would request the target.
  const { fetch, requests } = fakeFetch((r) => {
    if (r.init.redirect === "error") r.fail(new TypeError("Failed to fetch"));
    else fetch("/elsewhere");
  });
  const { button, failed } = procedurePage(fetch);
  button.dispatch("click");
  await settle();
  assert.equal(failed(), "network");
  assert.deepEqual(requests.map((r) => r.url), [serverUrl("/_templstack/call/save")]);
  assert.equal(errors.length, 1);
  assert.match(String(errors[0][1].message), /procedure save failed: network error/);
});

test("a derived value that returns an equal slice notifies nobody", async () => {
  const s = signal(1n);
  const list = computed(() => [s.get() > 0n, "x"]);
  let runs = 0;
  effect(() => (runs++, list.get()));
  s.set(2n);
  await settle();
  assert.equal(runs, 1, "an equal slice: no run");
  s.set(-1n);
  await settle();
  assert.equal(runs, 2);
});

test("a custom event bound through the event marker runs its handler when dispatched", async () => {
  const table = { a: [[(n) => () => n.set(n.get() + 1n), "s"]] };
  const el = h("div", marker("e", "my:event", "a.0", [[0, "i", "0"]]));
  const { signals } = start(makeDocument(el), table);
  el.dispatch("my:event");
  el.dispatch("my:event");
  await settle();
  assert.equal(signals.get("0").get(), 2n);
});
