// The mark of a navigation in place, data-templstack-navigation on html: the
// transition's types, from before the new content goes in until its first
// frames or its view transition's end, under both drivers; and what never sets
// it.
import { test } from "node:test";
import assert from "node:assert/strict";
import { setImmediate, setTimeout as sleep } from "node:timers/promises";
import "./fakeDomExtra.mjs"; // scroll offsets, blur, createComment
import { comment, Document, fakeFetch, h, makeDocument } from "./fakeDom.mjs";
import { follow as go, refreshPage } from "../expr.js";
import { copiesAttribute } from "../navigate.js";
import { setup as setupHistory } from "./navigateHistoryFake.mjs";
import { back, link, setup as setupApi } from "./navigateApiFake.mjs";
import { text } from "./navigateRegionFake.mjs";
import { open } from "./renderWriteFake.mjs";
import { releaseEach, start } from "./testStart.mjs";
import { withTransitions } from "./transitionFake.mjs";

const quiet = console.error;
console.error = (...args) => String(args[0]).includes("did not find its own script element") || quiet(...args);

const attribute = "data-templstack-navigation";

releaseEach(); // the pages the tests bind themselves

const settle = async () => {
  for (let i = 0; i < 8; i++) await setImmediate();
};

const drivers = [
  {
    name: "history",
    setup: (t, options = {}) => setupHistory(t, "/a", options),
    follow: (s, to) => {
      s.doc.body.appendChild(h("a", { href: to, id: `go${to}` }));
      s.click(`go${to}`);
    },
    back: (s) => s.history.back(),
    // A swipe back the browser animated itself.
    swipeBack: (s) => {
      const fire = s.window.fire.bind(s.window);
      s.window.fire = (type, event) => fire(type, type === "popstate" ? { ...event, hasUAVisualTransition: true } : event);
      s.history.back();
    },
  },
  {
    name: "api",
    setup: (t, options = {}) => setupApi(t, { ...options, path: "/a" }),
    follow: (s, to) => s.window.go({ url: to, sourceElement: link(s.doc, "toB") }),
    back: (s) => back(s.window),
    swipeBack: (s) => {
      const [{ url, key }] = s.window.entries;
      s.window.go({ url, key, navigationType: "traverse", cancelable: false, hasUAVisualTransition: true });
    },
  },
];

const markOf = (s) => s.doc.documentElement.getAttribute(attribute);

// frames gives the window of s animation frames; the function returned
// renders one.
const frames = (s) => {
  let queued = [];
  s.window.requestAnimationFrame = (callback) => queued.push(callback);
  return () => {
    const due = queued;
    queued = [];
    for (const callback of due) callback();
  };
};

// watch records the mark at each change a swap makes to the document: the
// title written, a node of the new page adopted.
const watch = (s) => {
  const seen = [];
  const Base = Object.getPrototypeOf(s.doc).constructor;
  const title = Object.getOwnPropertyDescriptor(Document.prototype, "title");
  class Watched extends Base {
    get title() {
      return title.get.call(this);
    }
    set title(value) {
      seen.push(markOf(s));
      title.set.call(this, value);
    }
    adoptNode(node) {
      seen.push(markOf(s));
      return super.adoptNode(node);
    }
  }
  Object.setPrototypeOf(s.doc, Watched.prototype);
  return seen;
};

// written records every value of the mark the runtime writes on html.
const written = (doc) => {
  const values = [];
  const html = doc.documentElement;
  class Watched extends html.constructor {
    setAttribute(name, value) {
      if (name === attribute) values.push(value);
      super.setAttribute(name, value);
    }
  }
  Object.setPrototypeOf(html, Watched.prototype);
  return values;
};

// optIn makes the page on screen and every page parsed later carry the
// attribute name on html, with value.
const optIn = (s, value, name = "data-templstack-transition") => {
  s.doc.documentElement.setAttribute(name, value);
  const parse = globalThis.DOMParser;
  globalThis.DOMParser = class {
    parseFromString(text) {
      const doc = new parse().parseFromString(text);
      doc.documentElement.setAttribute(name, value);
      return doc;
    }
  };
};

