// A page that got another visitor's content, in a part's answer marked changed
// or over a live connection whose answer was (visitor.js): it takes no tag any
// more and sends no act, whatever tag it has, until a page without that
// content is shown, which replaces it whole.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { sessionBack } from "../sessionGone.js";
import { visitorShown } from "../visitor.js";
import { flush } from "./liveFake.mjs";
import { releaseEach } from "./testStart.mjs";
import { ann, bob, booted, changed, gives, gone, markup, page, reconnect, renewed, sent } from "./visitorFake.mjs";

releaseEach();

// The tab's session becomes bob's while a renewal of ann's is under way, and
// the live connection is made again, for bob.
const reconnected = async (t) => {
  const p = await page(t, { events: true });
  await p.open();
  const renewal = await p.ask("call");
  await p.lose();
  await p.open(changed);
  assert.equal(p.mark(), "changed");
  return Object.assign(p, { renew: () => p.answer(renewal, [200, "application/json", '["i","1"]', "", gives(renewed)]) });
};

test("a live connection of another visitor: its answer alone locks nothing", async (t) => {
  const p = await reconnected(t);
  await p.renew();
  assert.deepEqual([sent(await p.ask("call")), p.mark()], [renewed, null]);
});

for (const frame of ["event", "value"]) {
  test(`a live connection of another visitor: its first ${frame} frame locks the page, before and after a renewal`, async (t) => {
    for (const late of [true, false]) {
      const p = await reconnected(t);
      if (frame === "value") await p.follow();
      if (!late) await p.renew();
      await p[frame]();
      if (late) await p.renew();
      if (frame === "event") assert.deepEqual(p.heard, ["theirs"], "the page shows it");
      assert.deepEqual([await p.act("call"), p.failures.at(-1)?.reason, sent(await p.ask("resource")), p.mark()], [0, "visitor changed", ann, "changed"], `late ${late}`);
    }
  });
}

test("a live connection of the page's own visitor locks nothing, nor one from before another visitor's page", async (t) => {
  const own = await page(t, { events: true });
  await own.open();
  await own.event();
  assert.deepEqual([await own.act("call"), own.mark()], [1, null]);
  const p = await reconnected(t);
  visitorShown(p.doc, bob);
  sessionBack(p.doc);
  await p.event();
  assert.deepEqual([sent(await p.ask("call")), p.mark()], [bob, null]);
});

test("a guard's word on a locked page stays as more frames come over the live connection", async (t) => {
  const p = await reconnected(t);
  await p.event();
  assert.equal(p.mark(), "changed");
  await p.answer(await p.ask("resource"), [401, "text/plain", "", "", gone]);
  assert.equal(p.mark(), "gone");
  await p.event();
  assert.equal(p.mark(), "gone");
});

// The answers of the reads that bring nothing to show lock the page too: the
// names of its live connection, and the abort of the uploads it began.
const namesAnswered = async (p, headers) => {
  (await p.rename()).respond(204, "", headers);
  await flush();
};
const abortAnswered = async (p, headers) => {
  const begin = await p.ask("form");
  const begun = { token: "begun", partSize: 4, parts: 1, urls: ["https://store.test/1"], header: {}, collect: "", signs: true, failed: "no" };
  await p.answer(begin, [200, "application/json", JSON.stringify(begun)]);
  p.view.dispatchEvent({ type: "pagehide" });
  await flush();
  assert.equal(new URL(p.requests.at(-1).url).searchParams.get("_upload"), "abort");
  await p.answer(p.requests.at(-1), [204, "", "", "", headers]);
};

for (const [what, options, answered] of [["a names update", {}, namesAnswered], ["an upload abort", { form: "direct" }, abortAnswered]]) {
  test(`a marked answer to ${what} locks the page`, async (t) => {
    for (const [headers, want] of [[{}, [1, null]], [changed, [0, "changed"]]]) {
      const p = await page(t, options);
      await p.open();
      await answered(p, headers);
      assert.deepEqual([await p.act("call"), p.mark()], want);
    }
  });
}

