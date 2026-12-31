// The tabs of the session news' tests (sessionNews.test.mjs,
// sessionNews.causes.test.mjs): live pages in the tabs of one browser
// (fakeTabs.mjs), and the server that answers them.
import { openSessionNews } from "../sessionNews.js";
import { renewLive } from "../live.js";
import { runtimeUrl } from "../ownScript.js";
import { staleFetch } from "../stale.js";
import { h } from "./fakeDom.mjs";
import { cards, connId, flush, line, livePage, opened, shard, tick } from "./liveFake.mjs";

export const channel = "templstack:session";
export const [ann, bob] = ["a".repeat(16), "b".repeat(16)]; // visitor tags
export const answer = (url = "https://site.test/_templstack/call/app.signIn") => ({ url, status: 204, ok: true, headers: new Headers({ "X-Templstack-Live": "reconnect" }) });
export const logs = () => shard("tool.log", "3", ["live=4"], []);

// open opens a tab of browser on a live page of nodes, rendered for the
// visitor tag (null: none named), as boot starts it, its requests through
// staleFetch, which through may wrap. asked() returns the live parts it asked
// again for.
export const open = async (browser, { tag = null, nodes = [cards(7), logs()], through = (wrap) => wrap, ...options } = {}) => {
  let tab = null;
  let forgets = 0; // how often the pages fetched ahead were dropped
  const script = h("script", { src: runtimeUrl, ...(tag === null ? {} : { "data-templstack-visitor": tag }) });
  const page = livePage([h("head", {}, script), ...nodes], {
    wrap: through((fetch) => (url, init) => staleFetch(fetch, "b1", tab.window, async () => true)(url, init)),
    ...options,
    open: (doc) => {
      tab = browser.open(doc);
      openSessionNews(doc, tab.window, { renew: () => renewLive(doc), forget: () => forgets++ });
      return tab.window;
    },
  });
  await flush();
  const asked = () => page.requests.map((r) => new URL(r.url).pathname.split("/").at(-1)).sort();
  return Object.assign(page, { tab, asked, forgets: () => forgets });
};

// connected is open with its connection open.
export const connected = async (browser, options) => {
  const page = await open(browser, options);
  await opened(page.live[0], ["tool.cards", "tool.log"]);
  return page;
};

// listen records the news sent on browser's channel.
export const listen = (browser) => {
  const sent = [];
  new (browser.open().window.BroadcastChannel)(channel).addEventListener("message", ({ data }) => sent.push(data));
  return sent;
};

// serve answers the live requests of pages for ms: each keeps every name it
// lists, and gets a frame of those listed with 0, or with another generation
// than page.gens says the server holds. An update of the names is answered
// with header.
export const serve = async (pages, ms, header = {}) => {
  for (let at = 0; at < ms; at += 250) {
    for (const page of pages) {
      for (const request of page.live.filter((r) => !r.served && !r.aborted)) {
        request.served = true;
        const { shards, resources } = request.body;
        request.respond(200);
        request.send(line(["open", Object.keys(shards), [], 30_000, connId, ...(resources ? [Object.keys(resources)] : [])]));
        const frame = (kind, name, gen, current) => gen !== current && request.send(line([kind, name, current]));
        for (const [name, gen] of Object.entries(resources ?? {})) frame("resource", name, gen, page.gens?.[name] ?? (gen || 5));
        for (const [name, gen] of Object.entries(shards)) frame("refresh", name, gen, page.gens?.[name] ?? (gen || 7));
      }
      for (const update of page.names.filter((r) => !r.served && !r.aborted)) {
        update.served = true;
        const { shards, resources, token } = update.body;
        update.respond(204, "", header);
        page.live.at(-1).send(line(["names", Object.keys(shards), [], 30_000, token, ...(resources ? [Object.keys(resources)] : [])]));
      }
      page.live.at(-1)?.send(line(["ping"]));
    }
    await flush();
    await tick(250);
  }
};

let ids = 0;
export const news = (tag = null, id = (++ids).toString(16).padStart(32, "0")) => [1, "session", { id, tag }];
export const deliver = async (browser, data) => {
  browser.deliver(channel, data);
  await flush();
};
