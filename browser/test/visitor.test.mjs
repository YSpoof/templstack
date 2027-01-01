// The visitor a page was rendered for (visitor.js): every request of the
// runtime names it, or the one an answer gave the page; an answer that says
// the page is of another visitor (X-Templstack-Session: changed) marks the html
// element, and a refused act fails. Nothing reloads, refreshes or navigates.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { createFetch } from "../navigateFetch.js";
import { sessionBack } from "../sessionGone.js";
import { refusalText, staleAnswer, staleFetch, visitorText } from "../stale.js";
import { visitorShown } from "../visitor.js";
import { fakeFetch } from "./fakeDom.mjs";
import { flush, tick } from "./liveFake.mjs";
import { paths, press } from "./navigateHistoryFake.mjs";
import { releaseEach } from "./testStart.mjs";
import { again, ann, bob, booted, changed, edit, editing, gives, gone, goneRefresh, markup, page, reconnect, refused, renewed, renews, row, sent, unreadable } from "./visitorFake.mjs";

releaseEach();

// Sent (V1).
for (const [name, tag, want] of [
  ["a visitor's tag", ann, ann],
  ["a page that names no one", null, ""],
  ["a page a shared cache may keep", "?", "?"],
  ["a tag that cannot be read: nothing", unreadable, undefined],
]) {
  test(`every kind of request names the page's visitor: ${name}`, async (t) => {
    const p = await page(t, { tag });
    const got = { live: sent(p.live[0]) };
    await p.open();
    for (const kind of ["call", "form", "shard", "resource", "stream"]) got[kind] = sent(await p.ask(kind));
    got.names = sent(await p.rename());
    assert.deepEqual(got, { live: want, call: want, form: want, shard: want, resource: want, stream: want, names: want });
    for (const request of [p.live[0], ...p.requests, p.names[0]]) assert.equal(request.init.headers["X-Templstack-Page"], "b1");
  });

  test(`an upload hook's request names the page's visitor: ${name}`, async (t) => {
    const p = await page(t, { tag, form: "direct" });
    const hook = await p.ask("form");
    assert.equal(new URL(hook.url).searchParams.get("_upload"), "begin");
    assert.equal(sent(hook), want);
  });
}

test("a request that is not the runtime's, and a page without a build, name no one", async (t) => {
  const p = await page(t);
  const init = { headers: { "X-Templstack-Request": "1" } };
  p.fetch("https://store.test/part", { method: "PUT" });
  const { fetch, requests } = fakeFetch();
  staleFetch(fetch, null, p.view, async () => true)("/x", init);
  assert.equal(p.requests.at(-1).init.headers, undefined);
  assert.deepEqual(requests[0].init, init);
});

// Adopted (V5).
test("a tag an answer gives is sent from then on, by every kind of request", async (t) => {
  const p = await page(t);
  await p.open();
  await p.answer(await p.ask("call"), [200, "application/json", '["i","1"]', "", { ...gives(renewed), ...reconnect }]);
  assert.equal(p.live.length, 2, "the session changed: the connection is made again");
  const got = [sent(p.live[1])];
  await p.open();
  p.requests.length = 0;
  for (const kind of ["call", "form", "shard", "resource", "stream"]) got.push(sent(await p.ask(kind)));
  got.push(sent(await p.rename()));
  assert.deepEqual(got, Array(7).fill(renewed));
  assert.deepEqual([p.mark(), p.moves], [null, []]);
});

test("a page that names no one takes the tag of who signed in on it", async (t) => {
  const p = await page(t, { tag: null });
  await p.answer(await p.ask("form"), [204, "", "", "", { "X-Templstack-Stay": "1", ...gives(ann) }]);
  assert.equal(sent(await p.ask("form")), ann);
});

test("an adopted tag ends at a page shown, which sends its own", async (t) => {
  const p = await page(t);
  await p.answer(await p.ask("call"), [200, "application/json", '["i","1"]', "", gives(renewed)]);
  visitorShown(p.doc, bob);
  assert.equal(sent(await p.ask("call")), bob);
  visitorShown(p.doc, null);
  assert.equal(sent(await p.ask("call")), undefined);
});

test("two in flight: the last to arrive gives the tag, as its cookie is the browser's", async (t) => {
  for (const order of [[0, 1], [1, 0]]) {
    const p = await page(t);
    const requests = [await p.ask("call"), await p.ask("form")];
    const tags = [renewed, again];
    for (const i of order) await p.answer(requests[i], [204, "", "", "", { "X-Templstack-Stay": "1", ...gives(tags[i]) }]);
    assert.equal(sent(await p.ask("resource")), tags[order[1]], `order ${order}`);
  }
});

