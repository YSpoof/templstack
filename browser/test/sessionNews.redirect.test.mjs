// What another tab's session change makes a tab ask never navigates it: a
// guard that answers an anonymous request with a redirect to the login page
// leaves the tab nobody touched as it is, until its visitor acts. Which asks
// do navigate it: sessionNews.follow.test.mjs.
import { test } from "node:test";
import assert from "node:assert/strict";
import * as $ from "../expr.js";
import { serverAnswered } from "../stale.js";
import { comment, h } from "./fakeDom.mjs";
import { fakeBrowser } from "./fakeTabs.mjs";
import { connId, flush, line, opened, shard, tick, withClock } from "./liveFake.mjs";
import { button, item, page0, respond, table, text } from "./resourceFake.mjs";
import { answer, listen, open, serve } from "./sessionNewsFake.mjs";
import { captureErrors, releaseEach } from "./testStart.mjs";

releaseEach();

const toLogin = [204, "", "", "", { "X-Templstack-Redirect": "/login" }];

// navigations records where the tabs were asked to go.
const navigations = (t) => {
  const went = [];
  $.navigateWith({ go: async (to) => went.push(to), back: () => {} });
  t.after(() => $.navigateWith(null));
  return went;
};

// states is what the page reads of the shard's Pending() and Failed().
const states = { c: [...table.c, [(s) => `${s.pending()}|${s.failed()}`, ["h"]]] };
const stats = () => shard("tool.stats", "1", ["live=7"], [[5, "i", "0"]], h("p", {}, "stats"));
const withState = () => [...stats(), text(`c.${table.c.length}`, ["tool.stats"], "false|")];
const shown = (page) => page.doc.querySelectorAll("p").map((p) => p.textContent);

// tab opens a live page as open does, beside another tab, where signOut has
// the visitor sign out.
const tab = async (options) => {
  const browser = fakeBrowser();
  const other = await open(browser, { nodes: [h("p", {}, "x")] });
  const page = await open(browser, options);
  const signOut = async () => {
    serverAnswered(other.view, answer());
    await flush();
  };
  return Object.assign(page, { signOut });
};

// The answers of a guard, or of a full server, to a live connection.
const refusals = {
  "a status that is final": (request) => request.respond(403, "text/plain"),
  "no name kept": (request) => opened(request, []),
  "a full server": (request) => request.respond(503, "text/plain"),
};

test("a live shard asked again for another tab's sign-out does not take the page to the login", async (t) => {
  withClock(t);
  const went = navigations(t);
  const errors = captureErrors(t);
  for (const [name, refuse] of Object.entries(refusals)) {
    const page = await tab({ nodes: withState(), table: states, answer: () => toLogin });
    await opened(page.live[0], ["tool.stats"]);
    const failures = [];
    page.doc.addEventListener("templstack:error", (e) => failures.push(e.detail));
    await page.signOut();
    await refuse(page.live[1]);
    await flush();
    assert.deepEqual(page.asked(), ["tool.stats"], name);
    assert.deepEqual([went, shown(page), failures], [[], ["stats", "false|"], []], name);
    // The visitor's own act asks, and is taken there.
    page.owner.signals.get("5").set(1n);
    await flush();
    await tick(0);
    assert.deepEqual([page.asked().length, went], [2, ["/login"]], name);
    went.length = 0;
  }
  assert.deepEqual(errors.filter(([message]) => !String(message).includes("the live connection was refused")), [], "nothing else said");
});

const rows = "queue.rows";
const data = { r: [[rows, ["1"], "t", "one"]], l: [[rows, 5]] };
const reads = () => [text("c.0", [[rows, "live"], page0("1")], "one"), button("c.13", [page0("1")]), button("c.4", [[rows, "live"], page0("1")]), comment(`ts= ${JSON.stringify(data)}`)];
const press = async (page, i) => {
  page.doc.documentElement.querySelectorAll("button")[i].dispatch("click");
  await flush();
  await tick(0);
};
const openResources = async (request) => {
  request.respond(200);
  request.send(line(["open", [], [], 30_000, connId, [rows]]));
  await flush();
};

