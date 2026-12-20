// A link that changes a render key (docs/urlstate.md, "Render keys") leads
// to another page of the same path, so it is fetched ahead like any link and
// the navigation uses what was fetched; a link that changes a followed key
// alone is no navigation in place and is not fetched ahead. Both drivers.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setTimeout as sleep } from "node:timers/promises";
import { bound, h } from "./fakeDom.mjs";
import { start } from "./testStart.mjs";
import { origin, settle, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { page as apiPage, setup as setupApi } from "./navigateApiFake.mjs";

const answer = (r) => [200, "text/html", new URL(r.url).pathname + new URL(r.url).search];

// declare binds a render key page and a followed key tab into the page on
// screen and adds a link to each value, fetched ahead on hover.
const declare = (s) => {
  s.doc.body.appendChild(h("p", bound("title", "a.0", [[0, "i", "1", ["q", "page", "1", "render"]]])));
  s.doc.body.appendChild(h("p", bound("title", "a.1", [[1, "t", "a", ["q", "tab", "a"]]])));
  for (const [id, href] of [["p2", "/a?page=2"], ["tab", "/a?tab=b"], ["both", "/a?page=2&tab=b"]]) {
    s.doc.body.appendChild(h("a", { href, id, "data-templstack-preload": "hover" }));
  }
  const text = [(v) => String(v.get()), "s"];
  start(s.doc.body, { a: [text, text] });
};

const options = (extra) => ({ answer, start: (body, token) => start(body, {}, { token: token ?? "T" }), ...extra });

const history = async (t) => {
  const s = await setupHistory(t, "/a", options());
  declare(s);
  return { ...s, click: (id) => s.click(id), address: () => s.window.location.href };
};
const api = async (t) => {
  const s = await setupApi(t, options({ pageOf: (path) => Object.assign(apiPage(path), { title: `Title ${path}` }) }));
  declare(s);
  const click = (id) => {
    const link = s.doc.getElementById(id);
    s.doc.dispatchEvent({ type: "click", target: link, button: 0, defaultPrevented: false, preventDefault() {} });
    return s.window.go({ url: link.getAttribute("href"), sourceElement: link });
  };
  return { ...s, click, address: () => s.window.location.href };
};

const hover = async (doc, id) => {
  doc.dispatchEvent({ type: "pointerover", target: doc.getElementById(id) });
  await sleep(150);
};
const paths = (s) => s.requests.map((r) => new URL(r.url).pathname + new URL(r.url).search);

for (const [driver, setup] of [["history", history], ["api", api]]) {
  test(`${driver}: a link that changes a render key is fetched ahead, and the click uses the page fetched`, async (t) => {
    const s = await setup(t);
    await hover(s.doc, "p2");
    assert.deepEqual(paths(s), ["/a?page=2"]);
    await s.click("p2");
    await settle();
    assert.deepEqual([paths(s), s.address(), s.doc.body.getAttribute("class")], [["/a?page=2"], `${origin}/a?page=2`, "/a?page=2"]);
  });

  test(`${driver}: a link that changes a render key and a followed key at once is fetched ahead`, async (t) => {
    const s = await setup(t);
    await hover(s.doc, "both");
    assert.deepEqual(paths(s), ["/a?page=2&tab=b"]);
  });

  test(`${driver}: a link that changes a followed key alone is not fetched ahead`, async (t) => {
    const s = await setup(t);
    await hover(s.doc, "tab");
    s.doc.dispatchEvent({ type: "touchstart", target: s.doc.getElementById("tab") });
    await settle();
    assert.equal(s.requests.length, 0);
    await s.click("tab");
    await settle();
    assert.deepEqual([s.requests.length, s.address()], [0, `${origin}/a?tab=b`]);
  });
}
