// The snapshots of a page whose render key is written (docs/urlstatewrites.md,
// "Writing a render key"): body := Snapshot(ctx, "body", post.Body) is the
// record's. A move starts from what the next page renders, as a link; the
// render of typed text keeps a snapshot only where the next page renders it
// with the same value, and is held back where an edited one would be lost.
// Under both drivers (renderWriteRecord.mjs).
import { test } from "node:test";
import assert from "node:assert/strict";
import { follow } from "../expr.js";
import { queryWriteGap } from "../urlState.js";
import { settle } from "./navigateRegionFake.mjs";
import { openRecord } from "./renderWriteRecord.mjs";

const plain = { draft: "", guarded: false };
const one = ["/a", "1", "1"];
const two = ["/a?page=2", "2", "2"];

for (const driver of ["history", "api"]) {
  const edit = async (s, text) => {
    s.at("body").typeInto(text, text.length);
    await settle();
  };
  const warnings = (t) => {
    const { mock } = t.mock.method(console, "warn", () => {});
    return () => mock.calls.map((c) => String(c.arguments[0]));
  };

  for (const [what, act] of [
    ["the visitor's", (s) => s.click("stSetPage")],
    ["a script's", async (s) => (s.signal("page").set(2n), await s.wait(0))],
  ]) {
    test(`${driver}: ${what} move shows the next record's body, which Save then writes`, async (t) => {
      const s = await openRecord(t, driver, plain);
      await act(s);
      assert.deepEqual([s.now(), s.at("body").value, await s.saved()], [two, "body 2", "2 body 2 "]);
    });
  }

  test(`${driver}: the visitor's move discards an edited body, as a link; asked where a guard is true`, async (t) => {
    const s = await openRecord(t, driver, { draft: "" });
    await edit(s, "mine");
    await s.click("stSetPage");
    assert.deepEqual([s.asked, s.now(), s.at("body").value], [["Leave?"], two, "body 2"]);
  });

  test(`${driver}: declined, the edited body stays with its record`, async (t) => {
    const s = await openRecord(t, driver, { draft: "", answer: false });
    await edit(s, "mine");
    await s.click("stSetPage");
    assert.deepEqual([s.now(), await s.saved()], [one, "1 mine "]);
  });

  test(`${driver}: a script's move is dropped for an edited body, and says so`, async (t) => {
    const s = await openRecord(t, driver, { ...plain, dev: true });
    const said = warnings(t);
    await edit(s, "mine");
    s.signal("page").set(2n);
    await s.wait(5000);
    assert.deepEqual([s.now(), s.paths(), await s.saved()], [one, [], "1 mine "]);
    assert.match(said().join("\n"), /a write of "page" that no event of the visitor's made was dropped: .*the snapshot "body"/);
  });

  test(`${driver}: a body edited while a script's move is on its way drops the move`, async (t) => {
    const s = await openRecord(t, driver, plain);
    s.state.hold = true;
    s.signal("page").set(2n);
    await s.wait(0);
    await edit(s, "mine");
    s.requests[0].respond(200, "text/html", "/a?page=2", "", { "X-Templstack-Page": "build1" });
    await s.wait(0);
    assert.deepEqual([s.now(), await s.saved()], [one, "1 mine "]);
  });

  // The entry's record: the values of the page it shows now, for its
  // address, never those of the page it had.
  test(`${driver}: after a move the entry's record is the next page's, also back over it and over an older one`, async (t) => {
    const s = await openRecord(t, driver, plain);
    const items = new Map();
    s.window.sessionStorage = { getItem: (key) => items.get(key) ?? null, setItem: (key, value) => void items.set(key, value), removeItem: (key) => void items.delete(key) };
    const recorded = () => [...items].filter(([key]) => key.startsWith("templstack:snapshot:")).map(([, text]) => JSON.parse(text)).map(({ url, values }) => [url, values.body?.[1]]);
    const awayAndBack = async () => {
      await follow("/b", {});
      await s.wait(0);
      s.back();
      await s.wait(0);
    };
    await edit(s, "mine");
    await awayAndBack();
    assert.deepEqual([s.now(), s.at("body").value], [one, "mine"], "back over an edited record");
    await s.click("stSetPage");
    assert.deepEqual(recorded().filter(([url]) => url.startsWith("/a")), [["/a?page=2", "body 2"]]);
    await awayAndBack();
    assert.deepEqual([s.now(), s.at("body").value], [two, "body 2"]);
    s.act(() => s.signal("page").set(1n));
    await s.wait(0);
    assert.deepEqual([s.now(), s.at("body").value], [one, "body 1"], "the first record as the server has it");
    await awayAndBack();
    assert.deepEqual([s.now(), s.at("body").value], [one, "body 1"]);
  });

  // -------------------------------------------------------------------------
  // Typed text

  const search = async (s, text) => {
    s.type(text);
    await s.wait(queryWriteGap);
    await s.wait(0);
  };

  test(`${driver}: typed text keeps an edited body of the same record`, async (t) => {
    const s = await openRecord(t, driver, plain);
    await edit(s, "mine");
    await search(s, "a");
    assert.deepEqual([s.address(), s.at("stDraft").textContent, await s.saved()], ["/a?q=a", "a", "1 mine "]);
  });

  const byText = { body: (params) => `about ${params.get("q") ?? ""}` };

  test(`${driver}: typed text that names another body shows that body where it was not edited`, async (t) => {
    const s = await openRecord(t, driver, { ...plain, page: byText });
    await search(s, "a");
    assert.deepEqual([s.at("stDraft").textContent, await s.saved()], ["a", "1 about a "]);
  });

  test(`${driver}: typed text that names another body is held back by an edited one`, async (t) => {
    const s = await openRecord(t, driver, { ...plain, page: byText, dev: true });
    const said = warnings(t);
    await edit(s, "mine");
    await search(s, "a");
    assert.deepEqual([s.address(), s.at("stDraft").textContent, await s.saved()], ["/a?q=a", "", "1 mine "]);
    assert.match(said().join("\n"), /changed the address of \/a alone: .*the snapshot "body"/);
    await edit(s, "about ");
    await s.wait(0);
    assert.deepEqual([s.at("stDraft").textContent, s.at("body").value], ["a", "about a"], "as it was: nothing is lost");
  });

  test(`${driver}: an edited body the next page renders, saved meanwhile, holds nothing back`, async (t) => {
    let stored = "old";
    const s = await openRecord(t, driver, { ...plain, page: { body: () => stored } });
    await edit(s, "mine");
    stored = "mine";
    await search(s, "a");
    assert.deepEqual([s.at("stDraft").textContent, await s.saved()], ["a", "1 mine "]);
  });
}