test("a live resource asked again for another tab's sign-out does not take the page to the login", async (t) => {
  withClock(t);
  const went = navigations(t);
  const errors = captureErrors(t);
  const page = await tab({ nodes: reads(), table, answer: () => toLogin });
  await openResources(page.live[0]);
  await page.signOut();
  page.live[1].respond(403, "text/plain");
  await flush();
  assert.deepEqual([page.asked(), went, shown(page)], [[rows], [], ["one"]]);
  assert.equal(errors.length, 1, "the connection's refusal");
  await press(page, 0); // page 2
  assert.deepEqual([page.asked(), went, shown(page)], [[rows, rows], ["/login"], ["one"]]);
});

test("a handler that waits for what news asked is the visitor's own: the redirect is followed", async (t) => {
  withClock(t);
  const went = navigations(t);
  const page = await tab({ nodes: reads(), table, answer: () => undefined });
  await openResources(page.live[0]);
  await page.signOut();
  page.live[1].respond(403, "text/plain");
  await flush();
  await press(page, 1);
  assert.equal(page.requests.length, 1, "one request for both");
  page.requests[0].respond(...toLogin);
  await flush();
  assert.deepEqual(went, ["/login"]);
});

test("a request by news that a frame of the server's own shares follows the redirect", async (t) => {
  withClock(t);
  const went = navigations(t);
  const page = await tab({ nodes: [stats()], answer: () => toLogin });
  await opened(page.live[0], ["tool.stats"]);
  await page.signOut();
  page.live[1].respond(200);
  page.live[1].send(line(["open", ["tool.stats"], [], 30_000, connId]) + line(["refresh", "tool.stats", 8]) + line(["refresh", "tool.stats", 9]));
  await flush();
  assert.deepEqual([page.asked(), went], [["tool.stats"], ["/login"]]);
});

// The parts an answer to what news asked brings to the page.
test("nothing in a re-asked shard's answer takes the page to the login", async (t) => {
  withClock(t);
  const went = navigations(t);
  const outer = (...content) => shard("tool.outer", "1", ["live=4"], [], h("p", {}, "outer"), ...content);
  const inner = (gen) => shard("tool.inner", "1.1", [`live=${gen}`], [], h("p", {}, "inner"));
  const late = (word) => () => shard("tool.late", "1.2", [word], [], h("p", {}, "wait"));
  const cases = [
    ["a deferred shard", "tool.late", outer(), late("defer")],
    ["a lazy shard", "tool.late", outer(), late("lazy")],
    ["a live shard of another generation", "tool.inner", outer(...inner(7)), () => inner(99)],
    ["a resource read first", "stats.at", outer(), () => text("c.20", ["stats.at", "1"], "")],
    ["a live resource of another generation", rows, [...outer(), ...reads()], () => comment(`ts= ${JSON.stringify({ r: data.r, l: [[rows, 99]] })}`)],
  ];
  for (const [name, asks, nodes, content] of cases) {
    const page = await tab({ nodes, table, answer: (r) => (String(r.url).endsWith("tool.outer") ? [200, "text/html", "<outer>"] : toLogin) });
    page.doc.fragments.set("<outer>", () => [h("p", {}, "new"), ...[content()].flat()]);
    page.gens = { "tool.outer": 4, "tool.inner": 7, [rows]: 5 };
    await serve([page], 1_000);
    await page.signOut();
    await serve([page], 5_000);
    assert.ok(page.asked().includes("tool.outer") && page.asked().includes(asks), `${name}: ${page.asked()}`);
    assert.deepEqual(went, [], name);
    assert.equal(shown(page)[0], "new", name);
  }
});

test("development mode says once per part that a redirect was not followed", async (t) => {
  withClock(t);
  const went = navigations(t);
  const errors = captureErrors(t);
  const said = () => errors.map(([message]) => String(message)).filter((message) => message.includes("/login"));
  for (const dev of [true, false]) {
    errors.length = 0;
    const page = await tab({ nodes: [stats(), ...reads()], table, dev, answer: () => toLogin });
    await serve([page], 1_000);
    for (let i = 0; i < 3; i++) {
      await page.signOut();
      await serve([page], 10_000);
    }
    assert.deepEqual([page.asked().length, went], [6, []], "each asked three times");
    assert.deepEqual(said().map((message) => message.slice(0, message.indexOf(":", 13))).sort(), dev ? [`templstack: resource ${rows}`, "templstack: shard tool.stats"] : [], `dev ${dev}`);
  }
});