test("an answer to a request of a page that left gives nothing to another visitor's, and marks nothing", async (t) => {
  const p = await page(t);
  await p.open();
  const [given, marked] = [await p.ask("resource"), await p.ask("shard")];
  visitorShown(p.doc, bob);
  await p.answer(given, [200, "application/json", '[["t","two"]]', "", gives(renewed)]);
  await p.answer(marked, markup(changed));
  assert.deepEqual([sent(await p.ask("call")), p.mark()], [bob, null]);
});

// A session renewed on a page fetch (V7).
const fetched = (p, priority, headers, status = 200) => createFetch(p.doc, "b1").readAnswer(new Response(status === 204 ? null : "x", { status, headers: { "Content-Type": "text/html", "X-Templstack-Page": "b1", ...headers } }), new URL("http://localhost/b"), priority);

for (const [name, priority] of [["a prefetch", "auto"], ["a prefetch of a visible link, or a check,", "low"], ["a navigation", null]]) {
  test(`${name} whose session was renewed from the page's own gives its tag; any other gives none`, async (t) => {
    for (const [headers, want, status] of [
      [renews(ann, renewed), renewed],
      [renews(bob, renewed), ann],
      [gives(renewed), ann],
      [{ "X-Templstack-Visitor-From": ann }, ann],
      // No page of this build, as a prefetch declined for a waiting flash.
      [{ ...renews(ann, renewed), "X-Templstack-Page": "" }, renewed],
      [{ ...renews(ann, renewed), "X-Templstack-Redirect": "/c" }, renewed, 204],
      [renews(ann, renewed), renewed, 404],
      [{ ...renews(ann, renewed), "X-Templstack-Page": "" }, renewed, 401],
    ]) {
      const p = await page(t);
      await fetched(p, priority, headers, status).catch((error) => assert.ok(error.loadsAsDocument));
      assert.deepEqual([sent(await p.ask("call")), p.mark(), p.moves], [want, null, []], JSON.stringify(headers));
    }
  });
}

test("two fetches that renewed the same session: the last to arrive gives the tag; another visitor's never", async (t) => {
  for (const [first, last] of [[renewed, again], [again, renewed]]) {
    const p = await page(t);
    await fetched(p, "auto", renews(ann, first));
    await fetched(p, null, renews(ann, last));
    assert.equal(sent(await p.ask("call")), last);
    await fetched(p, "auto", renews(bob, "5".repeat(16)));
    assert.equal(sent(await p.ask("call")), last);
    visitorShown(p.doc, bob);
    await fetched(p, "auto", renews(ann, first)); // of the page that left
    assert.equal(sent(await p.ask("call")), bob);
  }
});

test("a page whose tag cannot be read takes none from a renewal", async (t) => {
  const p = await page(t, { tag: unreadable });
  await fetched(p, "auto", renews(ann, renewed));
  assert.equal(sent(await p.ask("call")), undefined);
});

test("a page fetched ahead marks nothing, and a renewal leaves changed: the page holds another visitor's parts", async (t) => {
  for (const priority of ["low", "auto"]) {
    const p = await page(t);
    await fetched(p, priority, changed);
    assert.equal(p.mark(), null);
    await p.answer(await p.ask("resource"), [200, "application/json", '[["t","two"]]', "", changed]);
    await fetched(p, priority, renews(bob, renewed));
    assert.equal(p.mark(), "changed");
    await fetched(p, priority, renews(ann, renewed));
    assert.deepEqual([p.mark(), sent(await p.ask("resource"))], ["changed", ann]);
  }
});

// Marked (V6).
test("the mark comes from the answer of every read, which is shown", async (t) => {
  const reads = {
    shard: async (p) => p.answer(await p.ask("shard"), markup(changed)),
    resource: async (p) => p.answer(await p.ask("resource"), [200, "application/json", '[["t","two"]]', "", changed]),
    live: async (p) => {
      await p.lose();
      await p.open(changed);
    },
    names: async (p) => {
      (await p.rename()).respond(204, "", changed);
      await flush();
    },
  };
  for (const [name, read] of Object.entries(reads)) {
    const p = await page(t);
    await p.open();
    assert.equal(p.mark(), null);
    await read(p);
    assert.deepEqual([p.mark(), p.moves, p.failures], ["changed", [], []], name);
    if (name === "resource") assert.equal(p.texts().includes("two"), true);
    if (name === "shard") assert.equal(p.texts().includes("new"), true);
  }
});

test("an answer of 500 or more marks nothing", async (t) => {
  const p = await page(t);
  await p.answer(await p.ask("call"), [500, "text/plain", "no", "", changed]);
  assert.equal(p.mark(), null);
});

test("gone and changed: the last word counts", async (t) => {
  const p = await page(t);
  for (const [word, want] of [[gone, "gone"], [changed, "changed"], [gone, "gone"]]) {
    await p.answer(await p.ask("resource"), [401, "text/plain", "no", "", word]);
    assert.equal(p.mark(), want);
  }
  assert.deepEqual(p.moves, []);
});

