// The news of a session change between the tabs of one browser
// (sessionNews.js): who sends it, what a tab does with it, what it ignores
// and how often it acts.
import { test } from "node:test";
import assert from "node:assert/strict";
import { runtimeUrl } from "../ownScript.js";
import { boot } from "../runtime.js";
import { serverAnswered } from "../stale.js";
import { visitorAnswered, visitorShown } from "../visitor.js";
import { comment, h, makeDocument, testToken, withToken } from "./fakeDom.mjs";
import { fakeBrowser } from "./fakeTabs.mjs";
import { cards, connId, flush, line, opened, setVisibility, shard, tick, withClock } from "./liveFake.mjs";
import { page0, table, text } from "./resourceFake.mjs";
import { ann, answer, bob, channel, connected, deliver, listen, logs, news, open, serve } from "./sessionNewsFake.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach();

test("an answer saying the session changed makes the other tabs connect again and ask every live part", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const [a, b, c] = [await connected(browser), await connected(browser), await connected(browser)];
  serverAnswered(a.view, answer());
  await flush();
  assert.equal(a.live.length, 2, "its own answer, once");
  assert.deepEqual(a.live[1].body, a.live[0].body, "its own generations stand");
  for (const page of [b, c]) {
    assert.equal(page.live[0].aborted, true);
    assert.equal(page.live.length, 2);
    assert.deepEqual(page.live[1].body, { shards: { "tool.cards": 0, "tool.log": 0 } });
    await opened(page.live[1], ["tool.cards", "tool.log"]);
    // The generations did not move: the server frames what it was asked with 0.
    page.live[1].send(line(["refresh", "tool.cards", 7]) + line(["refresh", "tool.log", 4]));
    await flush();
    assert.deepEqual(page.asked(), ["tool.cards", "tool.log"], "each once");
  }
  await tick(120_000);
  assert.deepEqual([a.live.length, b.live.length > 0, a.asked()], [2, true, []], "nothing comes back to the sender");
});

test("a live part the new session's connection does not keep is asked again too", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const [some, none, denied] = [await connected(browser), await connected(browser), await connected(browser)];
  await deliver(browser, news());
  await opened(some.live[1], ["tool.log"]);
  assert.deepEqual(some.asked(), ["tool.cards"], "the kept one waits for its frame");
  await opened(none.live[1], []);
  denied.live[1].respond(403, "text/plain");
  await flush();
  for (const page of [none, denied]) assert.deepEqual([page.state(), page.asked()], ["refused", ["tool.cards", "tool.log"]]);
});

test("a live resource is asked again as a live shard is", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const data = { r: [["queue.rows", ["1"], "t", "one"]], l: [["queue.rows", 5]] };
  const page = await open(browser, { nodes: [text("c.0", [["queue.rows", "live"], page0("1")], "one"), comment(`ts= ${JSON.stringify(data)}`)], table, answer: () => undefined });
  assert.deepEqual(page.live[0].body.resources, { "queue.rows": 5 });
  const openWith = async (request) => {
    request.respond(200);
    request.send(line(["open", [], [], 30_000, connId, ["queue.rows"]]));
    await flush();
  };
  await openWith(page.live[0]);
  await deliver(browser, news());
  assert.deepEqual(page.live[1].body.resources, { "queue.rows": 0 });
  await openWith(page.live[1]);
  page.live[1].send(line(["resource", "queue.rows", 5]));
  await flush();
  assert.deepEqual(page.asked(), ["queue.rows"]);
});

test("the tag of a document that starts makes a tab act only when it is another than the last one known", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const page = await connected(browser, { tag: ann });
  await open(browser, { tag: ann });
  assert.equal(page.live.length, 1, "the same visitor");
  await open(browser, { tag: bob });
  assert.equal(page.live.length, 2, "another one");
  await opened(page.live[1], ["tool.cards", "tool.log"]);
  await tick(5_000);
  await open(browser, { tag: bob });
  assert.equal(page.live.length, 2, "the one it acted on");
  await open(browser);
  assert.equal(page.live.length, 3, "signed out: a page of no visitor");
});