test("a navigation never copies the mark between the pages", () => assert.equal(copiesAttribute(attribute), false));

for (const driver of drivers) {
  const { name, setup, follow } = driver;

  for (const transition of [null, "", "paths", "off"]) {
    test(`${name}: each swap is marked with its types from its first change (transition mark ${JSON.stringify(transition)})`, async (t) => {
      const bound = [];
      const s = await setup(t, { start: () => bound.push(markOf(s)) });
      if (transition !== null) optIn(s, transition);
      withTransitions(s.doc);
      const seen = watch(s);
      const moves = [[() => follow(s, "/b"), "forward"], [() => driver.back(s), "back"], [() => follow(s, "/a?page=2"), "forward same"], [() => driver.back(s), "back same"]];
      for (const [move, value] of moves) {
        seen.length = bound.length = 0;
        move();
        await settle();
        assert.ok(seen.length > 1, "the swap changed the document");
        assert.deepEqual([...new Set([...seen, ...bound])], [value]);
      }
    });
  }

  test(`${name}: ui.Go and a redirect answer that navigates are marked`, async (t) => {
    const answer = (r) => {
      const { pathname } = new URL(r.url);
      return pathname === "/save" ? [204, "", "", "", { "X-Templstack-Redirect": "/a?saved=1" }] : [200, "text/html", pathname];
    };
    const s = await setup(t, { answer });
    const values = written(s.doc);
    go("/a?page=2");
    await settle();
    follow(s, "/save");
    await settle();
    assert.deepEqual(values, ["forward same", "forward same"]);
  });

  test(`${name}: the mark is removed two frames after the swap`, async (t) => {
    const s = await setup(t);
    const frame = frames(s);
    follow(s, "/b");
    await settle();
    assert.equal(markOf(s), "forward");
    frame();
    assert.equal(markOf(s), "forward");
    frame();
    assert.equal(markOf(s), null);
  });

  test(`${name}: where no frame comes the mark is removed after 200 ms, the new content styled first`, async (t) => {
    const s = await setup(t);
    const styled = [];
    Object.defineProperty(s.doc.documentElement, "offsetWidth", { get: () => styled.push(markOf(s)) });
    t.mock.timers.enable({ apis: ["setTimeout"] });
    follow(s, "/b");
    await settle();
    t.mock.timers.tick(199);
    assert.deepEqual([markOf(s), styled], ["forward", []]);
    t.mock.timers.tick(1);
    assert.deepEqual([markOf(s), styled], [null, ["forward"]]);
  });

  test(`${name}: in a view transition the mark stays until it has finished`, async (t) => {
    const s = await setup(t);
    optIn(s, "");
    const calls = withTransitions(s.doc, { hold: true });
    const frame = frames(s);
    t.mock.timers.enable({ apis: ["setTimeout"] });
    follow(s, "/b");
    await settle();
    assert.equal(markOf(s), null, "not before the swap");
    calls[0].release();
    await settle();
    frame();
    frame();
    t.mock.timers.tick(1000);
    assert.equal(markOf(s), "forward");
    calls[0].finish();
    await settle();
    assert.equal(markOf(s), null);
  });

  test(`${name}: a transition the browser never starts leaves the mark to the frames`, async (t) => {
    const s = await setup(t);
    optIn(s, "");
    withTransitions(s.doc, { stall: "never" });
    t.mock.timers.enable({ apis: ["setTimeout"] });
    follow(s, "/b");
    await settle();
    t.mock.timers.tick(500);
    t.mock.timers.tick(100);
    assert.equal(markOf(s), "forward");
    t.mock.timers.tick(200);
    assert.equal(markOf(s), null);
  });

  test(`${name}: an older navigation's frames leave the newer one's mark`, async (t) => {
    const s = await setup(t);
    const frame = frames(s);
    follow(s, "/b");
    await settle();
    frame();
    follow(s, "/b?page=2");
    await settle();
    frame();
    assert.equal(markOf(s), "forward same");
    frame();
    assert.equal(markOf(s), null);
  });

  test(`${name}: an older transition's end leaves the newer navigation's mark`, async (t) => {
    const s = await setup(t);
    optIn(s, "paths");
    const calls = withTransitions(s.doc, { hold: true });
    const frame = frames(s);
    follow(s, "/b");
    await settle();
    calls[0].release();
    await settle();
    follow(s, "/b?page=2"); // within one path: no transition
    await settle();
    calls[0].finish();
    await settle();
    assert.equal(markOf(s), "forward same");
    frame();
    frame();
    assert.equal(markOf(s), null);
  });

  test(`${name}: a navigation superseded before its swap marks nothing`, async (t) => {
    const s = await setup(t);
    optIn(s, "");
    const calls = withTransitions(s.doc, { hold: true });
    const values = written(s.doc);
    follow(s, "/b");
    await settle();
    go("/a?x=1");
    await settle();
    for (const call of calls) call.release();
    await settle();
    assert.deepEqual(values, ["forward same"]);
  });

  test(`${name}: a move to a fragment and a refresh mark nothing`, async (t) => {
    const s = await setup(t);
    const values = written(s.doc);
    if (name === "api") s.window.go({ url: "/a#x", hashChange: true });
    else s.window.followFragment("#x");
    await settle();
    refreshPage();
    await settle();
    assert.equal(s.requests.length, 1, "the refresh fetched the page");
    assert.deepEqual(values, []);
  });

  test(`${name}: a write of URL state and the render a render key asks for mark nothing`, async (t) => {
    const s = await open(t, name, { box: "id" });
    const values = written(s.doc);
    s.typed("tab", "two");
    await s.wait(1000);
    s.typed("q", "x");
    await s.wait(1000);
    assert.deepEqual(s.paths(), ["/a?tab=two&q=x"]);
    assert.deepEqual(values, []);
  });

  // The runtime owns the attribute: one the document came with stays until a
  // navigation, one a fetched page carries is not copied, and a render of the
  // page on screen (which copies html's attributes) leaves the runtime's.
  test(`${name}: the sync of html's attributes keeps the runtime's mark and copies none`, async (t) => {
    const bound = [];
    const s = await setup(t, { start: () => bound.push(markOf(s)) });
    optIn(s, "theirs", attribute);
    assert.equal(markOf(s), "theirs");
    const frame = frames(s);
    follow(s, "/b");
    await settle();
    refreshPage();
    await settle();
    assert.equal(bound.length, 2, "followed, then rendered again");
    assert.deepEqual([...new Set(bound)], ["forward"]);
    frame();
    frame();
    assert.equal(markOf(s), null);
  });
}

