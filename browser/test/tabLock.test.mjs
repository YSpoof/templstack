// The tab of the origin that leads (tabLock.js): one at a time, the next one
// after it closes, is cached or loses its lock, and every tab without locks.
import { test } from "node:test";
import assert from "node:assert/strict";
import { fakeBrowser } from "./fakeTabs.mjs";
import { settle, taskEnd } from "./taskEnd.mjs";
import { captureErrors } from "./testStart.mjs";
import { leadTab } from "../tabLock.js";

/** join opens a tab of browser that wants to lead "live" and records its changes. */
const join = (browser) => {
  const tab = browser.open();
  const changes = [];
  return { tab, changes, lead: leadTab(tab.window, "live", (leads) => changes.push(leads)) };
};
const leaders = (tabs) => tabs.map(({ lead }) => lead.leads());

/** three returns a browser and three tabs of it, the first leading. */
const three = async () => {
  const browser = fakeBrowser();
  const tabs = [join(browser), join(browser), join(browser)];
  assert.deepEqual(leaders(tabs), [false, false, false], "granted later");
  await settle();
  assert.deepEqual(leaders(tabs), [true, false, false]);
  return { browser, tabs };
};

test("one of three tabs leads, and the next takes over when it closes", async () => {
  const { tabs } = await three();
  assert.deepEqual(tabs.map(({ changes }) => changes), [[true], [], []]);
  tabs[0].tab.close();
  await settle();
  assert.deepEqual(leaders(tabs), [false, true, false]);
  assert.deepEqual(tabs[1].changes, [true]);
});

test("release gives the lead up at once, and a waiting tab its place, for good", async () => {
  const { tabs } = await three();
  tabs[1].lead.release();
  tabs[0].lead.release();
  tabs[0].lead.release();
  assert.deepEqual(tabs[0].changes, [true, false]);
  await settle();
  assert.deepEqual(leaders(tabs), [false, false, true]);
  tabs[2].lead.release();
  tabs[0].tab.pagehide();
  tabs[0].tab.pageshow();
  await settle();
  assert.deepEqual(leaders(tabs), [false, false, false], "a released tab does not ask again");
  assert.deepEqual(tabs[1].changes, []);
});

test("a tab released as its lock is granted never leads and holds nothing", async () => {
  const browser = fakeBrowser();
  const [a, b] = [join(browser), join(browser)];
  a.lead.release(); // granted already, its callback not run yet
  await settle();
  assert.deepEqual([a.changes, b.changes, a.tab.holdsBack()], [[], [true], 0]);
});

test("a cached page neither leads nor waits; shown again it asks again, at the end", async () => {
  const { tabs } = await three();
  tabs[1].tab.pagehide();
  assert.equal(tabs[1].tab.holdsBack(), 0, "its place in the queue is given up while another tab leads");
  tabs[0].tab.pagehide();
  assert.deepEqual(tabs[0].changes, [true, false], "before the page is frozen");
  await settle();
  assert.deepEqual(leaders(tabs), [false, false, true]);
  assert.deepEqual(tabs.map(({ tab }) => tab.holdsBack()), [0, 0, 1], "nothing keeps the pages from the cache");
  tabs[0].tab.pageshow();
  await settle();
  assert.deepEqual(leaders(tabs), [false, false, true]);
  tabs[2].tab.close();
  await settle();
  assert.deepEqual(leaders(tabs), [true, false, false]);
  assert.deepEqual(tabs[0].changes, [true, false, true]);
  tabs[0].tab.pageshow(false);
  assert.equal(tabs[0].tab.holdsBack(), 1, "a plain show asks nothing");
});

test("a waiting tab cached and shown again at once waits once, and leads when its turn comes", async () => {
  const { tabs } = await three();
  tabs[1].tab.pagehide();
  tabs[1].tab.pageshow();
  await settle();
  assert.deepEqual(leaders(tabs), [true, false, false]);
  assert.deepEqual([tabs[1].tab.holdsBack(), tabs[1].changes], [1, []]);
  // The leader closes in the same task: the new request is granted before
  // the old one's rejection is heard, which must not end the new lead.
  tabs[2].tab.pagehide();
  tabs[1].tab.pagehide();
  tabs[1].tab.pageshow();
  tabs[2].tab.pageshow();
  tabs[0].tab.close();
  await settle();
  assert.deepEqual(leaders(tabs), [false, true, false]);
  assert.deepEqual(tabs[1].changes, [true]);
});

test("a tab cached and shown again as its lock is granted does not lead by the old request", async () => {
  const browser = fakeBrowser();
  const tabs = [join(browser), join(browser)];
  tabs[0].tab.pagehide(); // granted already, its callback not run yet
  tabs[0].tab.pageshow();
  await settle();
  assert.deepEqual(leaders(tabs), [false, true]);
  assert.deepEqual(tabs[0].changes, []);
});

