// viewHead.js loads with the view navigation alone: an application of server
// navigations (pages.js names no views) never imports it, one with a view
// does, with blockNavigate.js. The module loads of this process are
// recorded by a resolve hook, as in navigate.viewServer.test.mjs.
import { test } from "node:test";
import assert from "node:assert/strict";
import { registerHooks } from "node:module";
import { settle, setup } from "./navigateViewFake.mjs";

const resolved = [];
registerHooks({
  resolve(specifier, context, next) {
    const result = next(specifier, context);
    resolved.push(new URL(result.url).pathname.split("/").at(-1));
    return result;
  },
});
const loaded = () => resolved.includes("viewHead.js");

test("without views viewHead.js does not load; with one it does", async (t) => {
  const s = await setup(t, { views: null, loaded: false });
  s.click("to/b");
  await settle();
  assert.equal(loaded(), false);
  await setup(t);
  assert.equal(loaded(), true);
});
