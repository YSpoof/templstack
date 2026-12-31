// Restarting streams on the live connection (add-server-events): a page
// with a window attaches each attempt of a restarting stream to its live
// connection, reads its frames from it by id, restarts quietly when the
// connection's end was planned, and reads directly when the connection
// cannot open or the attach is refused. setTimeout and Date are fake, and
// the random part of a wait is 0.
import { mock, test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { renewLive } from "../live.js";
import { serverAnswered } from "../stale.js";
import { captureErrors, start } from "./testStart.mjs";
import { h, makeDocument, on, withWindow } from "./fakeDom.mjs";
import { streamFetch } from "./fakeStream.mjs";
import { connId, flush, line, openFrame, tick, withClock } from "./liveFake.mjs";
import { answer as sessionAnswer } from "./sessionNewsFake.mjs";

// The translated form of
// `feed.Each(q.Get(), func(r string) { rows.Set(rows.Get() + "|" + r) }); done.Set(true)`.
const table = {
  c: [[(q, rows, done, s) => async () => { (await s.each(q.get(), (r) => { rows.set(((rows.get() + "|") + r)); })); done.set(true); }, "sssp"]],
};

// page binds buttons that read the streams of entries, by default one
// restarting stream; live requests, stream requests and detaches go to
// fakes of their own. events are the details of templstack:error.
const page = (t, entries = [["feed", "latest", "restart"]], { visible = true } = {}) => {
  const errors = captureErrors(t);
  const live = streamFetch();
  const streams = streamFetch();
  const detaches = [];
  const fetch = (url, init) => {
    const path = new URL(String(url)).pathname;
    if (path === "/_templstack/live") return live.fetch(url, init);
    if (path === "/_templstack/live/detach") {
      detaches.push({ body: JSON.parse(init.body), keepalive: init.keepalive });
      return Promise.resolve({ status: 204, ok: true, headers: { get: () => null } });
    }
    return streams.fetch(url, init);
  };
  const buttons = entries.map((entry) => h("button", { ...on("click", "c.0", [[0, "t", "a"], [1, "t", ""], [2, "b", false], entry]) }));
  const html = h("html", {}, h("body", {}, ...buttons));
  const doc = makeDocument(html);
  const view = withWindow(doc);
  doc.visibilityState = visible ? "visible" : "hidden";
  const events = [];
  doc.addEventListener("templstack:error", (e) => events.push(e.detail));
  const owner = start(doc, table, { fetch, loadFetch: fetch });
  return {
    errors,
    events,
    live: live.requests,
    streams: streams.requests,
    detaches,
    owner,
    doc,
    view,
    rows: owner.signals.get("1"),
    click: (n = 0) => buttons[n].dispatch("click"),
  };
};

const attached = (request, headers = { "X-Templstack-Attach": "attached" }) => request.respond(200, "text/plain", headers);
const attachOf = (request) => request.init.headers["X-Templstack-Attach"] ?? null;

// opens answers the page's last live request with an open frame that keeps
// nothing, the frame of a page with restarting streams only.
const opens = async (p) => {
  p.live.at(-1).respond(200);
  p.live.at(-1).send(line(openFrame([])));
  await flush();
};

const setVisibility = async (p, state) => {
  p.doc.visibilityState = state;
  p.doc.dispatch("visibilitychange");
  await flush();
};

// Requirement "A restarting stream rides the live connection": the page
// connects listing nothing, the stream request carries CONN.ID, and frames
// that arrive before the attach answer are handed over, in order.
test("a restarting stream attaches to the live connection and reads its frames by id", async (t) => {
  withClock(t);
  const p = page(t);
  p.click();
  await flush();
  assert.equal(p.live.length, 1, String(p.errors.map((e) => e.map(String).join(" "))));
  assert.deepEqual(p.live[0].body, { shards: {} });
  assert.equal(p.streams.length, 0, "the stream waits for the connection");
  await opens(p);
  assert.equal(p.streams.length, 1);
  assert.equal(attachOf(p.streams[0]), `${connId}.1`);
  assert.deepEqual(p.streams[0].body, ["a"]);
  p.live[0].send(line(["attach", 1, "t"]) + line(["value", 1, "r1"]));
  await flush();
  assert.equal(p.rows.get(), "|r1", "a value before the attach answer");
  attached(p.streams[0]);
  p.live[0].send(line(["value", 1, "r2"]) + line(["ping"]) + line(["value", 1, "r3"]) + line(["end", 1]));
  await flush();
  assert.equal(p.rows.get(), "|r1|r2|r3");
  await tick(1000);
  assert.equal(p.streams.length, 2, "it restarts on the same connection");
  assert.equal(attachOf(p.streams[1]), `${connId}.2`);
  assert.equal(p.live.length, 1);
  assert.deepEqual(p.events, []);
});

// Requirement "Planned ends restart quietly": the connection's reconnect
// and a hidden page end the stream without Failed() or templstack:error,
// and it attaches again as soon as a connection opens.
test("a planned end of the connection restarts the stream quietly", async (t) => {
  withClock(t);
  const p = page(t);
  p.click();
  await flush();
  await opens(p);
  attached(p.streams[0]);
  p.live[0].send(line(["attach", 1, "t"]) + line(["value", 1, "r1"]) + line(["reconnect"]));
  await flush();
  assert.equal(p.live.length, 2, "the connection is made again");
  await opens(p);
  await tick(1000); // an attempt that did not stay open 30 s waits
  assert.equal(p.streams.length, 2);
  assert.equal(attachOf(p.streams[1]), `${connId}.2`);
  attached(p.streams[1]);
  await setVisibility(p, "hidden");
  assert.equal(p.live[1].aborted, true);
  await tick(60_000);
  assert.equal(p.streams.length, 2, "no attempt while hidden");
  await setVisibility(p, "visible");
  assert.equal(p.live.length, 3);
  await opens(p);
  await tick(2000);
  assert.equal(p.streams.length, 3);
  assert.deepEqual(p.events, []);
  assert.deepEqual(p.errors, []);
});

// Requirement: an attach is caused by news (byNews of its init, stale.js) only when
// the attach before it answered that the session changed and a reconnect
// ended it, and the page stayed shown since: the stream's own loop. A
// reconnect alone is the server's too, at the connection's age.
test("an attach is mute (its answer is no news of a session change) only after one that told of a change", async (t) => {
  withClock(t);
  const changed = { "X-Templstack-Attach": "attached", "X-Templstack-Live": "reconnect" };
  const reconnect = (p) => p.live.at(-1).send(line(["reconnect"]));
  const hide = async (p) => {
    await setVisibility(p, "hidden");
    await setVisibility(p, "visible");
  };
  // until opens each new connection until p asked for n streams.
  const until = async (p, n) => {
    for (let i = 0; i < 20 && p.streams.length < n; i++) {
      const last = p.live.at(-1);
      if (!last.aborted && !last.answered) {
        last.answered = true;
        await opens(p);
      }
      await tick(500);
    }
  };
  const cases = [
    ["a reconnect alone", undefined, reconnect, [], false],
    ["after a change", changed, reconnect, [], true],
    ["hidden during the wait", changed, reconnect, [hide], false],
    ["hidden while the connection opens", changed, reconnect, [() => tick(1000), hide], false],
    ["hidden at the end", changed, hide, [], false],
    ["lost", changed, (p) => p.live.at(-1).failRead(new TypeError("network")), [], false],
  ];
  for (const [name, headers, end, meanwhile, want] of cases) {
    const p = page(t);
    p.click();
    await flush();
    await opens(p);
    p.live[0].answered = true;
    attached(p.streams[0], headers);
    await flush();
    await end(p);
    await flush();
    for (const step of meanwhile) await step(p);
    await until(p, 2);
    assert.deepEqual(p.streams.map((r) => r.init.byNews === true), [false, want], name);
    // The mark is of that attach alone.
    if (want) {
      attached(p.streams[1]);
      await flush();
      reconnect(p);
      await flush();
      await until(p, 3);
      assert.equal(p.streams[2].init.byNews === true, false, "after an answer without the header");
    }
    p.owner.dispose();
  }
});

// Requirement: an attach, or a direct read, after another tab's news cut the
// live connection navigates nothing: its redirect ends the stream where it is,
// as one followed does, until the visitor starts it anew. Any other restart
// follows.
test("a stream's redirect is followed after any end but another tab's news", async (t) => {
  withClock(t);
  const went = [];
  $.navigateWith({ go: async (to) => went.push(to), back: () => {} });
  t.after(() => $.navigateWith(null));
  const toLogin = (request) => request.respond(204, "", { "X-Templstack-Redirect": "/login" });
  const send = (...frame) => (p) => p.live.at(-1).send(line(frame));
  const told = { "X-Templstack-Attach": "attached", "X-Templstack-Live": "reconnect" };
  const refused = (p) => p.live.at(-1).respond(403, "text/plain");
  const cases = [
    ["another tab's news", (p) => renewLive(p.doc), opens, []],
    ["another tab's news, the connection refused", (p) => renewLive(p.doc), refused, []],
    ["the server's reconnect", send("reconnect"), opens, ["/login"]],
    ["a change its own attach told of", send("reconnect"), opens, ["/login"], told],
    ["this tab's own session change", (p) => serverAnswered(p.view, sessionAnswer()), opens, ["/login"]],
    ["another tab's news, then the page hidden and shown", async (p) => (renewLive(p.doc), await flush(), await setVisibility(p, "hidden"), setVisibility(p, "visible")), opens, ["/login"]],
    ["a shutdown", send("shutdown"), opens, ["/login"]],
    ["a loss", (p) => p.live.at(-1).failRead(new TypeError("network")), opens, ["/login"]],
    ["a page hidden and shown", async (p) => (await setVisibility(p, "hidden"), setVisibility(p, "visible")), opens, ["/login"]],
    ["its own end", send("end", 1), null, ["/login"]],
    ["its own failure", send("fail", 1), null, ["/login"]],
  ];
  for (const [name, end, next, want, headers] of cases) {
    const p = page(t);
    p.click();
    await flush();
    await opens(p);
    attached(p.streams[0], headers);
    await flush();
    await end(p);
    await flush();
    for (let i = 0; i < 20 && p.streams.length < 2; i++) {
      const last = p.live.at(-1);
      if (next !== null && !last.aborted && p.live.length > 1 && !last.answered) {
        last.answered = true;
        await next(p);
        await flush();
      }
      await tick(500);
    }
    // A try that fails on the way is no other cause.
    p.streams[1].respond(500, "text/plain");
    await flush();
    await tick(30_000);
    assert.equal(p.streams[2].init.unled === true, want.length === 0, name);
    toLogin(p.streams[2]);
    await flush();
    await tick(60_000);
    assert.deepEqual([went, p.streams.length], [want, 3], name);
    went.length = 0;
    p.owner.dispose();
  }
});

// The attach is still held, no value sent yet, as the news cuts the
// connection: the server answers it stale, or with a failure.
test("an attach that news left without its connection is not followed, whatever its own answer", async (t) => {
  withClock(t);
  const went = [];
  $.navigateWith({ go: async (to) => went.push(to), back: () => {} });
  t.after(() => $.navigateWith(null));
  const answers = {
    stale: (r) => r.respond(409, "text/plain", { "X-Templstack-Attach": "stale" }),
    full: (r) => r.respond(409, "text/plain", { "X-Templstack-Attach": "full" }),
    failed: (r) => r.respond(500, "text/plain"),
    "no answer": (r) => r.fail(),
  };
  for (const [name, own, cut, want] of Object.entries(answers).flatMap(([name, own]) => [[name, own, (p) => renewLive(p.doc), []], [name, own, (p) => p.live.at(-1).send(line(["reconnect"])), ["/login"]]])) {
    const p = page(t);
    p.click();
    await flush();
    await opens(p);
    cut(p);
    await flush();
    const made = p.live.length;
    own(p.streams[0]);
    await flush();
    if (want.length === 0) assert.equal(p.live.length, made, `${name}: news makes the connection again itself`);
    await opens(p);
    await tick(1000);
    p.streams[1].respond(204, "", { "X-Templstack-Redirect": "/login" });
    await flush();
    assert.deepEqual(went.splice(0), want, `${name}, ${want.length === 0 ? "news" : "the server's reconnect"}`);
    p.owner.dispose();
  }
});

// A wrapper of the framework's handler answers the live request itself.
const redirected = async (p) => {
  p.live.at(-1).respond(204, "", { "X-Templstack-Redirect": "/login" });
  await flush();
};

// The stream waits to attach again as the page loses the connection, as it
// would have without the news: a server restart leads it to the login.
test("a stream that news cut is followed once the connection was lost meanwhile", async (t) => {
  withClock(t);
  const went = [];
  $.navigateWith({ go: async (to) => went.push(to), back: () => {} });
  t.after(() => $.navigateWith(null));
  const again = async (p) => {
    const made = p.live.length;
    for (let i = 0; i < 20 && p.live.length === made; i++) await tick(500);
    await opens(p);
  };
  const meanwhiles = {
    "the connection opens": [opens, []],
    "the attempt fails": [async (p) => (p.live.at(-1).fail(), await flush(), await again(p)), ["/login"]],
    "the open one is cut": [async (p) => (await opens(p), p.live.at(-1).failRead(new TypeError("network")), await flush(), await again(p)), ["/login"]],
    "the open one ends with the server": [async (p) => (await opens(p), p.live.at(-1).send(line(["shutdown"])), await flush(), await tick(0), await opens(p)), ["/login"]],
    "the server is full": [async (p) => (p.live.at(-1).respond(503, "text/plain"), await flush()), []],
    "the attempt is answered with a redirect": [async (p) => (await redirected(p), await again(p)), []],
    "the attempt is answered with an HTTP redirect": [async (p) => (p.live.at(-1).redirect(), await flush(), await again(p)), []],
    "the attempt is answered with a page": [async (p) => (p.live.at(-1).respond(200, "text/html"), p.live.at(-1).send("<p>\n"), await flush(), await again(p)), []],
    "the attempt's answer breaks off": [async (p) => (p.live.at(-1).respond(200), p.live.at(-1).failRead(), await flush(), await again(p)), ["/login"]],
    "the attempt fails on the server": [async (p) => (p.live.at(-1).respond(500, "text/plain"), await flush(), await again(p)), ["/login"]],
  };
  for (const [name, [meanwhile, want]] of Object.entries(meanwhiles)) {
    const p = page(t);
    p.click();
    await flush();
    await opens(p);
    attached(p.streams[0]);
    await flush();
    renewLive(p.doc);
    await flush();
    await meanwhile(p);
    for (let i = 0; i < 10 && p.streams.length < 2; i++) await tick(500);
    p.streams[1].respond(204, "", { "X-Templstack-Redirect": "/login" });
    await flush();
    assert.deepEqual(went.splice(0), want, name);
    p.owner.dispose();
  }
});

// The stream reads directly after the second answer. Every attempt until one
// opens, or is lost, is the news'.
test("a stream that news cut is not followed however often the server answers without a connection", async (t) => {
  withClock(t);
  const went = [];
  $.navigateWith({ go: async (to) => went.push(to), back: () => {} });
  t.after(() => $.navigateWith(null));
  const nexts = { "answered again": [redirected, []], lost: [async (p) => (p.live.at(-1).fail(), await flush()), ["/login"]] };
  for (const [name, [next, want]] of Object.entries(nexts)) {
    const p = page(t);
    p.click();
    await flush();
    await opens(p);
    attached(p.streams[0]);
    await flush();
    renewLive(p.doc);
    await flush();
    await redirected(p);
    await tick(1000);
    assert.deepEqual([p.live.length, p.streams.length], [3, 1]);
    await next(p);
    p.streams[1].respond(204, "", { "X-Templstack-Redirect": "/login" });
    await flush();
    assert.deepEqual(went.splice(0), want, name);
    p.owner.dispose();
  }
});

test("a stream whose redirect was not followed starts anew by the visitor, and follows then", async (t) => {
  withClock(t);
  const went = [];
  $.navigateWith({ go: async (to) => went.push(to), back: () => {} });
  t.after(() => $.navigateWith(null));
  const toLogin = (request) => request.respond(204, "", { "X-Templstack-Redirect": "/login" });
  const p = page(t);
  p.click();
  await flush();
  await opens(p);
  attached(p.streams[0]);
  await flush();
  renewLive(p.doc);
  await flush();
  await opens(p);
  await tick(1000);
  toLogin(p.streams[1]);
  await flush();
  assert.deepEqual([went, p.events, p.errors], [[], [], []]);
  p.click();
  await flush();
  toLogin(p.streams[2]);
  await flush();
  assert.deepEqual(went, ["/login"]);
});

// A lost connection fails the attempt as a cut stream: templstack:error
// once, and the next attempt after the wait.
test("a lost connection fails the attached stream as cut off", async (t) => {
  withClock(t);
  const p = page(t);
  p.click();
  await flush();
  await opens(p);
  attached(p.streams[0]);
  p.live[0].send(line(["attach", 1, "t"]));
  await flush();
  p.live[0].failRead(new TypeError("network"));
  await flush();
  assert.equal(p.events.length, 1);
  assert.equal(p.events[0].reason, "stream failed");
  assert.equal(p.events[0].status, 200, "the attach answer's status");
});

// Requirement "Falling back to a direct stream": a full server (503) makes
// the attempt read directly, without the header.
test("a capped connection reads the stream directly", async (t) => {
  withClock(t);
  const p = page(t);
  p.click();
  await flush();
  p.live[0].respond(503, "text/plain");
  await flush();
  assert.equal(p.streams.length, 1);
  assert.equal(attachOf(p.streams[0]), null);
  p.streams[0].respond(200);
  p.streams[0].send(line(["value", "t", "d1"]));
  await flush();
  assert.equal(p.rows.get(), "|d1");
});

// A stream reading directly no longer wants the connection: the page opens
// none after the capped wait while the stream lasts, instead of an empty
// one the server ends at its tick, again and again.
test("a lasting direct stream after a capped connection keeps no connection wanted", async (t) => {
  withClock(t);
  const p = page(t);
  p.click();
  await flush();
  p.live[0].respond(503, "text/plain");
  await flush();
  p.streams[0].respond(200);
  p.streams[0].send(line(["value", "t", "d1"]));
  await flush();
  for (let s = 0; s < 120; s++) await tick(1000);
  assert.equal(p.live.length, 1, "no connection while the stream reads directly");
  assert.equal(p.streams.length, 1);
  assert.equal(p.rows.get(), "|d1");
  assert.deepEqual(p.events, []);
});

// stale makes the connection again and attaches once more; a second stale,
// or full, reads directly.
test("stale remakes the connection once; stale twice or full reads directly", async (t) => {
  withClock(t);
  const p = page(t);
  p.click();
  await flush();
  await opens(p);
  p.streams[0].respond(409, "text/plain", { "X-Templstack-Attach": "stale" });
  await flush();
  assert.equal(p.live.length, 2, "made again");
  await opens(p);
  assert.equal(attachOf(p.streams[1]), `${connId}.2`);
  p.streams[1].respond(409, "text/plain", { "X-Templstack-Attach": "stale" });
  await flush();
  assert.equal(p.streams.length, 3);
  assert.equal(attachOf(p.streams[2]), null, "direct");
  p.streams[2].respond(200);
  p.streams[2].send(line(["end"]));
  p.streams[2].close();
  await flush();
  await tick(1000);
  assert.equal(attachOf(p.streams[3]), `${connId}.3`);
  p.streams[3].respond(409, "text/plain", { "X-Templstack-Attach": "full" });
  await flush();
  assert.equal(attachOf(p.streams[4]), null, "direct after full");
  assert.deepEqual(p.events, []);
});

// Requirement "Ends of an attached attempt": releasing the handlers of two
// attached streams sends one detach naming both, with keepalive; frames of
// a detached id that arrive later are dropped.
test("a release detaches the page's streams in one request", async (t) => {
  withClock(t);
  const p = page(t, [["feed", "latest", "restart"], ["other", "latest", "restart"]]);
  p.click(0);
  p.click(1);
  await flush();
  await opens(p);
  assert.deepEqual(p.streams.map(attachOf), [`${connId}.1`, `${connId}.2`]);
  attached(p.streams[0]);
  attached(p.streams[1]);
  await flush();
  p.owner.dispose();
  await flush();
  assert.deepEqual(p.detaches, [{ body: { conn: connId, streams: [1, 2] }, keepalive: true }]);
  p.live[0].send(line(["value", 1, "late"]));
  await flush();
  assert.equal(p.rows.get(), "");
});

// A stream without restart never attaches, and opens no connection.
test("a stream without restart reads directly", async (t) => {
  withClock(t);
  const p = page(t, [["feed", "latest"]]);
  p.click();
  await flush();
  assert.equal(p.live.length, 0);
  assert.equal(attachOf(p.streams[0]), null);
});

// A frame of an id never given, a value before its attach frame or of
// another type ends the connection as lost.
test("a frame of an unknown id or a value out of place ends the connection", async (t) => {
  for (const frames of [[["value", 9, "x"]], [["value", 1, "x"]], [["attach", 1, "t"], ["value", 1, 5]], [["attach", 1, "t"], ["attach", 1, "t"]], [["end", 1, 2]]]) {
    withClock(t);
    const p = page(t);
    p.click();
    await flush();
    await opens(p);
    p.live[0].send(frames.map(line).join(""));
    await flush();
    assert.equal(p.doc.documentElement.getAttribute("data-templstack-live"), "lost", JSON.stringify(frames));
    mock.timers.reset();
  }
});

// A planned end of an attempt that stayed open 30 s restarts at once; of
// one that did not, after the growing wait: a stream whose start ends its
// own connection (a chain that starts a session each time) does not loop.
test("planned ends of short attempts back off; of a lasting one restart at once", async (t) => {
  withClock(t);
  const p = page(t);
  p.click();
  await flush();
  await opens(p);
  for (const [n, wait] of [[1, 1000], [2, 2000]]) {
    attached(p.streams.at(-1));
    p.live.at(-1).send(line(["attach", n, "t"]) + line(["reconnect"]));
    await flush();
    await opens(p);
    await tick(wait - 1);
    assert.equal(p.streams.length, n, `no attempt before ${wait} ms`);
    await tick(1);
    assert.equal(p.streams.length, n + 1);
  }
  attached(p.streams[2]);
  p.live.at(-1).send(line(["attach", 3, "t"]));
  await flush();
  await tick(30_000);
  p.live.at(-1).send(line(["reconnect"]));
  await flush();
  await opens(p);
  await tick(0);
  assert.equal(p.streams.length, 4, "at once after 30 s open");
  assert.deepEqual(p.events, []);
});

// An attach the server answered with an error is no stream there: nothing
// to detach. One whose answer never came may run: it is detached.
test("a refused attach sends no detach; a network error does", async (t) => {
  withClock(t);
  const p = page(t);
  p.click();
  await flush();
  await opens(p);
  p.streams[0].respond(500, "text/plain");
  await flush();
  assert.deepEqual(p.detaches, []);
  await tick(1000);
  p.streams[1].fail();
  await flush();
  assert.deepEqual(p.detaches, [{ body: { conn: connId, streams: [2] }, keepalive: true }]);
});
