// Live names and a superseded traversal (live-names-in-place with the
// Navigation API driver): a back or forward that a newer one replaces while
// its page is fetched is never shown, so its page's names are never sent;
// the open connection ends naming the page shown last, in place, without a
// new connection or a document load.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setTimeout as sleep } from "node:timers/promises";
import { h } from "./fakeDom.mjs";
import { connId, flush, opened } from "./liveFake.mjs";
import { streamFetch } from "./fakeStream.mjs";
import { start } from "./testStart.mjs";
import { link, setup } from "./navigateApiFake.mjs";

// a7.0 counts the server events it hears.
const table = { a7: [[(n) => () => { n.set(n.get() + 1n); }, "s"]] };

// events is the server event each page listens to on the window.
const events = { "/a": "app:one", "/b": "app:two" };
const listener = (path) => h("div", { "data-ts-a7.0": `w ${events[path]}/server ${JSON.stringify([[0, "i", "0"]])}` });

const traverse = (window, path) => window.go({ url: path, navigationType: "traverse", cancelable: false });
const line = (frame) => `${JSON.stringify(frame)}\n`;

/**
 * livePages sets up the driver on /a; held names the path whose page
 * never answers while held.value is set. Each page shown binds its body
 * with a listener of its own server event, the previous one disposed, as
 * the runtime's boot does. The live connection and its names' updates go
 * to streamed fakes; the connection opens on /a's names.
 */
const livePages = async (t, precommit, held) => {
  const answer = (r) => {
    const path = new URL(String(r.url)).pathname;
    return path === held.value ? null : [200, "text/html", path];
  };
  const s = await setup(t, { precommit, answer, start: (body) => bind(body) });
  const live = streamFetch();
  const names = streamFetch();
  const fetch = (url, init) => {
    const path = new URL(String(url), "https://site.test").pathname;
    if (path === "/_templstack/live") return live.fetch(url, init);
    return path === "/_templstack/live/names" ? names.fetch(url, init) : globalThis.fetch(url, init);
  };
  // The runtime finds a window's members on its prototype, as in browsers.
  const { window, doc } = s;
  Object.setPrototypeOf(window, { addEventListener: window.addEventListener, removeEventListener: window.removeEventListener, dispatchEvent: (event) => window.fire(event.type, event) });
  doc.visibilityState = "visible";
  let owner = null;
  const bind = (body) => {
    owner?.dispose();
    body.appendChild(listener(body.getAttribute("class")));
    owner = start(body, table, { fetch, loadFetch: fetch });
  };
  bind(doc.body);
  await flush();
  await opened(live.requests[0], [], ["app:one"]);
  return { ...s, live: live.requests, names: names.requests };
};

/**
 * answerNames answers the update request with 204 and the names frame of
 * its events, as the server does.
 */
const answerNames = async (s, request) => {
  request.respond(204);
  s.live[0].send(line(["names", [], request.body.events, 30000, request.body.token]));
  await flush();
};

const sentEvents = (s) => s.names.map((r) => r.body.events);

test("a back a forward supersedes while its page is fetched sends no names; the connection names the forward page's", async (t) => {
  const held = { value: null };
  const s = await livePages(t, true, held);
  await s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") });
  await flush();
  assert.deepEqual(sentEvents(s), [["app:two"]]);
  assert.equal(s.names[0].body.conn, connId);
  await answerNames(s, s.names[0]);
  held.value = "/a";
  const back = traverse(s.window, "/a"); // its page never answers
  await flush();
  held.value = null;
  await Promise.all([back, traverse(s.window, "/b")]);
  await sleep(5);
  await flush();
  assert.equal(s.doc.body.getAttribute("class"), "/b");
  assert.deepEqual(s.window.loads, []);
  assert.deepEqual(sentEvents(s), [["app:two"]], "no update for the page never shown");
  assert.equal(s.live.length, 1, "no new connection");
  assert.equal(s.doc.documentElement.getAttribute("data-templstack-live"), "open");
});

test("a forward a back supersedes while its page is fetched sends no names; the connection ends naming the back page's", async (t) => {
  const held = { value: null };
  const s = await livePages(t, false, held);
  await s.window.go({ url: "/b", sourceElement: link(s.doc, "toB") });
  await flush();
  await answerNames(s, s.names[0]);
  await traverse(s.window, "/a");
  await flush();
  assert.deepEqual(sentEvents(s), [["app:two"], ["app:one"]]);
  await answerNames(s, s.names[1]);
  held.value = "/b";
  const forward = traverse(s.window, "/b"); // its page never answers
  await flush();
  held.value = null;
  await Promise.all([forward, traverse(s.window, "/a")]);
  await sleep(5);
  await flush();
  assert.equal(s.doc.body.getAttribute("class"), "/a");
  assert.deepEqual(s.window.loads, []);
  // Whatever was sent, the last set wanted is the back page's.
  assert.deepEqual(sentEvents(s).at(-1), ["app:one"]);
  for (const request of s.names.slice(2)) await answerNames(s, request);
  assert.deepEqual(sentEvents(s), [["app:two"], ["app:one"]], "no update for the page never shown");
  assert.equal(s.live.length, 1, "no new connection");
  assert.equal(s.doc.documentElement.getAttribute("data-templstack-live"), "open");
});
