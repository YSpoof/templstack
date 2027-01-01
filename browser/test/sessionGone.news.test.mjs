// The "session gone" signal after another tab's news of a session change
// (sessionGone.js sessionTold): a tab nobody touched never navigates because
// another tab signed out; what it learns then only marks the page.
import { test } from "node:test";
import assert from "node:assert/strict";
import { sessionBack } from "../sessionGone.js";
import { serverAnswered } from "../stale.js";
import { h, on } from "./fakeDom.mjs";
import { offline } from "./fakeNet.mjs";
import { fakeBrowser } from "./fakeTabs.mjs";
import { name, part } from "./followFake.mjs";
import { flush, line, nextWait, opened, setVisibility, shard, tick, withClock } from "./liveFake.mjs";
import { gone, goneRefresh, refused, seen, signalled, start } from "./sessionGoneFake.mjs";
import { ann, answer, bob, deliver, news, open } from "./sessionNewsFake.mjs";
import { releaseEach } from "./testStart.mjs";

releaseEach();

const fresh = [200, "text/html", "<p>new</p>"];

const act = (page, type = "pointerdown", isTrusted = true) => page.view.dispatchEvent({ type, isTrusted });
// the ways a connection is made again later, each to an attempt not answered yet
const later = {
  "hidden and shown": async (page) => {
    await setVisibility(page, "hidden");
    await setVisibility(page, "visible");
  },
  "a loss": (page) => page.restart(),
  "the server's own reconnect": (page) => page.send("reconnect"),
};

test("another tab signs out: the server's reconnect frame, before or after the news, refreshes nothing", async (t) => {
  for (const when of ["during", "after", "never"]) {
    const page = await start(t);
    await page.send("reconnect");
    assert.equal(page.live.length, 2, "at once");
    if (when === "during") await page.news();
    await page.answerLive([name], goneRefresh);
    if (when === "after") {
      await page.news();
      await page.answerLive([name], goneRefresh);
    }
    assert.deepEqual(seen(page), ["gone", 0], `news ${when}`);
    await page.restart();
    await page.answerLive([], goneRefresh);
    assert.deepEqual(seen(page), ["gone", 0], `news ${when}, then a loss`);
  }
});

test("news heard while the page was hidden, or its connection lost: the attempt after it refreshes nothing", async (t) => {
  const ways = {
    hidden: [(page) => setVisibility(page, "hidden"), (page) => setVisibility(page, "visible")],
    lost: [(page) => page.lose(), (page) => page.again()],
  };
  for (const [way, [away, back]] of Object.entries(ways)) {
    const page = await start(t);
    await away(page);
    await page.news();
    await back(page);
    await page.answerLive([], goneRefresh);
    assert.deepEqual(seen(page), ["gone", 0], way);
  }
});

test("an open that kept a public shard after the news: a later attempt refreshes nothing", async (t) => {
  for (const [way, again] of Object.entries(later)) {
    const page = await start(t, { first: [null] });
    await page.news();
    await page.answerLive([name]);
    assert.equal(page.mark(), null, "a shard kept clears it");
    page.live.at(-1).send(line(["ping"]));
    await again(page);
    await page.answerLive([name], goneRefresh);
    assert.deepEqual([page.live.length, ...seen(page)], [3, "gone", 0], way);
  }
});

test("news, then a failed attempt: what the parts ask refreshes nothing until the visitor acts", async (t) => {
  const page = await start(t, { first: [refused(goneRefresh), refused(goneRefresh), refused(goneRefresh)] });
  await page.lose();
  await page.news();
  await page.again();
  await page.fail();
  assert.deepEqual([page.requests.length, ...seen(page)], [1, "gone", 0]);
  await page.again();
  await page.answerLive([name]);
  act(page, "pointerdown", false);
  await page.frame(8);
  assert.deepEqual([page.requests.length, ...seen(page)], [2, "gone", 0], "a script's event is no act");
  act(page);
  await page.frame(9);
  assert.deepEqual([page.requests.length, ...seen(page)], [3, "gone", 1]);
});

