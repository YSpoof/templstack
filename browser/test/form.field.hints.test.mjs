// A field marker whose hints member is no text of ids (form.field.test.mjs
// has the well-formed ones), or that has more than 4 members, is skipped
// as a malformed 3-member one is: the console error, and the attributes
// as the server wrote them, which no answer in place changes.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { start, captureErrors } from "./testStart.mjs";
import { h, makeDocument, withWindow } from "./fakeDom.mjs";
import { FakeFormData, SubmitEvent, json, response } from "./formFake.mjs";

const id = "ts:signin:Email";
const written = { "aria-invalid": "true", "aria-describedby": `srvHint ${id}` };
const target = (path) => [["signin", {}], path, `ts:signin:${path}`];

// The 3-member marker kinds that are malformed, then the 4th members that
// are not a string, "" or a text the hints rule refuses, then 5 members.
const markers = {
  "3 members, empty id": [["signin", {}], "Email", ""],
  "4th a number": [...target("Email"), 5],
  "4th null": [...target("Email"), null],
  "4th an object": [...target("Email"), {}],
  "4th an array": [...target("Email"), ["srvHint"]],
  "4th a boolean": [...target("Email"), true],
  "4th empty": [...target("Email"), ""],
  "5 members": [...target("Email"), "srvHint", "more"],
  "5 members, 4th empty": [...target("Email"), "", "more"],
};

// The control: the same page with a well-formed marker, whose binding
// follows the answer and takes the error's id and aria-invalid off.
const control = [...target("Email"), "srvHint"];

for (const [what, marker] of [["a well-formed 4th member", control], ...Object.entries(markers)]) {
  const bound = marker === control;
  test(`a field marker with ${what} ${bound ? "is bound" : "is skipped and leaves the server's attributes"}`, async (t) => {
    const original = globalThis.FormData;
    globalThis.FormData = FakeFormData;
    t.after(() => {
      globalThis.FormData = original;
    });
    const errors = captureErrors(t);
    const email = h("input", { name: "Email", value: "typed", "data-ts-field": JSON.stringify(marker), ...written });
    const form = h("form", { method: "post", action: "/?_form=signin", "data-ts-form": '["signin"]' }, email);
    const doc = makeDocument(h("html", {}, h("body", {}, form)));
    withWindow(doc, "http://localhost/");
    // The answer clears Email's error: a bound field would take both attributes off.
    const fetch = () => Promise.resolve(response(422, json, JSON.stringify({ errors: { Other: "x" } })));
    start(doc, {}, { fetch });
    assert.equal(errors.length, bound ? 0 : 1);
    if (!bound) assert.equal(errors[0][0], "templstack: binding data-ts-field skipped");
    form.dispatchEvent(new SubmitEvent(null));
    await settle();
    await settle();
    const want = bound ? [null, "srvHint"] : ["true", `srvHint ${id}`];
    assert.deepEqual([email.getAttribute("aria-invalid"), email.getAttribute("aria-describedby")], want);
  });
}
