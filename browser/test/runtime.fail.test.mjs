// Calls and shard renders answered with a status the application chose
// (cx.Fail, ui.Fail), as browser/testdata/protocol.json gives the answers.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { setImmediate as settle } from "node:timers/promises";
import { captureErrors, reactive, start } from "./testStart.mjs";
import { serverUrl } from "../procedure.js";
import { comment, fakeFetch, h, makeDocument, on } from "./fakeDom.mjs";

const { failures } = JSON.parse(readFileSync(new URL("../testdata/protocol.json", import.meta.url), "utf8"));
// answerOf is the fakeFetch answer of the shared table's row for request,
// with status when given; a null header is left out.
const answerOf = (request, status) => {
  const row = failures.find((r) => r.request === request);
  return [status ?? row.status, row.type, row.body, "", row.headers];
};

// The translated form of `remove.Call(7); done.Set(true)`, and texts of
// remove's pending and failed state.
const table = {
  f: [
    [(remove, done) => async () => { await remove.call(7n); done.set(true); }, "ps"],
    [(remove) => (remove.pending() ? "busy" : "idle"), "p"],
    [(remove) => remove.failed(), "p"],
    [(query) => query.get(), "s"],
    [(search) => search.failed(), "h"],
  ],
};

// Scenario "Forbidden call", and a 401.
test("a call answered with a chosen status stops the handler and sets failed", async (t) => {
  for (const status of [403, 401]) {
    const errors = captureErrors(t);
    const { fetch, requests } = fakeFetch(() => answerOf("procedure", status));
    const button = h("button", { ...on("click", "f.0", ["posts.remove", [0, "b", false]]) });
    const doc = makeDocument(button, reactive("f.1", ["posts.remove"], "idle"), "|", reactive("f.2", ["posts.remove"], ""));
    const { signals } = start(doc, table, { fetch });
    button.dispatch("click");
    await settle();
    assert.equal(requests[0].url, serverUrl("/_templstack/call/posts.remove"));
    assert.equal(signals.get("0").get(), false, "the statement after the call did not run");
    assert.equal(doc.textContent, `idle|status ${status}`, "not pending, failed with the status and no text of the server's");
    assert.equal(errors.length, 1);
    assert.equal(errors[0][0], "templstack: handler f.0 failed");
    assert.match(errors[0][1].message, new RegExp(`procedure posts\\.remove failed: status ${status}$`));
  }
});

// Scenario "Session ended", the browser side: the content stays and the
// failure is reported once.
test("a shard answered with a chosen status keeps its content", async (t) => {
  for (const status of [401, 403]) {
    const errors = captureErrors(t);
    const { fetch, requests } = fakeFetch(() => answerOf("shard", status));
    const doc = makeDocument(
      h("p", {}, reactive("f.3", [[0, "t", ""]], "")),
      h("p", { id: "failed" }, reactive("f.4", ["search"], "")),
      comment(`ts# search 1 ${JSON.stringify([[0, "t", ""]])}`),
      h("li", { class: "result" }, "none"),
      comment("/ts#"),
    );
    const { signals } = start(doc, table, { fetch });
    signals.get("0").set("go");
    await settle();
    assert.equal(requests[0].url, serverUrl("/_templstack/shard/search"));
    assert.deepEqual(doc.childNodes.filter((n) => n.nodeType === 1 && n.getAttribute("class") === "result").map((n) => n.textContent), ["none"]);
    assert.deepEqual(errors.map(([message, error]) => [message, error.message]), [["templstack: shard search failed", `status ${status}`]]);
    assert.equal(doc.getElementById("failed").textContent, `status ${status}`, "Failed() of the shard");
  }
});