test("after news without a tag any tag is another one", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const [a, b] = [await connected(browser), await connected(browser)];
  serverAnswered(a.view, answer()); // signs in
  await flush();
  assert.deepEqual([a.live.length, b.live.length], [2, 2]);
  await opened(a.live[1], ["tool.cards", "tool.log"]);
  await opened(b.live[1], ["tool.cards", "tool.log"]);
  await tick(5_000);
  await open(browser); // signed out by a document load
  assert.deepEqual([a.live.length, b.live.length], [3, 3]);
});

test("a page from a shared cache sends no tag, and knows none", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const sent = listen(browser);
  const page = await connected(browser, { tag: "?" });
  assert.deepEqual(sent, []);
  await open(browser, { tag: ann });
  assert.equal(page.live.length, 2);
  assert.deepEqual([sent.length, sent[0].slice(0, 2), sent[0][2].tag], [1, [1, "session"], ann]);
  assert.match(sent[0][2].id, /^[0-9a-f]{32}$/);
});

test("a hidden tab connects once when shown, and asks every live part then", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const page = await connected(browser);
  await setVisibility(page, "hidden");
  for (let i = 0; i < 5; i++) await deliver(browser, news());
  await tick(60_000);
  assert.equal(page.live.length, 1);
  await setVisibility(page, "visible");
  assert.equal(page.live.length, 2);
  assert.deepEqual(page.live[1].body, { shards: { "tool.cards": 0, "tool.log": 0 } });
  await tick(1_000);
  assert.equal(page.live.length, 2);
});

test("a page shown from the back-forward cache acts as on news: it heard none", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const page = await connected(browser);
  page.tab.pagehide();
  await deliver(browser, news());
  assert.equal(page.live.length, 1);
  const sent = listen(browser);
  page.tab.pageshow();
  await flush();
  assert.equal(page.live.length, 2);
  assert.deepEqual(page.live[1].body, { shards: { "tool.cards": 0, "tool.log": 0 } });
  assert.deepEqual(sent, [], "its tag may be an old one");
});

// The sign-in's news is lost on the cached page: only a tab that knows no tag
// takes the "" of the sign-out after it as news.
test("a page of no visitor that missed a sign-in in the back-forward cache acts on the sign-out after it", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const page = await connected(browser, { tag: "" });
  page.tab.pagehide();
  await open(browser, { tag: bob });
  assert.equal(page.forgets(), 0, "missed");
  page.tab.pageshow();
  await flush();
  assert.deepEqual([page.forgets(), page.live.length], [1, 2]);
  await opened(page.live[1], ["tool.cards", "tool.log"]);
  await tick(5_000);
  await open(browser, { tag: "" });
  assert.deepEqual([page.forgets(), page.live.length], [2, 3]);
});

// An application that names its visitor itself (ui.SnapshotVisitor) and signs
// in in place without cx.SessionChanged: its answer gives the tag alone.
test("a page of no visitor that took a tag from an answer acts on the sign-out after it", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const [page, other] = [await connected(browser, { tag: "" }), await connected(browser, { tag: "" })];
  const sent = listen(browser);
  visitorShown(page.doc);
  visitorAnswered(page.view, "", new Response(null, { headers: { "X-Templstack-Visitor": bob } }), { content: false, moved: false });
  await flush();
  assert.deepEqual([page.forgets(), page.live.length, sent], [0, 1, []], "the tag alone asks for nothing");
  await open(browser, { tag: "" });
  assert.deepEqual([page.forgets(), page.live.length], [1, 2]);
  assert.deepEqual([other.forgets(), other.live.length], [0, 1], "still no one's");
});

