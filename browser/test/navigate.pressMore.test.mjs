// Fetching ahead on press, the cases navigate.press.test.mjs leaves out: a
// press before the page list has loaded, a press of a pointer that is no
// mouse and no pen, and a press on a link marked visible whose route has a
// view.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate as settle } from "node:timers/promises";
import { paths, setup } from "./navigateHistoryFake.mjs";
import * as views from "./navigateViewFake.mjs";

/**
 * press sends the pointerdown of a primary press on the element id: a
 * mouse's unless fields say otherwise.
 */
const press = (doc, id, fields = {}) => doc.dispatchEvent({ type: "pointerdown", target: doc.getElementById(id), button: 0, pointerType: "mouse", ...fields });

test("a press before the page list has loaded fetches nothing; once it has, a press fetches ahead", async (t) => {
  const list = Promise.withResolvers();
  const { doc, requests } = await setup(t, "/a", { patterns: list.promise });
  press(doc, "to/b");
  await settle();
  assert.deepEqual(requests, [], "no list: no link is known to be followed in place");
  list.resolve(["/{}", "/{}/{}"]);
  for (let i = 0; i < 5; i++) await settle();
  press(doc, "to/b");
  await settle();
  assert.deepEqual(paths(requests), ["/b"]);
});

for (const pointerType of ["touch", "", "kinect", undefined]) {
  test(`a press of the pointer type ${JSON.stringify(pointerType)} fetches nothing`, async (t) => {
    const { doc, requests } = await setup(t);
    press(doc, "to/b", { pointerType });
    await settle();
    assert.deepEqual(requests, []);
  });
}

test("a press on a link marked visible whose route has a view, not in view yet, sends the page data request ahead: the click takes it", async (t) => {
  const s = await views.setup(t);
  s.doc.body.setAttribute("data-templstack-preload", "visible");
  s.doc.dispatchEvent({ type: "pointerdown", target: s.doc.getElementById("to/a"), button: 0, pointerType: "mouse" });
  await views.settle();
  assert.deepEqual(s.methods(), ["POST /a"]);
  s.click("to/a");
  await views.settle();
  assert.deepEqual([s.methods(), s.renders], [["POST /a"], ["browser"]]);
});
