// The value paths of data-templstack-transition, beyond the pairs of
// transition.test.mjs: where it stands, what it leaves alone, and the
// navigations of both drivers it stops (navigate.transitionSame.test.mjs has
// the links and the traversals).
import { test } from "node:test";
import assert from "node:assert/strict";
import { aroundSwap } from "../transition.js";
import { h, makeDocument } from "./fakeDom.mjs";
import { Fragment } from "./fakeNode.mjs";
import { verifyKeep } from "../keep.js";
import { withTransitions } from "./transitionFake.mjs";

const attrs = (value) => (value === null ? {} : { "data-templstack-transition": value });

// ran reports the types of the transition a navigation decided by decidedBy
// started in doc, null without one.
const ran = async (doc, decidedBy, options) => {
  const calls = withTransitions(doc);
  let swapped = 0;
  await aroundSwap(doc, () => swapped++, { type: "forward", decidedBy, ...options });
  assert.equal(swapped, 1);
  return calls.length === 1 ? calls[0].types : null;
};

test("paths on an ancestor between the link and html, and around a shadow host", async () => {
  for (const same of [true, false]) {
    const want = same ? null : ["forward"];
    const link = h("a", {});
    assert.deepEqual(await ran(makeDocument(h("html", attrs(""), h("nav", attrs("paths"), h("div", {}, link)))), link, { same }), want, `a middle ancestor, same ${same}`);
    const inner = h("a", {});
    const host = h("app-menu", {});
    const root = new (class extends Fragment {
      get host() {
        return host;
      }
    })();
    root.appendChild(inner);
    assert.deepEqual(await ran(makeDocument(h("html", attrs(""), h("div", attrs("paths"), host))), inner, { same }), want, `around a shadow host, same ${same}`);
  }
});

test("off wins over paths, and paths alone on a link turns its navigation on", async () => {
  for (const same of [true, false]) {
    const off = h("a", attrs("paths"));
    assert.equal(await ran(makeDocument(h("html", attrs("off"), h("div", {}, off))), off, { same }), null, `html off, same ${same}`);
    const alone = h("a", attrs("paths"));
    assert.deepEqual(await ran(makeDocument(h("html", {}, h("div", {}, alone))), alone, { same }), same ? null : ["forward"], `html unmarked, same ${same}`);
  }
});

test("paths on html does not turn a shard's transition on", async () => {
  const section = h("section", {}, h("p", {}));
  const doc = makeDocument(h("html", attrs("paths"), section));
  const calls = withTransitions(doc);
  await aroundSwap(doc, () => {}, { type: "shard", decidedBy: section });
  assert.equal(calls.length, 0);
});

test("a navigation paths stops names no kept element", async () => {
  const video = h("video", { id: "intro", "data-templstack-keep": "T" });
  verifyKeep(video, "T");
  const doc = makeDocument(h("html", attrs("paths"), h("div", {}, video)));
  let during = "unread";
  const calls = withTransitions(doc);
  await aroundSwap(doc, () => (during = video.style.getPropertyValue("view-transition-name")), { type: "forward", same: true, decidedBy: doc.documentElement, kept: [video] });
  assert.equal(calls.length, 0);
  assert.equal(during, "", "not named for a transition that does not start");
});