// The accepted cost of the rule above: tags alone do not tell the two apart.
test("accepted cost: on a site without sessions a page shown from the back-forward cache acts on every later document of another tab, paced", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const page = await connected(browser, { tag: "" });
  page.tab.pagehide();
  page.tab.pageshow();
  await flush();
  await opened(page.live[1], ["tool.cards", "tool.log"]);
  for (let i = 0; i < 3; i++) await open(browser, { tag: "" });
  assert.deepEqual([page.forgets(), page.live.length], [4, 2], "the asks wait");
  await tick(1_000);
  assert.deepEqual([page.forgets(), page.live.length], [4, 3], "one for the three");
});

test("a page of no visitor that knew of a session before the back-forward cache acts on the sign-out after it", async (t) => {
  withClock(t);
  for (const how of ["heard", "its own answer"]) {
    const browser = fakeBrowser();
    const page = await connected(browser, { tag: "" });
    if (how === "heard") await deliver(browser, news(bob));
    else serverAnswered(page.view, answer());
    page.tab.pagehide();
    page.tab.pageshow();
    const before = page.forgets();
    await deliver(browser, news(""));
    assert.equal(page.forgets(), before + 1, how);
  }
});

test("malformed news and news heard before are ignored", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const page = await connected(browser, { tag: ann });
  const id = "f".repeat(32);
  const payloads = [undefined, null, 1, "x", [], {}, { id }, { tag: null }, { id, tag: 1 }, { id, tag: "?" }, { id, tag: "x".repeat(16) }, { id, tag: `${bob}b` }, { id, tag: [bob] }, { id: 1, tag: null }, { id: "f", tag: null }, { id: `${id}\n`, tag: null }, { id: "f".repeat(1_000_000), tag: null }];
  for (const payload of payloads) await deliver(browser, [1, "session", payload]);
  await deliver(browser, [1, "other", { id, tag: null }]);
  assert.equal(page.live.length, 1);
  await deliver(browser, news(bob, id));
  assert.equal(page.live.length, 2, "well formed");
  await tick(300_000);
  const before = page.live.length;
  await deliver(browser, news(null, id));
  assert.equal(page.live.length, before, "the same id");
});

test("news after news acts after a second, doubling to thirty, and at once after a quiet minute", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const page = await connected(browser);
  const times = [];
  const step = 250;
  let count = page.live.length;
  const run = async (ms, noisy) => {
    for (let at = 0; at < ms; at += step) {
      if (noisy) await deliver(browser, news());
      if (page.live.length > count) {
        times.push(Date.now());
        await opened(page.live.at(-1), ["tool.cards", "tool.log"]);
      }
      count = page.live.length;
      page.live.at(-1).send(line(["ping"]));
      await tick(step);
    }
  };
  await run(125_000, true);
  const gaps = times.slice(1).map((time, i) => Math.round((time - times[i]) / 1000));
  assert.deepEqual(gaps, [1, 2, 4, 8, 16, 30, 30, 30]);
  await run(100_000, false); // the one held back, then quiet
  times.length = 0;
  await run(2_000, true);
  assert.deepEqual(times.slice(1).map((time, i) => time - times[i]), [1000]);
});

test("a tab never sends for a message, nor for its live connection's own answer", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const page = await connected(browser);
  const sent = listen(browser);
  serverAnswered(page.view, answer("https://site.test/_templstack/live"));
  await flush();
  assert.deepEqual(sent, []);
  await deliver(browser, news());
  await opened(page.live[1], ["tool.cards", "tool.log"]);
  assert.equal(sent.length, 1, "the news delivered alone");
  serverAnswered(page.view, answer());
  await flush();
  assert.deepEqual([sent.length, sent[1][2].tag], [2, null]);
});

test("a page without live parts sends, and does nothing for news", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const sent = listen(browser);
  const page = await open(browser, { nodes: [h("p", {}, "x")], tag: ann });
  const other = await connected(browser, { tag: ann });
  serverAnswered(page.view, answer());
  await flush();
  assert.deepEqual([sent.map(([, , { tag }]) => tag), other.live.length], [[ann, ann, null], 2]);
  await deliver(browser, news());
  assert.deepEqual([page.live.length, page.requests.length], [0, 0]);
});