test("another visitor's part that answers a request of an older tag locks the page with the mark", async (t) => {
  const p = await page(t);
  await p.open();
  const other = await p.ask("call");
  await p.answer(await p.ask("call"), [200, "application/json", '["i","1"]', "", gives(renewed)]);
  await p.answer(await p.ask("call"), [200, "application/json", '["i","1"]', "", reconnect]); // another person's session, started in place
  await p.answer(other, [200, "application/json", '["i","1"]', "", changed]);
  assert.deepEqual([await p.act("call"), p.failures.at(-1)?.reason, p.mark()], [0, "visitor changed", "changed"]);
});

const mixed = async (t, options) => {
  const p = await page(t, options);
  await p.open();
  await p.answer(await p.ask("shard"), markup(changed));
  return p;
};

for (const [kind, form, name, label] of [
  ["call", "plain", "app.save", "procedure"],
  ["stream", "plain", "app.feed", "stream"],
  ["form", "plain", "post", "form"],
  ["form", "direct", "post", "form"],
]) {
  test(`a ${form === "direct" ? "form with an upload" : kind} of a page with another visitor's content fails as visitor changed, and nothing is sent`, async (t) => {
    const p = await mixed(t, { form });
    assert.equal(await p.act(kind), 0);
    assert.deepEqual(p.failures, [{ kind: label, name, status: 412, reason: "visitor changed" }]);
    assert.deepEqual([p.mark(), p.moves], ["changed", []]);
    visitorShown(p.doc, ann); // a page shown, of the same tag: the application's name for its visitor
    sessionBack(p.doc);
    assert.deepEqual([await p.act(kind), p.mark()], [1, null]);
  });
}

test("a page with another visitor's content still reads, its restarting stream too", async (t) => {
  const p = await mixed(t);
  for (const kind of ["shard", "resource"]) assert.equal(await p.act(kind), 1, kind);
  const before = p.requests.length;
  await p.follow();
  assert.equal(p.requests.length, before + 1);
});

test("a page of no one goes on acting: no content is another visitor's there", async (t) => {
  const p = await mixed(t, { tag: null });
  assert.equal(await p.act("call"), 1);
});

test("the mark of a page with another visitor's content stays as it comes from the back-forward cache", async (t) => {
  const p = await mixed(t);
  p.view.dispatchEvent({ type: "pageshow", persisted: true });
  assert.deepEqual([p.mark(), await p.act("call")], ["changed", 0]);
});

// The layouts stay around a region: with another visitor's part in one, the
// next page replaces them too.
for (const [name, show] of [["a navigation", (s) => s.show("/b", () => $.go("/b"))], ["a refresh", (s) => s.show("/a", () => $.refreshPage())]]) {
  test(`${name} replaces a page with another visitor's content whole, its layouts too, and the page acts again`, async (t) => {
    const s = await booted(t, { region: true });
    await s.answer(await s.click("layout"), changed);
    assert.equal(await s.click(), null, "locked");
    const old = s.doc.body;
    await show(s);
    assert.deepEqual([s.doc.body !== old, s.window.loads, s.doc.documentElement.getAttribute("data-templstack-session")], [true, [], null]);
    await s.answer(await s.click("layout"), gives(renewed));
    assert.equal(sent(await s.click()), renewed);
  });
}

test("a region swap leaves the page's tag and its lock: the layouts are the page's before", async (t) => {
  for (const [headers, want] of [[reconnect, ann], [{}, renewed]]) {
    const s = await booted(t, { region: true });
    const [renewal, other] = [await s.click("layout"), await s.click("layout")];
    await s.answer(other, headers); // another person's session started in place, or nothing
    const old = s.doc.body;
    await s.show("/b", () => $.go("/b"));
    assert.equal(s.doc.body, old);
    await s.answer(renewal, gives(renewed));
    assert.equal(sent(await s.click()), want);
  }
});
