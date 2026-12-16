// A page rendered for a failed document submission, with the runtime
// running: the form's state starts from the errors the server rendered,
// whatever binds first (the <form> marker comes before every capture in
// the walk), so an edit clears the rendered error and the aria attributes
// of Field as after a 422 in place.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { reactive, start } from "./testStart.mjs";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";
import "./fakeDomExtra.mjs";
import { EditEvent } from "./formFake.mjs";
import { pageTable } from "./markerFake.mjs";

const table = { c: [[(f) => f.error("Email"), ["F"]]] };

const aria = (el) => [el.getAttribute("aria-invalid"), el.getAttribute("aria-describedby")];

test("an edit clears an error the server rendered", async () => {
  const p = pageTable();
  const f = p.form("signin", { Email: "is no address" });
  const email = h("input", {
    name: "Email",
    value: "ann",
    "aria-invalid": "true",
    "aria-describedby": "ts:signin:Email",
    "data-ts-field": JSON.stringify([f, "Email", "ts:signin:Email"]),
  });
  const shown = h("span", {}, ...reactive("c.0", [f], "is no address"));
  const form = h("form", { method: "post", "data-ts-form": '["signin"]' }, email, shown);
  const doc = makeDocument(h("html", {}, h("body", {}, form, p.comment())));
  withWindow(doc, "http://localhost/?_form=signin");
  start(doc, table);
  assert.equal(shown.textContent, "is no address");
  assert.deepEqual(aria(email), ["true", "ts:signin:Email"]);
  form.dispatchEvent(new EditEvent("input", email));
  await settle();
  assert.equal(shown.textContent, "");
  assert.deepEqual(aria(email), [null, null]);
});