test("without BroadcastChannel a tab is told by its own answers alone", async (t) => {
  withClock(t);
  for (const channel of ["absent", "throws"]) {
    const browser = fakeBrowser({ channel });
    const [a, b] = [await connected(browser), await connected(browser)];
    serverAnswered(a.view, answer());
    await flush();
    assert.deepEqual([a.live.length, b.live.length], [2, 1], channel);
  }
});

test("boot tells the other tabs the page's visitor, with no live part on it", async () => {
  const browser = fakeBrowser();
  const sent = listen(browser);
  const script = h("script", { src: runtimeUrl, "data-templstack-token": testToken, "data-templstack-build": "b1", "data-templstack-visitor": ann });
  const doc = withToken(makeDocument(h("html", {}, h("head", {}, script), h("body", {}, "x"))));
  const { window } = browser.open(doc);
  const load = async (name) => (name === "navigate.js" ? { install: () => {} } : { default: name === "pages.js" ? [] : {} });
  const page = await boot(doc, load);
  await flush();
  assert.deepEqual(sent.map(([, , { tag }]) => tag), [ann]);
  serverAnswered(window, answer());
  await flush();
  assert.deepEqual(sent.map(([, , { tag }]) => tag), [ann, null]);
  page.dispose();
});

// An application that starts a session on every request: each answer carries
// the header. The parts a tab asks again for news, the deferred shards their
// new content holds, and live resources send none for theirs.
test("the answers to what news made a tab ask send no news: two tabs go quiet after one round", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const started = { "X-Templstack-Live": "reconnect" };
  const answers = (r) => (String(r.url).includes("/resource/") ? [200, "application/json", '[["t","one"]]', "", started] : [200, "text/html", String(r.url).endsWith("tool.log") ? "<log>" : "<p>new</p>", "", started]);
  const data = { r: [["queue.rows", ["1"], "t", "one"]], l: [["queue.rows", 5]] };
  const nodes = () => [cards(7), logs(), text("c.0", [["queue.rows", "live"], page0("1")], "one"), comment(`ts= ${JSON.stringify(data)}`)];
  const [a, b] = [await open(browser, { nodes: nodes(), table, answer: answers }), await open(browser, { nodes: nodes(), table, answer: answers })];
  for (const { doc } of [a, b]) doc.fragments.set("<log>", () => shard("tool.late", "3.1", ["defer"], [], h("p", {}, "wait")));
  await serve([a, b], 1_000);
  const sent = listen(browser);
  assert.deepEqual([a.asked(), b.asked()], [[], []]);
  serverAnswered(a.view, answer());
  await serve([a, b], 180_000);
  assert.equal(sent.length, 1, "the sign-in's");
  assert.deepEqual([a.asked(), b.asked()], [[], ["queue.rows", "tool.cards", "tool.late", "tool.log"]]);
  // A frame that no news caused: its answer is news again.
  b.live.at(-1).send(line(["refresh", "tool.cards", 8]));
  await flush();
  assert.equal(sent.length, 2);
});

test("each news taken drops the pages fetched ahead at once, however the asks are spaced", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const [live, plain] = [await connected(browser, { tag: ann }), await open(browser, { nodes: [h("p", {}, "x")], tag: ann })];
  await deliver(browser, news(ann));
  await deliver(browser, [1, "session", { id: "x", tag: null }]);
  assert.deepEqual([live.forgets(), plain.forgets()], [0, 0], "not taken");
  for (const tag of [bob, ann, null]) await deliver(browser, news(tag));
  assert.deepEqual([live.forgets(), plain.forgets(), live.live.length], [3, 3, 2]);
  live.tab.pagehide();
  live.tab.pageshow();
  assert.equal(live.forgets(), 4, "what it missed");
});