test("a tag taken ends a guard's gone too", async (t) => {
  const p = await page(t);
  await p.answer(await p.ask("resource"), [401, "text/plain", "no", "", gone]);
  assert.equal(p.mark(), "gone");
  await p.answer(await p.ask("call"), [200, "application/json", '["i","1"]', "", gives(renewed)]);
  assert.deepEqual([p.mark(), sent(await p.ask("call"))], [null, renewed]);
});

test("changed takes back the refresh a hidden page waits with", async (t) => {
  for (const [last, want] of [[{}, ["refresh"]], [changed, []]]) {
    const p = await page(t);
    const [first, second] = [await p.ask("resource"), await p.ask("call")];
    p.doc.fakeVisibility = "hidden";
    await p.answer(first, [401, "text/plain", "no", "", goneRefresh]);
    await p.answer(second, [412, "text/plain", "no", "", last]);
    p.doc.fakeVisibility = "visible";
    p.doc.dispatch("visibilitychange");
    await flush();
    assert.deepEqual(p.moves, want);
  }
});

test("a live shard kept again leaves changed, and takes gone", async (t) => {
  for (const [word, want] of [[changed, "changed"], [gone, null]]) {
    const p = await page(t);
    await p.open();
    await p.answer(await p.ask("resource"), [401, "text/plain", "no", "", word]);
    await p.lose();
    await p.open();
    assert.equal(p.mark(), want);
  }
});

test("a page shown takes the mark, one from the back-forward cache too", async (t) => {
  const p = await page(t);
  for (const shown of [() => sessionBack(p.doc), () => p.view.dispatchEvent({ type: "pageshow", persisted: true })]) {
    await p.answer(await p.ask("call"), refused);
    assert.equal(p.mark(), "changed");
    shown();
    assert.equal(p.mark(), null);
  }
});

test("a session change leaves changed, and a tag its answer gives is not taken", async (t) => {
  for (const headers of [reconnect, { ...reconnect, ...gives(renewed) }, gives(renewed)]) {
    const p = await page(t);
    const change = await p.ask("call");
    await p.answer(await p.ask("resource"), [200, "application/json", '[["t","two"]]', "", changed]);
    assert.equal(p.mark(), "changed");
    await p.answer(change, [200, "application/json", '["i","1"]', "", headers]);
    assert.deepEqual([p.mark(), p.moves, sent(await p.ask("resource"))], ["changed", [], ann]);
  }
});

test("changed about a tag the page no longer sends marks nothing; the act fails all the same", async (t) => {
  const p = await page(t);
  const [change, act] = [await p.ask("call"), await p.ask("form")];
  await p.answer(change, [200, "application/json", '["i","1"]', "", gives(renewed)]);
  await p.answer(act, refused);
  assert.deepEqual([p.mark(), p.failures.map((f) => f.reason)], [null, ["visitor changed"]]);
});

// Failed (V6).
for (const [kind, form, name, label, at] of [
  ["call", "plain", "app.save", "procedure", 1],
  ["stream", "plain", "app.feed", "stream", 2],
  ["form", "plain", "post", "form", 3],
  ["form", "direct", "post", "form", 3],
]) {
  test(`a refused ${form === "direct" ? "upload hook" : kind} fails as visitor changed, and nothing else happens`, async (t) => {
    const p = await page(t, { form });
    await p.open();
    await p.answer(await p.ask(kind), refused);
    const before = p.requests.length;
    await tick(60_000);
    assert.equal(p.texts().slice(-3)[at - 1], "visitor changed");
    assert.deepEqual(p.failures, [{ kind: label, name, status: 412, reason: "visitor changed" }]);
    assert.deepEqual(p.handled, [{ Kind: label, Name: name, Status: 412n, Reason: "visitor changed" }]);
    assert.deepEqual([p.mark(), p.moves, p.requests.length], ["changed", [], before]);
  });
}

test("the text and the reason of a refused act are the shared table's", async (t) => {
  assert.equal(visitorText, row.failed);
  const p = await page(t);
  await p.answer(await p.ask("call"), refused);
  assert.deepEqual([p.texts().at(-3), p.failures[0].reason, p.failures[0].status, p.mark()], [row.failed, row.failed, row.status, row.headers["X-Templstack-Session"]]);
});

// A guard that handed the act on had its say: the header is its word, not
// "changed" (ui/visitorjoin_test.go has the server's answer). The same status
// and headers come from a function that fails with 412 behind such a guard, so
// the act fails with its status, and the page does what the guard asked.
test("a refused act whose guard said gone fails with its status, and the guard's word is followed", async (t) => {
  for (const [word, moves] of [[gone, []], [goneRefresh, ["refresh"]]]) {
    const p = await page(t);
    await p.answer(await p.ask("form"), [row.status, row.type, row.body, "", { "Cache-Control": "no-store", ...word }]);
    assert.deepEqual([p.texts().at(-1), p.failures[0].reason, p.mark(), p.moves], ["status 412", "status 412", "gone", moves]);
  }
});