test("a live resource whose redirect was not followed lands the next answer", async (t) => {
  withClock(t);
  const went = navigations(t);
  const page = await tab({ nodes: reads(), table, answer: () => undefined });
  await openResources(page.live[0]);
  await page.signOut();
  await openResources(page.live[1]);
  page.live[1].send(line(["resource", rows, 5]));
  await flush();
  page.requests[0].respond(...toLogin);
  await flush();
  page.live[1].send(line(["resource", rows, 6]));
  await flush();
  respond(page.requests[1], item("two"));
  await flush();
  assert.deepEqual([went, shown(page)], [[], ["two"]]);
});

// The server ends the connections of the session signed out, and an outer
// guard answers the new one with its redirect, no refusal the page knows: it
// counts as a loss, whose first failure has every part ask. The news comes
// after it, before it, or never (a sign-out that lands on another site): the
// loss alone has them ask, as before the tabs told each other.
test("parts that ask because the live connection was not made again take the page to the login", async (t) => {
  withClock(t);
  const went = navigations(t);
  const kicked = async (page) => {
    page.live[0].send(line(["reconnect"]));
    await flush();
  };
  const failed = async (page) => {
    page.live.at(-1).respond(...toLogin);
    await flush();
  };
  const orders = {
    "the news first": async (page) => (await kicked(page), await page.signOut(), await failed(page)),
    "the news last": async (page) => (await kicked(page), await failed(page), await page.signOut()),
    "no news": async (page) => (await kicked(page), await failed(page)),
  };
  for (const [name, order] of Object.entries(orders)) {
    const page = await tab({ nodes: [stats(), ...reads()], table, answer: () => toLogin });
    page.live[0].respond(200);
    page.live[0].send(line(["open", ["tool.stats"], [], 30_000, connId, [rows]]));
    await flush();
    await order(page);
    assert.deepEqual([page.asked(), went.splice(0), shown(page)], [[rows, "tool.stats"], ["/login", "/login"], ["stats", "one"]], name);
  }
});

// A part that failed asks again as a new connection opens, or as the browser
// is online again.
test("the ask at a new connection's open, or back online, is followed, and tells of a session change", async (t) => {
  withClock(t);
  const went = navigations(t);
  const changed = [204, "", "", "", { "X-Templstack-Redirect": "/login", "X-Templstack-Live": "reconnect" }];
  const recoveries = {
    open: async (page) => {
      page.live[0].send(line(["reconnect"]));
      await flush();
      await opened(page.live[1], ["tool.stats"]);
    },
    online: (page) => page.view.dispatchEvent({ type: "online" }),
  };
  for (const [name, recover] of Object.entries(recoveries)) {
    const browser = fakeBrowser();
    const sent = listen(browser);
    let n = 0;
    const page = await open(browser, { nodes: [stats()], answer: () => (n++ === 0 ? [503, "text/plain", "down"] : changed) });
    await opened(page.live[0], ["tool.stats"]);
    page.live[0].send(line(["refresh", "tool.stats", 8]));
    await flush();
    sent.length = 0;
    await recover(page);
    await flush();
    assert.deepEqual([page.asked().length, went.splice(0), sent.length], [2, ["/login"], 1], name);
  }
});

// Effects that call, attach or change a guarded shard's argument when the
// public resource they read has another value: c.0 of table reads it.
const effects = {
  c: [
    ...table.c,
    [(p) => async () => { await p.call(); }, ["p"]],
    [(s) => async () => { await s.each(() => {}); }, ["p"]],
    [(arg) => () => { arg.set(1n); }, ["si"]],
    [(q) => () => { q.refresh(); }, ["q"]],
    [(q) => async (e$, run$) => { await q.fetch(run$, "9"); }, ["q"]],
    [(s) => () => { s.refresh(); }, ["h"]],
  ],
};
const guarded = (...words) => shard("tool.guarded", "2", words, [[5, "i", "0"]], h("p", {}, "guarded"));