test("boot drops the pages navigation fetched ahead for news, and takes news before navigation loaded", async () => {
  const browser = fakeBrowser();
  const script = h("script", { src: runtimeUrl, "data-templstack-token": testToken, "data-templstack-build": "b1" });
  const doc = withToken(makeDocument(h("html", {}, h("head", {}, script), h("body", {}, "x"))));
  browser.open(doc);
  let forgets = 0;
  const [exprs, navigate] = [Promise.withResolvers(), Promise.withResolvers()];
  const load = async (name) => ({ "navigate.js": navigate.promise, "exprs.js": exprs.promise })[name] ?? { default: [] };
  const booted = boot(doc, load);
  await deliver(browser, news());
  exprs.resolve({ default: {} });
  await flush();
  await deliver(browser, news());
  navigate.resolve({ install: () => {}, forgetPages: (of) => (forgets += of === doc ? 1 : 0) });
  const page = await booted;
  assert.equal(forgets, 0);
  await deliver(browser, news());
  assert.equal(forgets, 1);
  page.dispose();
});

// C signs in; a page asked for before that starts late and names no one; C
// signs out by a document load, which names no one again.
test("a second document of no visitor is news too: a sign-out may lie between", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const page = await connected(browser, { tag: ann });
  await deliver(browser, news(bob));
  await deliver(browser, news(""));
  await tick(1_000);
  await tick(5_000);
  const before = page.live.length;
  await deliver(browser, news(""));
  assert.equal(page.live.length, before + 1);
});

test("while the server is full the live parts ask on their own, once per news, four at a time", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const nodes = ["one", "two", "three", "four", "five"].map((name, i) => shard(`tool.${name}`, String(i + 1), ["live=4"], []));
  const page = await open(browser, { nodes, answer: () => undefined });
  const all = ["tool.five", "tool.four", "tool.one", "tool.three", "tool.two"];
  await opened(page.live[0], all);
  await deliver(browser, news());
  page.live[1].respond(503, "text/plain", { "Retry-After": "600" });
  await flush();
  assert.deepEqual([page.state(), page.requests.length], ["capped", 4]);
  const answerAll = async () => {
    for (const request of page.requests) request.respond(200, "text/html", "<p>new</p>");
    await flush();
  };
  await answerAll();
  assert.deepEqual(page.asked(), all);
  await answerAll();
  // More news during the wait: the wait stands, the parts ask again.
  await tick(5_000);
  await deliver(browser, news());
  await answerAll();
  assert.deepEqual([page.live.length, page.requests.length], [2, 10]);
  await tick(60_000);
  assert.equal(page.requests.length, 10);
});

// A shard's request sent before the sign-out, whose answer lands after the
// news with a new instance and a resource of the old generations.
test("an answer from before the change that lands late does not keep a live part from asking", async (t) => {
  withClock(t);
  for (const landing of ["before the connection opens", "while the tab is hidden"]) {
    const browser = fakeBrowser();
    const data = { r: [["queue.rows", ["1"], "t", "one"]], l: [["queue.rows", 5]] };
    const nodes = [cards(7), logs(), text("c.0", [["queue.rows", "live"], page0("1")], "one"), comment(`ts= ${JSON.stringify(data)}`)];
    const page = await open(browser, { nodes, table, answer: () => undefined });
    page.doc.fragments.set("<late>", () => [...cards(7, "9"), comment(`ts= ${JSON.stringify(data)}`)]);
    const names = [["tool.cards", "tool.log"], [], 30_000, connId, ["queue.rows"]];
    page.live[0].respond(200);
    page.live[0].send(line(["open", ...names]) + line(["refresh", "tool.log", 5]));
    await flush();
    assert.deepEqual(page.asked(), ["tool.log"]);
    if (landing === "while the tab is hidden") await setVisibility(page, "hidden");
    await deliver(browser, news());
    page.requests[0].respond(200, "text/html", "<late>");
    await flush();
    if (landing === "while the tab is hidden") await setVisibility(page, "visible");
    const last = page.live.at(-1);
    assert.deepEqual(last.body, { shards: { "tool.cards": 0, "tool.log": 0 }, resources: { "queue.rows": 0 } }, landing);
    last.respond(200);
    last.send(line(["open", ...names]) + line(["refresh", "tool.cards", 7]) + line(["refresh", "tool.log", 5]) + line(["resource", "queue.rows", 5]));
    await flush();
    const asked = page.requests.slice(1).map((r) => `${new URL(r.url).pathname.split("/").at(-1)} ${r.body.instance ?? ""}`).sort();
    assert.deepEqual(asked, ["queue.rows ", "tool.cards 1", "tool.cards 9", "tool.log 3"], landing);
    // The new connection framed each once: from then on by generation again.
    for (const request of page.requests.slice(1)) request.respond(200, "text/html", "<p>new</p>");
    await flush();
    const before = page.requests.length;
    last.send(line(["refresh", "tool.cards", 7]));
    await flush();
    assert.equal(page.requests.length, before, landing);
  }
});