test("the build's 412 still reloads, and an application's own is a status", async (t) => {
  const p = await page(t);
  await p.answer(await p.ask("call"), [412, "text/plain", "no", "", { "X-Templstack-Page": "b2" }]);
  assert.deepEqual([p.moves, p.failures[0].reason, p.mark()], [["stale reload"], "stale page", null]);
  const own = await page(t);
  await own.answer(await own.ask("call"), [412, "text/plain", "no"]);
  assert.deepEqual([own.moves, own.failures[0].reason, own.mark()], [[], "status 412", null]);
});

test("a refusal is never the build's 412, whatever it names", () => {
  const answer = (status, headers) => new Response("", { status, headers });
  const both = answer(412, { ...changed, "X-Templstack-Page": "b2" });
  assert.deepEqual([staleAnswer(both), refusalText(both)], [false, "visitor changed"]);
  assert.deepEqual([refusalText(answer(403, changed)), refusalText(answer(412, gone))], ["status 403", "status 412"]);
});

test("answers without the new values change nothing on a page that names no one", async (t) => {
  const p = await page(t, { tag: null });
  await p.open();
  await p.answer(await p.ask("call"), [200, "application/json", '["i","1"]', "", reconnect]);
  await p.open();
  p.requests.length = 0;
  await p.answer(await p.ask("shard"), markup());
  await p.answer(await p.ask("resource"), [200, "application/json", '[["t","two"]]']);
  await p.answer(await p.ask("form"), [204, "", "", "", { "X-Templstack-Stay": "1" }]);
  assert.deepEqual([p.mark(), p.moves, p.failures, sent(await p.ask("call"))], [null, [], [], ""]);
});

// The runtime's boot and the navigation's swap.
test("boot sends the page's tag, then the adopted one; a refresh shows the next page, which sends its own", async (t) => {
  const s = await booted(t);
  assert.equal(await s.call(gives(renewed)), ann);
  assert.equal(await s.call(), renewed);
  s.state.tag = bob;
  const old = s.doc.body;
  await s.show("/a", () => $.refreshPage());
  assert.deepEqual([s.doc.body !== old, s.window.loads], [true, []], "shown in place");
  assert.equal(await s.call(), bob);
});

test("a navigation superseded after its answer: the page that stays takes the tag of the session renewed", async (t) => {
  for (const [from, want] of [[ann, renewed], [bob, ann]]) {
    const s = await booted(t);
    s.state.held = "/b"; // its answer came, its text does not
    const old = s.doc.body;
    await s.show("/b", () => $.go("/b"), renews(from, renewed));
    $.go("/c");
    await s.settle();
    s.doc.getElementById("save").dispatch("click");
    await s.settle();
    assert.deepEqual([s.calls(), s.doc.body === old], [[want], true]);
  }
});

test("a navigation shown sends its own page's tag, whatever its answer gave", async (t) => {
  const s = await booted(t);
  s.state.tag = again;
  await s.show("/b", () => $.go("/b"), renews(ann, renewed));
  assert.equal(await s.call(), again);
});

test("a tag adopted drops the pages fetched ahead, the old one's: the click asks again", async (t) => {
  for (const [from, want] of [[ann, ["/b", "/c", "/b"]], [bob, ["/b", "/c"]]]) {
    const s = await booted(t);
    await s.show("/b", () => press(s.doc, "to/b"));
    await s.show("/c", () => press(s.doc, "to/c"), renews(from, renewed));
    const click = { type: "click", target: s.doc.getElementById("to/b"), button: 0, preventDefault: () => {} };
    s.doc.dispatchEvent(click);
    s.window.fire("click", click);
    await s.settle();
    assert.deepEqual(paths(s.requests), want);
  }
});

for (const region of [false, true]) {
  test(`a change as the old ${region ? "page region" : "body"} is removed calls with the old page's tag`, async (t) => {
    const s = await booted(t, { region });
    // A region alone is replaced between pages of one visitor: the page left had adopted a tag.
    if (region) await s.call(gives(renewed));
    else s.state.tag = bob;
    const old = s.doc.body;
    edit(s.doc.getElementById("field"));
    await s.show("/b", () => $.go("/b"));
    assert.deepEqual([editing(), s.doc.body === old], [false, region]);
    assert.equal(s.calls().at(-1), region ? renewed : ann);
    assert.equal(await s.call(), region ? renewed : bob); // around a region the page stays
  });
}
