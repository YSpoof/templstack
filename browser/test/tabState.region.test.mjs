// The lead of a tab across navigations in place that keep the layout
// (region.js): a name the layout declares keeps it, one the page alone
// declares is given up with the page.
import { test } from "node:test";
import assert from "node:assert/strict";
import { fakeBrowser } from "./fakeTabs.mjs";
import { h } from "./fakeDom.mjs";
import { reactive } from "./testStart.mjs";
import { settle, setup, text } from "./navigateRegionFake.mjs";
import { bindPage, leader, showing, shown } from "./tabPages.mjs";

const lead = (id, name, signal) => h("p", { id }, ...reactive("e2.0", [leader(name, signal)], "false"));

test("the layout's lead stays, the page's goes with the page and is asked for again on the return", async (t) => {
  const browser = fakeBrowser();
  const tab = browser.open();
  const s = await setup(t, {
    before: (window) => Object.assign(window, { navigator: tab.window.navigator }),
    extra: (path) => ({ layout: [lead("layoutLeads", "app", 10)], region: path === "/a" ? [lead("pageLeads", "poll", "0:5"), lead("bothLead", "app", "0:6")] : [] }),
  });
  const other = bindPage(browser, [showing(leader("app", 0)), showing(leader("poll", 1))]);
  await settle();
  assert.deepEqual([text(s.doc, "layoutLeads"), text(s.doc, "pageLeads"), other.values()], ["true", "true", ["false", "false"]]);
  s.click("to/b");
  await settle();
  assert.deepEqual(s.swaps, [["/b", "page"]]);
  assert.deepEqual([text(s.doc, "layoutLeads"), other.values()], ["true", ["false", "true"]]);
  assert.equal(tab.holdsBack(), 1);
  s.click("to/a");
  await settle();
  assert.deepEqual([text(s.doc, "layoutLeads"), text(s.doc, "pageLeads"), text(s.doc, "bothLead")], ["true", "false", "true"]);
  other.tab.close();
  await settle();
  assert.equal(text(s.doc, "pageLeads"), "true");
  assert.deepEqual(shown([other]), ["false"]);
});
