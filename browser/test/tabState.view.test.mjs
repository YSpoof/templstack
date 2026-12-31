// The signals the tabs share in a page the browser renders (viewTabs.mjs):
// the view renders their initial values, as the server does; the bind reads
// what the window holds and follows the tabs after it.
import { test } from "node:test";
import assert from "node:assert/strict";
import { fakeBrowser } from "./fakeTabs.mjs";
import { captureErrors } from "./testStart.mjs";
import { settle, setup, table, text } from "./navigateViewFake.mjs";
import { bindPage, broadcast, leader, showing, shown } from "./tabPages.mjs";
import * as viewTabs from "./viewTabs.mjs";

const seen = [];
table.e23 = [
  [(theme) => (seen.push(theme.get()), theme.get()), ["st"]], // e23.0: the theme, each value noted
  [(leads) => (seen.push(leads.get()), String(leads.get())), ["sb"]], // e23.1: whether the tab leads
  [(theme) => () => theme.set("dark"), ["st"]], // e23.2: set the theme
  [(leads) => () => leads.set(false), ["sb"]], // e23.3: a write that is refused
];

test("a view renders the initial values, then follows the other tabs and the lock", async (t) => {
  const errors = captureErrors(t);
  const browser = fakeBrowser();
  const other = bindPage(browser, [showing(broadcast()), showing(leader("poll", 1))]);
  await settle();
  const s = await setup(t, { module: viewTabs });
  // The view's window is a further tab of the browser.
  const { navigator, BroadcastChannel } = browser.open().window;
  Object.assign(s.window, { navigator, BroadcastChannel });
  const texts = () => [text(s.doc, "viewTheme"), text(s.doc, "viewLeads")];
  const press = async (id) => {
    s.doc.getElementById(id).dispatch("click");
    await settle();
  };
  other.stored(0).set("dim");
  await settle();
  seen.length = 0;
  s.click("to/a");
  await settle();
  assert.deepEqual(s.renders, ["browser"]);
  assert.deepEqual(seen.slice(0, 2), ["light", false], "the view's render, as the server's");
  assert.deepEqual(texts(), ["dim", "false"]);
  await press("viewDark");
  assert.deepEqual([texts(), shown([other])], [["dark", "false"], ["dark"]]);
  other.stored(0).set("last");
  await settle();
  other.tab.close();
  await settle();
  assert.deepEqual(texts(), ["last", "true"]);
  await press("viewLead");
  assert.deepEqual(texts(), ["last", "true"]);
  assert.deepEqual(errors, [['templstack: the leader signal "poll" is read-only']]);
});

test("the leader signal of a view reads false once its page is replaced", async (t) => {
  const browser = fakeBrowser();
  const tab = browser.open();
  const s = await setup(t, { module: viewTabs });
  Object.assign(s.window, { navigator: tab.window.navigator });
  s.click("to/a");
  await settle();
  assert.deepEqual([s.renders, text(s.doc, "viewLeads")], [["browser"], "true"]);
  const own = s.current.owner.signals.get('"0:1"');
  assert.equal(own.get(), true);
  s.click("to/c");
  await settle();
  assert.equal(s.doc.getElementById("viewLeads"), null);
  assert.equal(tab.holdsBack(), 0, "the lead is given up");
  assert.equal(own.get(), false, "for code of the page before that still runs");
});

for (const locks of ["works", "absent"]) {
  test(`locks ${locks}: a view renders and binds with false, and shows the lead after`, async (t) => {
    const s = await setup(t, { module: viewTabs });
    Object.assign(s.window, { navigator: fakeBrowser({ locks }).open().window.navigator });
    seen.length = 0;
    s.click("to/a");
    await settle();
    await settle();
    assert.deepEqual([s.renders, text(s.doc, "viewLeads")], [["browser"], "true"]);
    assert.deepEqual(seen.filter((value) => typeof value === "boolean"), [false, false, true], "the render, the bind, the lead");
  });
}
