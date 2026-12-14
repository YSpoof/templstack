import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { start } from "./testStart.mjs";
import { h, makeDocument, serialize, withToken } from "./fakeDom.mjs";

// toggle builds the marker of a class (c) or style (y) toggle.
const toggle = (kind, name, ref, payload) => ({ [`data-ts-${ref}`]: `${kind} ${name} ${JSON.stringify(payload)}` });

const table = { a: [[(s) => s.get(), "s"], [(s) => s.get(), "s"]] };

test("a class toggle follows a boolean, without writing on the first run", async () => {
  const el = h("p", { class: "card", ...toggle("c", "active", "a.0", [[0, "b", true]]) });
  const doc = withToken(makeDocument(el));
  const before = serialize(doc);
  const { signals } = start(doc, table);
  assert.equal(serialize(doc), before, "the server's class list is trusted");
  signals.get("0").set(false);
  await settle();
  assert.equal(el.getAttribute("class"), "card");
  signals.get("0").set(true);
  await settle();
  assert.equal(el.getAttribute("class"), "card active");
  assert.ok(el.classList.contains("active"));
});

test("a class toggle applies a Tailwind name with variants and arbitrary values", async () => {
  const el = h("p", { class: "card", ...toggle("c", "[&>p]:mt-2", "a.0", [[0, "b", false]]) });
  const { signals } = start(withToken(makeDocument(el)), table);
  signals.get("0").set(true);
  await settle();
  assert.ok(el.classList.contains("[&>p]:mt-2"));
  assert.equal(el.getAttribute("class"), "card [&>p]:mt-2");
});

test("two class toggles on one element are independent", async () => {
  const el = h("p", { ...toggle("c", "odd", "a.0", [[0, "b", false]]), ...toggle("c", "big", "a.1", [[1, "b", false]]) });
  const { signals } = start(makeDocument(el), table);
  signals.get("0").set(true);
  signals.get("1").set(true);
  await settle();
  signals.get("0").set(false);
  await settle();
  assert.equal(el.getAttribute("class"), "big");
});

test("a style toggle sets a property and removes it for the empty string", async () => {
  const el = h("p", { style: "color: blue", ...toggle("y", "color", "a.0", [[0, "t", "blue"]]) });
  const { signals } = start(makeDocument(el), table);
  assert.equal(el.style.getPropertyValue("color"), "blue", "the first run does not write");
  signals.get("0").set("red");
  await settle();
  assert.equal(el.style.getPropertyValue("color"), "red");
  signals.get("0").set("");
  await settle();
  assert.equal(el.style.properties.has("color"), false);
});

test("a style toggle sets custom properties", async () => {
  const el = h("p", toggle("y", "--accent-color", "a.0", [[0, "t", ""]]));
  const { signals } = start(makeDocument(el), table);
  signals.get("0").set("#f00");
  await settle();
  assert.equal(el.style.getPropertyValue("--accent-color"), "#f00");
});

