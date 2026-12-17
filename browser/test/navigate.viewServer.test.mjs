// An application of server navigations (ui.ServerNavigation: pages.js names
// no views) loads nothing of the view navigation: neither its modules
// (navigateView.js, blockNavigate.js) nor a view module, and every
// navigation is today's GET. The module loads of this process are recorded
// by a resolve hook, so the test sees an import the runtime made.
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
const viewModules = () => resolved.filter((name) => name === "navigateView.js" || name === "blockNavigate.js");

test("without views, or with none named, nothing of the view navigation loads and navigations send GETs", async (t) => {
  for (const views of [null, {}]) {
    const s = await setup(t, { views, loaded: false });
    s.click("to/b");
    await settle();
    s.click("to/a");
    await settle();
    assert.deepEqual([s.methods(), s.renders, s.imports], [["GET /b", "GET /a"], ["server", "server"], []]);
  }
  assert.deepEqual(viewModules(), []);
});

test("with a view named, the view navigation loads (the hook sees it)", async (t) => {
  await setup(t);
  assert.deepEqual(viewModules(), ["navigateView.js", "blockNavigate.js"]);
});