test("release inside onChange ends the lead, or after a theft the asking", async () => {
  for (const at of [true, false]) {
    const browser = fakeBrowser();
    const tab = browser.open();
    const changes = [];
    const lead = leadTab(tab.window, "live", (leads) => {
      changes.push(leads);
      if (leads === at) lead.release();
    });
    const next = join(browser);
    await settle();
    if (!at) browser.steal("templstack:live")();
    await settle();
    assert.deepEqual(changes, [true, false], `released at ${at}`);
    assert.deepEqual([lead.leads(), tab.holdsBack()], [false, 0], "no request is left");
    assert.equal(next.lead.leads(), true);
  }
});

test("a stolen lock ends the lead; the next tab takes over, and the robbed one waits behind", async (t) => {
  const errors = captureErrors(t);
  const { browser, tabs } = await three();
  const giveBack = browser.steal("templstack:live");
  await settle();
  assert.deepEqual(leaders(tabs), [false, false, false]);
  assert.deepEqual(tabs[0].changes, [true, false]);
  giveBack();
  await settle();
  assert.deepEqual(leaders(tabs), [false, true, false]);
  tabs[1].tab.close();
  tabs[2].tab.close();
  await settle();
  assert.deepEqual(leaders(tabs), [true, false, false]);
  assert.deepEqual(errors, []);
});

test("a lock stolen as it is granted, before its callback ran, is a theft, not a browser without locks", async (t) => {
  const errors = captureErrors(t);
  const browser = fakeBrowser({ dev: true });
  const a = join(browser);
  const giveBack = browser.steal("templstack:live");
  await settle();
  assert.equal(a.lead.leads(), false);
  assert.deepEqual(a.changes, [], "the late callback leads nothing");
  giveBack();
  await settle();
  assert.deepEqual([a.changes, a.tab.holdsBack()], [[true], 1], "it asked again");
  assert.deepEqual(errors, []);
});

test("the fake refuses a lock option it does not model", () => {
  const { window } = fakeBrowser().open();
  for (const options of [{ ifAvailable: true }, { mode: "shared" }, { steal: true }]) assert.throws(() => window.navigator.locks.request("live", options, () => {}), /does not model/);
});

test("an onChange that throws is reported and keeps the lead", async (t) => {
  const errors = captureErrors(t);
  const { window } = fakeBrowser().open();
  const lead = leadTab(window, "live", () => {
    throw new Error("broken");
  });
  await settle();
  assert.equal(lead.leads(), true);
  assert.equal(errors.length, 1);
});

for (const locks of ["absent", "refused"]) {
  test(`locks ${locks}: every tab leads, said once in development and never outside it`, async (t) => {
    const errors = captureErrors(t);
    const use = async (browser) => {
      const tabs = [join(browser), join(browser)];
      assert.deepEqual(leaders(tabs), [false, false], "told later, as a lock is granted");
      await settle();
      assert.deepEqual(leaders(tabs), [true, true]);
      const [{ tab, changes, lead }] = tabs;
      tab.pagehide();
      assert.deepEqual(changes, [true, false], "a cached page does not lead");
      tab.pageshow();
      await settle();
      assert.deepEqual(changes, [true, false, true]);
      lead.release();
      assert.deepEqual(leaders(tabs), [false, true]);
    };
    await use(fakeBrowser({ locks }));
    assert.deepEqual(errors, []);
    await use(fakeBrowser({ locks, dev: true }));
    const said = {
      absent: ["templstack: tabs: navigator.locks is not available here (it needs HTTPS or localhost): every tab leads"],
      refused: ["templstack: tabs: the browser refused a lock (a sandboxed frame has none): every tab leads", "SecurityError"],
    }[locks];
    assert.deepEqual(errors.map(([what, ...error]) => [what, ...error.map((e) => e.name)]), [said, said], "once in each of the two tabs, with the cause");
  });
}

for (const locks of ["absent", "refused"]) {
  test(`locks ${locks}: the lead is told once, in a later task`, async () => {
    const next = taskEnd(); // the task after this one: its timer runs before leadTab's
    const { changes, lead } = join(fakeBrowser({ locks }));
    assert.deepEqual([lead.leads(), changes], [false, []], "as leadTab returns");
    await next;
    assert.deepEqual([lead.leads(), changes], [false, []], "no microtask tells it");
    await settle();
    assert.deepEqual([lead.leads(), changes], [true, [true]]);
  });

  test(`locks ${locks}: a tab released or hidden before it is told never leads`, async () => {
    const ends = { release: ({ lead }) => lead.release(), pagehide: ({ tab }) => tab.pagehide(), close: ({ tab }) => tab.close() };
    for (const [name, end] of Object.entries(ends)) {
      for (const refusalHeard of [false, true]) {
        const next = taskEnd();
        const joined = join(fakeBrowser({ locks }));
        if (refusalHeard) await next;
        end(joined);
        await settle();
        assert.deepEqual([joined.lead.leads(), joined.changes], [false, []], `${name}, ${refusalHeard}`);
      }
    }
  });

  test(`locks ${locks}: a tab cached and shown again before it is told is told once`, async () => {
    const { tab, changes } = join(fakeBrowser({ locks }));
    tab.pagehide();
    tab.pageshow();
    await settle();
    assert.deepEqual(changes, [true]);
  });
}