test("what is asked for while such an answer is put in place is not followed either", async (t) => {
  withClock(t);
  captureErrors(t);
  const went = navigations(t);
  const cases = [
    ["a procedure call", "app.save", 0, ["app.save"], []],
    ["a stream", "app.feed", 1, ["app.feed"], []],
    ["a restarting stream", "app.feed", 1, [["app.feed", "latest", "restart"]], []],
    ["a shard's argument", "tool.guarded", 2, [[5, "i", "0"]], guarded()],
    ["a debounced shard's argument", "tool.guarded", 2, [[5, "i", "0"]], guarded("debounce=200")],
    ["a resource's refresh", "stats.at", 3, ["stats.at"], [text("c.20", ["stats.at", "1"], "")]],
    ["a resource's fetch", "stats.at", 4, ["stats.at"], []],
    ["a shard's refresh", "tool.guarded", 5, ["tool.guarded"], guarded()],
  ];
  // Each cause, what it has the resource ask for, and whether it leads.
  const causes = {
    news: [(page) => page.signOut(), []],
    "the connection's recovery": [async (page) => {
      page.live[0].send(line(["resource", rows, 6]));
      await flush();
      page.live[0].send(line(["reconnect"]));
      await flush();
    }, ["/login"]],
    "a frame": [(page) => page.live[0].send(line(["resource", rows, 7])), ["/login"]],
  };
  for (const [name, asks, i, payload, nodes] of cases) {
    for (const [cause, [happen, want]] of Object.entries(causes)) {
      let n = 0;
      const down = cause === "the connection's recovery";
      const answers = (r) => {
        if (!String(r.url).endsWith(rows)) return toLogin;
        return down && n++ === 0 ? [503, "text/plain", "down"] : [200, "application/json", '[["t","two"]]'];
      };
      const effect = comment(`ts! c.0 c.${table.c.length + i} ${JSON.stringify([[[rows, "live"], page0("1")], payload])}`);
      const page = await tab({ nodes: [...nodes, effect, ...reads()], table: effects, answer: answers });
      page.gens = { [rows]: 5 };
      await serve([page], 500);
      went.length = 0; // the page's own first read
      const before = page.requests.length;
      await happen(page);
      await serve([page], 2_000);
      const asked = page.requests.slice(before).map((r) => new URL(r.url).pathname.split("/").at(-1));
      assert.ok(asked.includes(asks), `${name} after ${cause}: ${asked}`);
      const unled = page.requests.slice(before).filter((r) => String(r.url).endsWith(asks)).map((r) => r.init.unled === true);
      assert.ok(unled.every((on) => on === (want.length === 0)), `${name} after ${cause}: its answer's change is news' own`);
      assert.deepEqual(went, want, `${name} after ${cause}`);
      went.length = 0;
      page.owner.dispose();
    }
  }
});

test("a visitor's change that joins a debounced ask makes it the visitor's", async (t) => {
  withClock(t);
  const went = navigations(t);
  const effect = comment(`ts! c.0 c.${table.c.length + 2} ${JSON.stringify([[[rows, "live"], page0("1")], [[5, "i", "0"]]])}`);
  const answers = (r) => (String(r.url).endsWith(rows) ? [200, "application/json", '[["t","two"]]'] : toLogin);
  const page = await tab({ nodes: [...guarded("debounce=500"), effect, ...reads()], table: effects, answer: answers });
  page.gens = { [rows]: 5 };
  await serve([page], 500);
  await page.signOut();
  await serve([page], 250);
  page.owner.signals.get("5").set(2n);
  await serve([page], 1_000);
  assert.deepEqual([page.asked(), went], [[rows, "tool.guarded"], ["/login"]]);
});

// The mutation an Effect makes then refreshes a guarded shard, which rode in
// it (the answer carries no entry) or not.
test("the shard that such a call refreshes does not take the page to the login", async (t) => {
  withClock(t);
  const went = navigations(t);
  for (const [cause, want] of [["news", []], ["a frame", ["/login"]]]) {
    for (const payload of [["app.save"], [["app.save", "overlap", ["tool.guarded"]]]]) {
      const answers = (r) => {
        if (String(r.url).endsWith(rows)) return [200, "application/json", '[["t","two"]]'];
        return String(r.url).endsWith("app.save") ? [200, "application/json", '["t",""]', "", { "X-Templstack-Refresh": "tool.guarded" }] : toLogin;
      };
      const effect = comment(`ts! c.0 c.${table.c.length} ${JSON.stringify([[[rows, "live"], page0("1")], payload])}`);
      const page = await tab({ nodes: [...guarded(), effect, ...reads()], table: effects, answer: answers });
      page.gens = { [rows]: 5 };
      await serve([page], 500);
      if (cause === "news") await page.signOut();
      else page.live[0].send(line(["resource", rows, 7]));
      await serve([page], 2_000);
      assert.deepEqual([page.asked(), went], [["app.save", rows, "tool.guarded"], want], `${cause} ${payload}`);
      went.length = 0;
    }
  }
});
