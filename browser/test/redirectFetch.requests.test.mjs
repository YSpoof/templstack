// A redirect that answers a request of the runtime always fetches its
// destination (docs/redirects.md), also when it differs from the address on
// screen only in URL state a page follows, or equals the address: a shard's
// answer, a resource read's, and a page refresh's. Both drivers. Each: one
// fetch of the destination, and the page shown from it.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import * as $ from "../expr.js";
import { bound, comment, fakeFetch, h } from "./fakeDom.mjs";
import { start } from "./testStart.mjs";
import { origin, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { setup as setupApi } from "./navigateApiFake.mjs";
import { button, page0, posts, table as resourceTable, text } from "./resourceFake.mjs";

const flush = async () => {
  for (let i = 0; i < 12; i++) await settle();
};

const here = "/a?redirect=%2F";

// The table: the resources' and the text of the URL state "redirect", which
// the page follows.
const table = { ...resourceTable, d: [[(s) => s.get(), "s"]] };

// arrange shows /a?redirect=%2F with the text of that key, a resource read,
// a button that changes its argument and a shard whose argument signal is 2.
// Requests to the framework's endpoints are answered with a redirect to
// `to`; the page's own fetches (the navigation's) by pageAnswer, which gets
// the number of the fetch of that address too.
const arrange = async (t, driver, to, pageAnswer = (r) => [200, "text/html", new URL(r.url).pathname + new URL(r.url).search]) => {
  let owner = null;
  const asked = new Map();
  const answer = (r) => {
    const address = new URL(r.url).pathname + new URL(r.url).search;
    asked.set(address, (asked.get(address) ?? 0) + 1);
    return pageAnswer(r, asked.get(address));
  };
  const options = { answer, start: () => owner?.dispose() };
  const s = driver === "history" ? await setupHistory(t, here, options) : await setupApi(t, { path: here, ...options });
  const endpoints = fakeFetch(() => [204, "", "", "", { "X-Templstack-Redirect": to }]);
  const shard = [comment(`ts# search 1 ${JSON.stringify([[2, "t", ""]])}`), h("li", { id: "result" }, "none"), comment("/ts#")];
  const body = s.doc.body;
  body.appendChild(h("p", { id: "shown", ...bound("title", "d.0", [[1, "t", "/", ["q", "redirect", ""]]]) }));
  for (const el of [text("c.0", [posts, page0()], "first"), button("c.13", [page0()]), ...shard, comment(`ts= ${JSON.stringify({ r: [[posts, ["1"], "t", "first"]] })}`)]) body.appendChild(el);
  owner = start(body, table, { fetch: endpoints.fetch, loadFetch: endpoints.fetch });
  const pages = () => s.requests.map((r) => new URL(r.url).pathname + new URL(r.url).search);
  const sent = (part) => endpoints.requests.filter((r) => String(r.url).includes(part)).length;
  return { ...s, owner, pages, sent, address: () => s.window.location.href, shown: () => s.doc.body.getAttribute("class") };
};

// What the destinations of the tests are: another value of the followed
// key, none, and the address itself.
const destinations = [
  ["a followed key's other value", "/a"],
  ["the address on screen", here],
];

for (const driver of ["history", "api"]) {
  for (const [what, to] of destinations) {
    test(`${driver}: a shard's redirect to ${what} fetches the destination once and shows it`, async (t) => {
      const s = await arrange(t, driver, to);
      s.owner.signals.get("2").set("go");
      await flush();
      assert.equal(s.sent("/_templstack/shard/"), 1);
      assert.deepEqual([s.pages(), s.address(), s.shown(), s.window.loads ?? []], [[to], `${origin}${to}`, to, []]);
    });

    test(`${driver}: a resource read's redirect to ${what} fetches the destination once and shows it`, async (t) => {
      const s = await arrange(t, driver, to);
      s.doc.querySelector("button").dispatch("click");
      await flush();
      assert.equal(s.sent("/_templstack/resource/"), 1);
      assert.deepEqual([s.pages(), s.address(), s.shown(), s.window.loads ?? []], [[to], `${origin}${to}`, to, []]);
    });

    // The page's own answer to its address redirects the first time (a
    // refresh); the destination's is the page.
    test(`${driver}: a page refresh's redirect to ${what} fetches the destination once and shows it`, async (t) => {
      const s = await arrange(t, driver, to, (r, count) => (new URL(r.url).pathname + new URL(r.url).search === here && count === 1 ? [204, "", "", "", { "X-Templstack-Redirect": to }] : [200, "text/html", new URL(r.url).pathname + new URL(r.url).search]));
      $.refreshPage();
      await flush();
      const fetched = to === here ? [here, here] : [here, to];
      assert.deepEqual([s.pages(), s.address(), s.shown(), s.window.loads ?? []], [fetched, `${origin}${to}`, to, []]);
    });
  }
}
