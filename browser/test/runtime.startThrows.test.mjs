// A start that throws half way still lets the links it bound be marked:
// marking.later, which holds the walk's marks back until the end pass, is
// shared by every context copied from the page's, so a shard answer after
// the failure marks its links to the page on screen.
import { test } from "node:test";
import assert from "node:assert/strict";
import { start } from "../runtime.js";
import { captureErrors } from "./testStart.mjs";
import { settle } from "./taskEnd.mjs";
import { comment, fakeFetch, h, makeDocument, testToken, withToken, withWindow } from "./fakeDom.mjs";

test("a start whose walk throws on a marker: the links bound and a later shard answer's are marked", async () => {
  const { fetch } = fakeFetch(() => [200, "text/html", "<nav>"]);
  // The shard is bound before the marker the walk fails on.
  const broken = comment("ts$ f.0 []");
  const doc = makeDocument(h("html", {}, h("body", {}, comment(`ts# menu 1 ${JSON.stringify([[0, "t", ""]])}`), comment("/ts#"), h("a", { href: "/posts", id: "before" }), broken, comment("/ts$"))));
  withWindow(doc, "https://site.test/posts");
  withToken(doc);
  doc.markerToken = testToken;
  // The walk's read of the marker fails, once, after the shard bound its
  // signal: the signal table's search before the walk and the fake
  // document's own searches read it too.
  const signals = new Map();
  const data = broken.data;
  let fails = true;
  Object.defineProperty(broken, "data", {
    get() {
      if (!fails || !signals.has("0")) return data;
      fails = false;
      throw new Error("broken marker");
    },
  });
  doc.fragments.set("<nav>", () => h("a", { href: "/posts", id: "inShard" }));
  assert.throws(() => start(doc, {}, { fetch, signals, token: testToken }), /broken marker/);
  assert.equal(doc.getElementById("before").getAttribute("aria-current"), "page", "the links already bound are marked");
  signals.get("0").set("x");
  for (let i = 0; i < 5; i++) await settle();
  assert.equal(doc.getElementById("inShard").getAttribute("aria-current"), "page");
});

test("a start that throws, then fails to mark its links: the start's error is thrown, the marking's logged", (t) => {
  const errors = captureErrors(t);
  // As above: the walk fails on the marker once the shard bound its signal.
  const broken = comment("ts$ f.0 []");
  const body = h("body", {}, comment(`ts# menu 1 ${JSON.stringify([[0, "t", ""]])}`), comment("/ts#"), h("a", { href: "/posts" }), broken, comment("/ts$"));
  const doc = makeDocument(h("html", {}, body));
  withWindow(doc, "https://site.test/posts");
  withToken(doc);
  doc.markerToken = testToken;
  const signals = new Map();
  const data = broken.data;
  let fails = true;
  Object.defineProperty(broken, "data", {
    get() {
      if (!fails || !signals.has("0")) return data;
      fails = false;
      throw new Error("broken marker");
    },
  });
  // The marking's search of the links fails, as on a half-bound page; the
  // body's prototype of its own keeps the other elements' members as they are.
  const proto = Object.getPrototypeOf(body);
  Object.setPrototypeOf(body, Object.create(proto, {
    querySelectorAll: {
      value(selector) {
        if (selector.startsWith("a[href]")) throw new Error("half bound");
        return proto.querySelectorAll.call(this, selector);
      },
    },
  }));
  assert.throws(() => start(doc, {}, { fetch: fakeFetch().fetch, signals, token: testToken }), /broken marker/);
  assert.deepEqual(errors.map(([message, error]) => [message, error.message]), [["templstack: the links of the page were not marked", "half bound"]]);
});
