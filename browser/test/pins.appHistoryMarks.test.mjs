// The application's own history.pushState and replaceState do not re-mark
// the links (docs/currentlinks.md: they are marked at the next navigation or
// shard render): after the application writes ?page=2 itself the marks are
// those of before; the next navigation of the runtime marks by the address
// then shown.
import { test } from "node:test";
import assert from "node:assert/strict";
import { start } from "./testStart.mjs";
import { bound, h } from "./fakeDom.mjs";
import { origin, settle, setup as setupHistory } from "./navigateHistoryFake.mjs";
import { setup as setupApi } from "./navigateApiFake.mjs";

const marked = (doc) => doc.querySelectorAll("a[aria-current]").map((a) => a.getAttribute("id"));

// declare binds page (an int, 1 at first) as URL state on the page on screen
// and adds the pager's links.
const declare = (s) => {
  s.doc.body.appendChild(h("p", bound("title", "a.0", [[0, "i", "1", ["q", "page", "1"]]])));
  for (const n of [1, 2, 3]) s.doc.body.appendChild(h("a", { href: `/a?page=${n}`, id: `p${n}` }));
  start(s.doc.body, { a: [[(page) => String(page.get()), "s"]] });
};
const pager = (doc) => marked(doc).filter((id) => /^p\d$/.test(id));

const drivers = {
  history: async (t) => {
    const s = await setupHistory(t, "/a", { start: (body, token) => start(body, {}, { token: token ?? "T" }) });
    declare(s);
    return { ...s, go: async (id) => (s.click(id), await settle()) };
  },
  api: async (t) => {
    const s = await setupApi(t, { start: (body, token) => start(body, {}, { token: token ?? "T" }) });
    declare(s);
    const go = async (id) => {
      const link = s.doc.getElementById(id);
      s.doc.dispatchEvent({ type: "click", target: link, button: 0, defaultPrevented: false, preventDefault() {} });
      await s.window.go({ url: link.getAttribute("href"), sourceElement: link });
      await settle();
    };
    return { ...s, go };
  },
};

for (const [driver, setup] of Object.entries(drivers)) {
  for (const call of ["pushState", "replaceState"]) {
    test(`${driver}: the application's ${call} of ?page=2 leaves the marks of before; the next navigation marks by the address shown`, async (t) => {
      const s = await setup(t);
      assert.deepEqual(pager(s.doc), ["p1"]);
      const history = s.doc.defaultView.history;
      history[call]({ app: true }, "", "/a?page=2");
      await settle();
      assert.equal(s.doc.defaultView.location.href, `${origin}/a?page=2`);
      assert.deepEqual(pager(s.doc), ["p1"], "not marked for the application's address");
      await s.go("p3");
      assert.equal(s.doc.defaultView.location.href, `${origin}/a?page=3`);
      assert.deepEqual(pager(s.doc), ["p3"]);
    });
  }
}
