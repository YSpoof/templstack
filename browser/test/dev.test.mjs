import { test } from "node:test";
import assert from "node:assert/strict";
import { decide, eventsPath, install } from "../dev.js";
import { serverUrl } from "../procedure.js";
import { FakeEventSource, h, makeDocument } from "./fakeDom.mjs";

test("the first identity is remembered; only a different one means reload", () => {
  assert.deepEqual(decide(null, "one"), ["one", false]);
  assert.deepEqual(decide("one", "one"), ["one", false]);
  assert.deepEqual(decide("one", "two"), ["one", true]);
  assert.deepEqual(decide(null, ""), ["", false], "an empty identity counts too");
  assert.deepEqual(decide("", "x"), ["", true]);
});

// page builds a document whose framework script carries the dev attribute
// or not, installs the watcher and returns it with the reloads it asked for.
// dev is false for no attribute, or the attribute's value ("" for none).
const page = (dev) => {
  const script = h("script", { type: "module", src: "/_templstack/runtime.js", ...(dev === false ? {} : { "data-templstack-dev": dev }) });
  const doc = makeDocument(h("html", {}, h("head", {}, script), h("body", {})));
  FakeEventSource.instances.length = 0;
  const reloads = [];
  const source = install(doc, dev === false ? null : dev, { EventSource: FakeEventSource, reload: () => reloads.push(true) });
  return { source, reloads };
};

test("without the attribute nothing connects", () => {
  const { source } = page(false);
  assert.equal(source, null);
  assert.equal(FakeEventSource.instances.length, 0);
});

test("the same identity again, as after a reconnect, does nothing", () => {
  const { source, reloads } = page("");
  assert.equal(source.url, serverUrl(eventsPath));
  source.emit("message", "one");
  source.emit("error"); // the stream dropped; the browser reconnects
  source.emit("message", "one");
  assert.deepEqual(reloads, []);
  assert.equal(source.closed, false);
});

test("a different identity reloads once", () => {
  const { source, reloads } = page("");
  source.emit("message", "one");
  source.emit("error");
  source.emit("message", "two");
  source.emit("message", "three");
  assert.deepEqual(reloads, [true]);
  assert.equal(source.closed, true);
});

test("errors of the stream are not logged", (t) => {
  const logged = [];
  const original = console.error;
  console.error = (...args) => logged.push(args);
  t.after(() => (console.error = original));
  const { source } = page("");
  source.emit("error");
  source.emit("error");
  assert.deepEqual(logged, []);
});

test("the page's own identity counts from the start", () => {
  const { source, reloads } = page("one");
  source.emit("message", "one");
  source.emit("error");
  source.emit("message", "one");
  assert.deepEqual(reloads, []);
});

test("a page whose stream first reaches a newer process reloads", () => {
  const { source, reloads } = page("one");
  source.emit("message", "two"); // the first message is already another build
  assert.deepEqual(reloads, [true]);
});

// A rebuild reloads through the installed navigation, without asking the
// leave guard: one reload, with the guard suspended (add-build-check).
test("a rebuild reloads through the navigation without asking", async (t) => {
  const { navigateWith } = await import("../expr.js");
  const asked = [];
  navigateWith({ go: async () => {}, back: () => {}, reload: (options) => (asked.push(options), true) });
  t.after(() => navigateWith(null));
  const doc = makeDocument(h("html", {}, h("head", {}), h("body", {})));
  FakeEventSource.instances.length = 0;
  const source = install(doc, "", { EventSource: FakeEventSource });
  source.emit("message", "one");
  source.emit("message", "two");
  assert.deepEqual(asked, [{ ask: false }]);
});
