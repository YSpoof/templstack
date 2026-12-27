// An ssr=false page (pages.js csr) whose view declares a shadow root
// (<template shadowrootmode>): a document load of it answers an empty region,
// so the browser's render is the only one there is, and nothing differs from
// it. The page is shown, by its boot, by a link's view navigation and by the
// server's whole page alike; no document load, which would render it the
// same way again (bootView.js), and for the boot leave a blank region.
import { test } from "node:test";
import assert from "node:assert/strict";
import { bootView } from "../bootView.js";
import { regionOf } from "../region.js";
import { Template, h } from "./fakeDom.mjs";
import { settle, setup } from "./navigateViewFake.mjs";

const shadowView = {
  default: [() => () => '<div id="host"><template shadowrootmode="open"><p>in the shadow tree</p></template></div>', ["t", "q", "p"]],
  handles: ["posts.list", "app.save"],
  code: null,
  reads: (c0) => [[1, [c0]]],
};

/** host is the element as the server's whole page holds it. */
const host = () => {
  const template = new Template({ fragments: new Map() });
  template.setAttribute("shadowrootmode", "open");
  return h("div", { id: "host" }, template);
};

const open = async (t, options = {}) => {
  const logged = [];
  t.mock.method(console, "error", (...args) => logged.push(args.join(" ")));
  t.mock.method(console, "warn", (...args) => logged.push(args.join(" ")));
  const s = await setup(t, { module: shadowView, csr: ["/{}"], loaded: false, extra: () => ({ region: [host()] }), ...options });
  return { ...s, logged, loaded: () => s.window.loads.map(([how, url]) => [how, new URL(url).pathname]) };
};

/** boot shows s as a document load of the ssr=false page /a leaves it, and boots it. */
const boot = async (s) => {
  const { start, end } = regionOf(s.doc);
  while (start.nextSibling !== end) start.parentNode.removeChild(start.nextSibling);
  const items = new Map();
  s.window.sessionStorage = { getItem: (key) => items.get(key) ?? null, setItem: (key, value) => items.set(key, String(value)), removeItem: (key) => items.delete(key) };
  await bootView(s.doc, Promise.resolve({ default: ["/", "/{}", "/{}/{}"], views: { "/{}": s.view }, csr: ["/{}"] }));
  await settle();
  return items;
};

test("an ssr=false page whose view declares a shadow root is shown by its boot, and by a link to it", async (t) => {
  const s = await open(t);
  const marks = await boot(s);
  assert.deepEqual([s.methods(), s.renders, s.loaded(), s.logged, marks.size], [["POST /a"], ["browser"], [], [], 0]);
  assert.notEqual(s.doc.getElementById("host"), null);
  s.click("to/b");
  await settle();
  assert.deepEqual([s.methods(), s.renders, s.loaded(), s.logged], [["POST /a", "POST /b"], ["browser", "browser"], [], []]);
});

test("the server's whole page of an ssr=false page that declares a shadow root is shown in place too", async (t) => {
  const s = await open(t, { post: (path) => [200, "text/html", path] });
  await boot(s);
  s.click("to/b");
  await settle();
  assert.deepEqual([s.methods(), s.renders, s.loaded(), s.logged], [["POST /a", "POST /b"], ["server", "server"], [], []]);
  assert.notEqual(s.doc.getElementById("host"), null);
});