test("two tabs that both get the header connect once more each for the other's news, then are quiet", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const [a, b] = [await open(browser), await open(browser)];
  await serve([a, b], 500);
  const sent = listen(browser);
  serverAnswered(a.view, answer());
  serverAnswered(b.view, answer());
  await serve([a, b], 120_000);
  assert.equal(sent.length, 2);
  for (const page of [a, b]) assert.deepEqual([page.live.length, page.asked()], [3, ["tool.cards", "tool.log"]]);
});

test("a tab remembers the last 64 ids of the news it heard", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const page = await open(browser, { nodes: [h("p", {}, "x")] });
  const first = news();
  await deliver(browser, first);
  for (let i = 0; i < 63; i++) await deliver(browser, news());
  await deliver(browser, first);
  assert.equal(page.forgets(), 64, "still known");
  await deliver(browser, news());
  await deliver(browser, first);
  assert.equal(page.forgets(), 66, "forgotten for the 65th");
});

test("an ask held back that comes due while the tab is hidden waits until it is shown", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const page = await connected(browser);
  await deliver(browser, news());
  await serve([page], 250);
  const asked = page.requests.length;
  await deliver(browser, news());
  await setVisibility(page, "hidden");
  await tick(30_000);
  assert.deepEqual([page.live.length, page.requests.length], [2, asked]);
  await setVisibility(page, "visible");
  await serve([page], 10_000);
  assert.deepEqual([page.live.length, page.requests.length], [3, asked + 2]);
});

// The refusal starts a session too: it makes the tab's own connection again,
// whose first open asks the failed part again.
test("a live part that is always refused, with the header, is asked again once for a change, and sends no news", async (t) => {
  withClock(t);
  for (const status of [403, 500]) {
    const browser = fakeBrowser();
    const started = { "X-Templstack-Live": "reconnect" };
    const answers = (r) => (String(r.url).endsWith("tool.log") ? [status, "text/plain", "no", "", started] : [200, "text/html", "<p>new</p>", "", started]);
    const [a, b] = [await open(browser, { answer: answers }), await open(browser, { answer: answers })];
    await serve([a, b], 1_000);
    const sent = listen(browser);
    serverAnswered(a.view, answer());
    await serve([a, b], 180_000);
    assert.deepEqual([sent.length, a.asked(), b.asked()], [1, [], ["tool.cards", "tool.log"]], `status ${status}`);
    // A frame no news caused: its answer is news once, and the part asks
    // once more for the change that answer told of.
    a.live.at(-1).send(line(["refresh", "tool.log", 9]));
    await serve([a, b], 180_000);
    assert.deepEqual([sent.length, a.asked(), b.asked()], [2, ["tool.log", "tool.log"], ["tool.cards", "tool.cards", "tool.log", "tool.log"]], `status ${status}`);
  }
});
