// A page never comes to act for another visitor than it was rendered for,
// whatever the order its answers arrive in (visitor.js): once an answer put
// another visitor's part in it, or said that the session is another one, it
// takes no tag any more, also of a renewal of its own visitor's that was under
// way, whose cookie the browser stored last. The server tells a tag only for a
// sign-in from no one and for a renewal (ui/visitortold_test.go).
import { test } from "node:test";
import assert from "node:assert/strict";
import { createFetch } from "../navigateFetch.js";
import { livePath, staleFetch } from "../stale.js";
import { visitorSent, visitorShown } from "../visitor.js";
import { fakeFetch, h, makeDocument, withWindow } from "./fakeDom.mjs";

const [ann, ann2, ann3, bob] = ["1", "2", "3", "4"].map((digit) => digit.repeat(16));
const gives = (tag) => ({ "X-Templstack-Visitor": tag, "X-Templstack-Live": "reconnect" });
const swapped = { "X-Templstack-Live": "reconnect" }; // the function started bob's session in place of ann's
const changed = { "X-Templstack-Session": "changed" };

/** page is a page of tag: ask sends a request of a part, whose answer's headers are given to what it returns; fetched is the answer to a page's fetch. */
const page = (tag = ann) => {
  const doc = makeDocument(h("html", {}, h("head", {}), h("body", {})));
  const view = withWindow(doc, "http://localhost/a");
  visitorShown(doc, tag);
  const { fetch, requests } = fakeFetch();
  const send = staleFetch(fetch, "b1", view, async () => true);
  return {
    sent: () => visitorSent(view),
    show: (next) => visitorShown(doc, next),
    ask: (url = "/_templstack/shard/x") => {
      const answered = send(url, { method: "POST", headers: { "X-Templstack-Request": "1" } });
      const request = requests.at(-1);
      return async (headers, status = 200) => {
        request.respond(status, "text/html", "x", `http://localhost${url}`, headers);
        await answered;
      };
    },
    fetched: (from, to) => createFetch(doc, "b1").readAnswer(new Response("x", { headers: { "Content-Type": "text/html", "X-Templstack-Page": "b1", "X-Templstack-Visitor": to, "X-Templstack-Visitor-From": from } }), new URL("http://localhost/b"), "auto"),
  };
};

test("a renewal that arrives after a sign-in as another person, which stayed, is not taken", async () => {
  for (const last of ["a poll", "a prefetch"]) {
    const p = page();
    const [poll, act] = [p.ask(), p.ask("/_templstack/call/signIn")];
    await act(swapped);
    if (last === "a poll") await poll(gives(ann2));
    else await p.fetched(ann, ann2);
    assert.equal(p.sent(), ann, last);
  }
});

test("a renewal that arrives after another visitor's part is not taken", async () => {
  const p = page();
  const renewal = p.ask();
  await p.ask()(changed);
  await renewal(gives(ann2));
  await p.fetched(ann, ann3);
  assert.equal(p.sent(), ann);
});

test("another visitor's part that arrives after a renewal takes the tag back", async () => {
  for (const headers of [changed, swapped]) {
    const p = page();
    const other = p.ask();
    await p.ask()(gives(ann2));
    assert.equal(p.sent(), ann2);
    await other(headers);
    assert.equal(p.sent(), ann);
    await p.fetched(ann2, ann3);
    assert.equal(p.sent(), ann);
  }
});

test("of two sign-ins in flight on a page of no one the first is taken, whoever's the last", async () => {
  const p = page("");
  const [first, second] = [p.ask(), p.ask()];
  await first(gives(ann));
  await second(gives(bob));
  assert.equal(p.sent(), ann);
  await p.fetched(ann, ann2); // the page may hold bob's parts
  assert.equal(p.sent(), ann);
});

test("a request of a layout that outlives its page gives the next page a renewal, never another visitor", async () => {
  for (const [headers, want] of [[gives(ann2), ann2], [swapped, ann]]) {
    const p = page();
    const layout = p.ask();
    p.show(ann);
    await layout(headers);
    assert.equal(p.sent(), want);
  }
});

test("a page whose own act was refused, or whose live connection is another's, still takes a renewal under way", async () => {
  for (const [url, status] of [["/_templstack/call/save", 412], [livePath, 200]]) {
    const p = page();
    const renewal = p.ask();
    await p.ask(url)(changed, status);
    await renewal(gives(ann2));
    assert.equal(p.sent(), ann2);
  }
});

test("a page of no one goes on with none after a change that names no one", async () => {
  const p = page("");
  await p.ask()(swapped);
  assert.equal(p.sent(), "");
  await p.ask()(gives(ann));
  assert.equal(p.sent(), ann);
});