test("the server's reconnect frame holds what the parts ask at once: before its connect is answered, or when it fails", async (t) => {
  const asked = (page) => serverAnswered(page.view, { status: 401, url: "https://site.test/x", headers: new Headers(goneRefresh) }, false, false, false, "part");
  for (const fails of [false, true]) {
    const page = await start(t);
    await page.send("reconnect");
    if (fails) await page.fail();
    asked(page);
    await flush();
    assert.deepEqual(seen(page), ["gone", 0], `fails ${fails}`);
    act(page);
    asked(page);
    await flush();
    assert.deepEqual(seen(page), ["gone", 1], `fails ${fails}, then an act`);
  }
});

test("news drops a refresh that waits for the page to be shown", async (t) => {
  const page = await start(t);
  await setVisibility(page, "hidden");
  serverAnswered(page.view, { status: 401, url: "https://site.test/x", headers: new Headers(goneRefresh) }, false, false, false, "part");
  await page.news();
  await setVisibility(page, "visible");
  assert.deepEqual(seen(page), ["gone", 0]);
});

test("back from the back-forward cache, where news may have been missed: the attempt refreshes nothing", async (t) => {
  const page = await start(t);
  await page.restart();
  await page.answerLive([name], gone); // the mark's own listener is there
  page.tab.pagehide();
  await flush();
  page.tab.pageshow();
  await flush();
  assert.equal(page.mark(), null);
  await page.answerLive([], goneRefresh);
  assert.deepEqual(seen(page), ["gone", 0]);
});

test("a session change in an answer to an ask by news does not forget the news; a page shown does", async (t) => {
  for (const [back, want] of [[(page) => serverAnswered(page.view, answer(), true, true, true, "part"), 0], [(page) => sessionBack(page.doc), 1]]) {
    const page = await start(t, { first: [null] });
    await page.news();
    await page.answerLive([name]);
    back(page);
    await flush();
    if (want === 0) await page.answerLive([name]);
    await page.restart();
    await page.answerLive([], goneRefresh);
    assert.deepEqual(seen(page), ["gone", want]);
  }
});

// The first page after a sign-in by a plain form finds the mark.
test("the page that found the mark refreshes once after a restart, whatever pages of its visitor started since", async (t) => {
  for (const [tag, want] of [[ann, 1], [bob, 0]]) {
    const browser = fakeBrowser();
    browser.cookies.set("__Host-templstack-news", "1");
    const page = await start(t, { browser, tag: ann });
    assert.equal(browser.cookies.size, 0, "taken");
    await open(browser, { nodes: [h("p", {}, "x")], tag });
    assert.equal(page.live.length, 2, "made again, for its own tag too");
    await page.answerLive([name]);
    for (const when of ["a restart", "another"]) {
      await page.restart();
      await page.answerLive([name], goneRefresh);
      assert.deepEqual(seen(page), ["gone", want], `${tag}, ${when}`);
    }
  }
});

test("the page that found the mark hears its own tag while hidden: it refreshes for a session lost meanwhile", async (t) => {
  const browser = fakeBrowser();
  browser.cookies.set("__Host-templstack-news", "1");
  const page = await start(t, { browser, tag: ann });
  await setVisibility(page, "hidden");
  await open(browser, { nodes: [h("p", {}, "x")], tag: ann });
  await setVisibility(page, "visible");
  await page.answerLive([name], goneRefresh);
  assert.deepEqual([page.live.length, page.forgets(), ...seen(page)], [2, 1, "gone", 1]);
});

// The news counts from when it is heard, whatever acts on it, and when.
test("a page without a live connection hears news: its poll refreshes nothing", async (t) => {
  withClock(t);
  const browser = fakeBrowser();
  const nodes = shard("tool.clock", "1", ["every=5000"], [], h("p", {}, "clock"));
  for (const [told, want] of [[true, 0], [false, 1]]) {
    const page = signalled(await open(browser, { nodes, answer: () => refused(goneRefresh) }));
    if (told) await deliver(browser, news());
    await tick(5000);
    assert.deepEqual([page.live.length, page.requests.length, ...seen(page)], [0, 1, "gone", want], `news ${told}`);
    page.owner.dispose();
  }
});