// A shard's update is no navigation, in a transition of its own or not.
test("a shard's update marks nothing", async () => {
  for (const around of [{}, { "data-templstack-transition": "" }]) {
    const { fetch } = fakeFetch(() => [200, "text/html", "<new>"]);
    const doc = makeDocument(h("html", {}, h("section", around, comment('ts# results 1 [[0,"i","0"]]'), "old", comment("/ts#"))));
    doc.fragments.set("<new>", () => [h("p", {}, "new")]);
    const calls = withTransitions(doc);
    const owner = start(doc, {}, { fetch });
    const values = written(doc);
    owner.signals.get("0").set(1n);
    await settle();
    await sleep(5); // a changed argument sends once its task is over
    await settle();
    assert.equal(doc.textContent, "new");
    assert.equal(calls.length, around["data-templstack-transition"] === "" ? 1 : 0);
    assert.deepEqual(values, []);
  }
});

for (const driver of drivers) {
  const { name, setup, follow } = driver;

  // A binding that fails leaves a page about to load as a document: the mark
  // does not stay on it.
  for (const transition of [null, ""]) {
    test(`${name}: a swap that throws releases the mark ${transition === null ? "after its frames" : "with its transition"}`, async (t) => {
      let broken = false;
      let thrown = 0;
      const s = await setup(t, {
        start: () => {
          if (!broken) return;
          thrown++;
          throw new Error("binding failed");
        },
      });
      const { error, warn } = console;
      console.error = console.warn = () => {};
      t.after(() => Object.assign(console, { error, warn }));
      if (transition !== null) optIn(s, transition);
      withTransitions(s.doc);
      const frame = frames(s);
      follow(s, "/b");
      await settle();
      const values = written(s.doc);
      broken = true;
      driver.back(s);
      await settle();
      if (transition === null) {
        frame();
        frame();
      }
      assert.deepEqual([thrown, values, markOf(s)], [1, ["back"], null]);
    });
  }

  test(`${name}: where the browser refuses both forms of a transition the frames remove the mark`, async (t) => {
    const s = await setup(t);
    optIn(s, "");
    withTransitions(s.doc, { throws: true });
    const frame = frames(s);
    follow(s, "/b");
    await settle();
    assert.deepEqual([s.doc.body.getAttribute("class"), markOf(s)], ["/b", "forward"]);
    frame();
    frame();
    assert.equal(markOf(s), null);
  });

  test(`${name}: a skipped transition removes the mark, skipped before its update or during the animation`, async (t) => {
    const s = await setup(t);
    optIn(s, "");
    const calls = withTransitions(s.doc, { hold: true });
    const values = written(s.doc);
    t.mock.timers.enable({ apis: ["setTimeout"] });
    follow(s, "/b");
    await settle();
    calls[0].skipTransition();
    await settle();
    assert.deepEqual([values, markOf(s)], [["forward"], null]);
    follow(s, "/b?page=2");
    await settle();
    calls[1].release();
    await settle();
    assert.equal(markOf(s), "forward same");
    calls[1].skipTransition();
    await settle();
    assert.equal(markOf(s), null);
  });

  test(`${name}: a traversal the browser animated itself is marked`, async (t) => {
    const s = await setup(t);
    optIn(s, "");
    const calls = withTransitions(s.doc);
    const frame = frames(s);
    follow(s, "/b");
    await settle();
    const values = written(s.doc);
    driver.swipeBack(s);
    await settle();
    assert.deepEqual([calls.length, values, markOf(s)], [1, ["back"], "back"]);
    frame();
    frame();
    assert.equal(markOf(s), null);
  });

  test(`${name}: a swap of the page region alone is marked`, async (t) => {
    const s = await open(t, name);
    const values = written(s.doc);
    s.go("to/b");
    await s.wait(0);
    assert.deepEqual([s.events.map((e) => e.swap), values, markOf(s)], [["page"], ["forward"], "forward"]);
    await s.wait(200);
    assert.equal(markOf(s), null);
  });

  test(`${name}: a move, a Set of a render key, marks nothing`, async (t) => {
    const s = await open(t, name, { box: "id" });
    const values = written(s.doc);
    s.act(() => s.signal("q").set("x"));
    await s.wait(1000);
    s.signal("q").set("y"); // a script's
    await s.wait(1000);
    assert.deepEqual(s.paths(), ["/a?q=x", "/a?q=y"]);
    assert.deepEqual(values, []);
  });

  test(`${name}: a link that changes only URL state the browser follows, and back from it, mark nothing`, async (t) => {
    const s = await open(t, name);
    s.doc.body.appendChild(h("a", { href: "/a?tab=two", id: "toTab" }));
    const values = written(s.doc);
    s.go("toTab");
    await s.wait(1000);
    assert.deepEqual([s.address(), text(s.doc, "tab")], ["/a?tab=two", "two"]);
    s.back();
    await s.wait(1000);
    assert.deepEqual([s.address(), text(s.doc, "tab"), s.paths(), values], ["/a", "", [], []]);
  });

  test(`${name}: a navigation the visitor keeps the page from marks nothing`, async (t) => {
    const s = await setup(t);
    s.doc.body.appendChild(h("form", { "data-ts-a.0": `g leave ${JSON.stringify([[0, "b", false], "Leave?"])}` }));
    const owner = start(s.doc.body, { a: [[(dirty) => dirty.get(), "s"]] });
    owner.signals.get("0").set(true);
    await settle();
    const asked = [];
    s.window.confirm = (message) => (asked.push(message), false);
    const values = written(s.doc);
    follow(s, "/b");
    await settle();
    assert.deepEqual([asked, s.requests.length, values], [["Leave?"], 0, []]);
  });
}
