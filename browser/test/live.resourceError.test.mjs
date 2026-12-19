// A live resource's refresh that fails: the quiet request a resource frame
// starts announces templstack:error with kind resource, as any request of
// the resource does, and the values the page shows are kept.
import { test } from "node:test";
import assert from "node:assert/strict";
import { comment } from "./fakeDom.mjs";
import { connId, flush, livePage, withTimers } from "./liveFake.mjs";
import { page0, table, text } from "./resourceFake.mjs";
import { noAnswer } from "./rereadFake.mjs";

const rows = "queue.rows";
const q = [rows, "live"];

// errorPage shows queue.rows for 1, live from the table at generation 5,
// and its Failed, and records the templstack:error events.
const errorPage = (t) => {
  withTimers(t);
  const data = { r: [[rows, ["1"], "t", "one"]], l: [[rows, 5]] };
  const nodes = [text("c.0", [q, page0("1")], "one"), text("c.2", [q], ""), comment(`ts= ${JSON.stringify(data)}`)];
  const page = livePage(nodes, { table, answer: () => undefined });
  const failures = [];
  page.doc.addEventListener("templstack:error", (e) => failures.push(e.detail));
  const html = page.doc.documentElement;
  return {
    ...page,
    failures,
    texts: () => html.querySelectorAll("p").map((p) => p.textContent),
    resources: () => page.requests.filter((r) => String(r.url).includes("/_templstack/resource/")),
  };
};

// refreshed opens the live connection keeping queue.rows and sends one
// resource frame, which starts a live refresh.
const refreshed = async (p) => {
  await flush();
  p.live[0].respond(200);
  p.live[0].send(`${JSON.stringify(["open", [], [], 30_000, connId, [rows]])}\n`);
  await flush();
  p.live[0].send(`${JSON.stringify(["resource", rows, 9])}\n`);
  await flush();
  assert.equal(p.resources().length, 1, "the frame asked again");
};

for (const [name, answer, status, reason] of [
  ["a status", (r) => r.respond(500, "text/plain", "down"), 500, "status 500"],
  ["the network", (r, p) => noAnswer(p.resources), 0, "network"],
]) {
  test(`a live refresh that fails with ${name} announces templstack:error, the value kept`, async (t) => {
    const p = errorPage(t);
    await refreshed(p);
    assert.deepEqual(p.failures, [], "nothing announced before the answer");
    await answer(p.resources()[0], p);
    await flush();
    assert.deepEqual(p.failures, [{ kind: "resource", name: rows, status, reason }]);
    assert.deepEqual(p.texts(), ["one", reason]);
  });
}