test("news whose act is held back counts at once: an ask, or a retry after a loss, refreshes nothing", async (t) => {
  const ways = {
    "an ask": (page) => page.frame(8),
    "a retry after a loss": async (page) => {
      await page.restart();
      await page.answerLive([], goneRefresh);
    },
  };
  for (const [way, happen] of Object.entries(ways)) {
    const page = await start(t, { first: [fresh, fresh, refused(goneRefresh)] });
    // Acted on twice: the third waits 2 s, longer than a retry after a loss.
    for (const wait of [1000, 0]) {
      await page.news();
      await page.answerLive([name]);
      await page.frame(7);
      await tick(wait);
    }
    sessionBack(page.doc); // a page shown in place
    const made = page.live.length;
    await page.news();
    assert.equal(page.live.length, made, "the act is held back");
    await happen(page);
    assert.deepEqual(seen(page), ["gone", 0], way);
  }
});

// The server's own reconnect frame may be another tab's sign-out, whose news
// comes later or not at all.
test("an expiry found as the server renews the connection waits for the visitor's act, or a page shown", async (t) => {
  for (const [way, happen] of Object.entries({ act, "a page shown": (page) => sessionBack(page.doc) })) {
    const page = await start(t, { first: [refused(goneRefresh), refused(goneRefresh)] });
    await page.send("reconnect");
    await page.answerLive([name], goneRefresh);
    await page.frame(8);
    assert.deepEqual([page.requests.length, ...seen(page)], [1, "gone", 0]);
    happen(page);
    await page.frame(9);
    assert.deepEqual([page.requests.length, ...seen(page)], [2, "gone", 1], way);
  }
});

test("the server's reconnect frame: the stream that attaches again refreshes nothing", async (t) => {
  const attached = [200, "text/plain", "", "", { "X-Templstack-Attach": "attached" }];
  const each = { c: [[(s) => async () => { await s.each(() => {}); }, ["p"]]] };
  // The connection's answer speaks of live shards only: a stream's guard may be
  // the one that says the session is gone.
  for (const [which, headers] of Object.entries({ "a shard's guard says it too": goneRefresh, "the stream's guard alone": {} })) {
    const button = h("button", on("click", "c.0", [["feed", "latest", "restart"]]));
    const page = await start(t, { nodes: [button, ...part()], table: each, first: [attached, refused(goneRefresh)] });
    button.dispatch("click");
    await flush();
    await page.send("reconnect");
    await page.answerLive([name], headers);
    await tick(1000);
    assert.deepEqual([page.requests.length, ...seen(page)], [2, "gone", 0], which);
    page.owner.dispose();
  }
});

test("a renewal that says nothing is gone leaves the live connection its refresh after a loss", async (t) => {
  const page = await start(t);
  await page.send("reconnect");
  await page.answerLive([name]);
  await page.restart();
  await page.answerLive([], goneRefresh);
  assert.deepEqual(seen(page), ["gone", 1]);
});

// Until the live connection opens again, its retries are held as well.
const down503 = async (page) => {
  page.live.at(-1).respond(503, "text/plain");
  await flush();
};

test("the server's reconnect frame, then a connect it does not open: the retry refreshes nothing, nor one after it", async (t) => {
  const ways = {
    "no answer": [(page) => page.fail()],
    "no answer, twice": [(page) => page.fail(), (page) => page.fail()],
    "a busy server": [down503],
  };
  for (const [way, attempts] of Object.entries(ways)) {
    const page = await start(t, { first: [refused(goneRefresh)] });
    await page.send("reconnect");
    for (const attempt of attempts) {
      await attempt(page);
      await page.again();
    }
    await page.answerLive([name], goneRefresh);
    assert.deepEqual([page.live.length, ...seen(page)], [2 + attempts.length, "gone", 0], way);
    await page.restart();
    await page.answerLive([], goneRefresh);
    assert.deepEqual(seen(page), ["gone", 0], `${way}, then a loss`);
  }
});

test("the retry that opens and says nothing is gone, or a page shown, ends the hold of the server's reconnect frame", async (t) => {
  const ways = {
    "an open": async (page) => {
      await page.answerLive([name]);
      await page.restart();
    },
    "a page shown": (page) => sessionBack(page.doc),
  };
  for (const [way, happen] of Object.entries(ways)) {
    const page = await start(t, { first: [refused({})] });
    await page.send("reconnect");
    await page.fail();
    await page.again();
    await happen(page);
    await page.answerLive([], goneRefresh);
    assert.deepEqual(seen(page), ["gone", 1], way);
  }
});

test("a page with a server event alone: the retry that opens ends the hold too, though it keeps no shard", async (t) => {
  withClock(t);
  const event = "player:toast";
  const nodes = [h("div", { "data-ts-ae.0": `w ${event}/server []` })];
  const page = signalled(await open(fakeBrowser(), { nodes, table: { ae: [[() => () => {}, ""]] } }));
  const live = () => page.live.at(-1);
  assert.deepEqual(live().body, { shards: {}, events: [event] });
  await opened(live(), [], [event]);
  live().send(line(["reconnect"]));
  await flush();
  live().fail(offline());
  await flush();
  await nextWait(page);
  await opened(live(), [], [event]);
  assert.equal(page.state(), "open");
  live().failRead(new TypeError("network"));
  await flush();
  await nextWait(page);
  live().respond(401, "text/plain", goneRefresh);
  await flush();
  assert.deepEqual([page.live.length, ...seen(page)], [4, "gone", 1]);
});

test("the server's reconnect frame, then a refused open, or the page hidden and shown: neither ends the hold", async (t) => {
  const ways = {
    "a refused open": async (page) => {
      await page.again();
      await page.answerLive([]);
      assert.equal(page.state(), "refused");
      // The session changes in this tab: refused names are tried again.
      serverAnswered(page.view, answer(), true, false, false, "part");
      await flush();
    },
    "hidden and shown": later["hidden and shown"],
  };
  for (const [way, happen] of Object.entries(ways)) {
    const page = await start(t, { first: [refused({})] });
    await page.send("reconnect");
    await page.fail();
    const made = page.live.length;
    await happen(page);
    assert.equal(page.live.length, made + (way === "a refused open" ? 2 : 1), way);
    await page.answerLive([name], goneRefresh);
    assert.deepEqual(seen(page), ["gone", 0], way);
  }
});

test("a page shown while the connect after the server's reconnect frame is under way: that answer only marks", async (t) => {
  const page = await start(t);
  await page.send("reconnect");
  sessionBack(page.doc);
  await page.answerLive([name], goneRefresh);
  assert.deepEqual([page.live.length, ...seen(page)], [2, "gone", 0]);
});

test("news before or during the hold of the server's reconnect frame outlasts the open that ends it", async (t) => {
  const ways = {
    "before the frame": async (page) => {
      await page.news();
      await page.answerLive([name]);
      await page.send("reconnect");
    },
    "before the connect is answered": async (page) => {
      await page.send("reconnect");
      await page.news();
    },
    "after it failed": async (page) => {
      await page.send("reconnect");
      await page.fail();
      await page.news();
      await page.again();
    },
  };
  for (const [way, happen] of Object.entries(ways)) {
    const page = await start(t, { first: Array(3).fill(refused({})) });
    await happen(page);
    await page.answerLive([name]);
    await page.restart();
    await page.answerLive([], goneRefresh);
    assert.deepEqual(seen(page), ["gone", 0], way);
  }
});

// What an act of the visitor frees.
test("after news, an act does not free the live connection's answers: only a page shown does", async (t) => {
  const page = await start(t, { first: [null] });
  await page.news();
  await page.answerLive([name]);
  act(page);
  await page.restart();
  await page.answerLive([name], goneRefresh);
  assert.deepEqual(seen(page), ["gone", 0]);
  sessionBack(page.doc);
  await page.restart();
  await page.answerLive([], goneRefresh);
  assert.deepEqual(seen(page), ["gone", 1]);
});

test("a key, a pointer, a click and an input are acts; a change, which a removed field fires, is none", async (t) => {
  for (const [type, want] of [["keydown", 1], ["pointerdown", 1], ["click", 1], ["input", 1], ["change", 0]]) {
    const page = await start(t, { first: [fresh, refused(goneRefresh)] });
    await page.news();
    await page.answerLive([name]);
    await page.frame(7);
    act(page, type);
    await page.frame(8);
    assert.deepEqual([page.requests.length, ...seen(page)], [2, "gone", want], type);
  }
});
