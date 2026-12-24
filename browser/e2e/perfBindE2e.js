// The browser side of perfbind_e2e_test.go: times the runtime's work on an
// answer already received, for a navigation in place and for a shard's
// render again, on pages of many rows. Imported by the test over the
// DevTools Protocol, not run as a page's script.

const frame = () => {
  const { promise, resolve } = Promise.withResolvers();
  requestAnimationFrame(() => setTimeout(resolve, 0));
  return promise;
};
const once = (type) => {
  const { promise, resolve } = Promise.withResolvers();
  document.addEventListener(type, resolve, { once: true });
  return promise;
};

/**
 * answered returns when the last response for a path ending in suffix was
 * received.
 */
const answered = (suffix) => {
  const entries = performance.getEntriesByType("resource").filter((e) => new URL(e.name).pathname.endsWith(suffix));
  return entries.at(-1).responseEnd;
};

/**
 * works reports whether the handler of a row still selects it: null on a
 * page without bindings.
 */
const works = async () => {
  const button = document.querySelector("#row-1002 button[data-id]");
  if (button === null || !document.querySelector("#row-1002").hasAttribute("class")) return null;
  button.click();
  await frame();
  return document.querySelector("#row-1002").classList.contains("sel");
};

/**
 * navigate follows a link in place to path rounds times, back to / between,
 * and returns the time from the answer received to the page shown
 * (templstack:navigate) of each round after a first that warms up, and
 * whether a row's handler works afterwards.
 */
export const navigate = async (path, rounds) => {
  const go = async (to) => {
    const a = document.createElement("a");
    a.href = to;
    a.setAttribute("data-templstack-preload", "off");
    document.body.append(a);
    performance.clearResourceTimings();
    const done = once("templstack:navigate");
    a.click();
    await done;
    const shown = performance.now();
    await frame();
    a.remove();
    return shown - answered(to);
  };
  const seen = [];
  for (let i = 0; i < rounds + 1; i++) {
    const ms = await go(path);
    await go("/");
    if (i > 0) seen.push(ms);
  }
  await go(path);
  const ok = await works();
  await go("/");
  return { samples: seen, works: ok };
};

/**
 * shard renders the shard of the page on screen again with its rows (#load)
 * and empty (#clear) rounds times, and returns the time from the answer
 * with the rows received to templstack:shard of each round after a first
 * that warms up, and whether a row's handler works afterwards.
 */
export const shard = async (rounds) => {
  const render = async (id) => {
    performance.clearResourceTimings();
    const done = once("templstack:shard");
    document.getElementById(id).click();
    await done;
    const shown = performance.now();
    await frame();
    return shown - answered("/shard/perf.rows");
  };
  const seen = [];
  for (let i = 0; i < rounds + 1; i++) {
    const ms = await render("load");
    const ok = i === rounds ? await works() : null;
    await render("clear");
    if (i > 0) seen.push(ms);
    if (i === rounds) return { samples: seen, works: ok };
  }
};

/**
 * where reports, for each name, the prototype that holds it as an own
 * property, starting at a node of each kind, or "own" when the node itself
 * holds it.
 */
export const where = (names) => {
  const nodes = { element: document.createElement("tr"), text: document.createTextNode(""), comment: document.createComment(""), document };
  const holder = (node, name) => {
    if (Object.hasOwn(node, name)) return "own";
    for (let proto = Object.getPrototypeOf(node); proto !== null; proto = Object.getPrototypeOf(proto)) {
      if (Object.hasOwn(proto, name)) return `${proto.constructor.name}.prototype ${typeof Object.getOwnPropertyDescriptor(proto, name).get === "function" ? "getter" : "value"}`;
    }
    return "none";
  };
  const parsed = new DOMParser().parseFromString("<p>x</p>", "text/html");
  const frame = document.createElement("iframe");
  document.body.append(frame);
  const other = frame.contentDocument;
  const firstChild = Object.getOwnPropertyDescriptor(Node.prototype, "firstChild").get;
  let crossRealm;
  try {
    crossRealm = Object.getPrototypeOf(other) !== Document.prototype && firstChild.call(other) === other.firstChild;
  } catch (error) {
    crossRealm = String(error);
  }
  frame.remove();
  return {
    // This window's getter on an iframe's node of another realm.
    crossRealm,
    holders: Object.fromEntries(names.map((name) => [name, Object.fromEntries(Object.entries(nodes).map(([kind, node]) => [kind, holder(node, name)]))])),
    // A parsed document's nodes have this realm's prototypes.
    parsedSameRealm: Object.getPrototypeOf(parsed.body.firstChild) === HTMLParagraphElement.prototype && Object.getPrototypeOf(Object.getPrototypeOf(Object.getPrototypeOf(parsed.body))) === Element.prototype,
  };
};

/**
 * decode times the value decoder of the page's runtime on n structs of
 * seven fields, as a slice capture, and returns a digest of the decoded
 * value, so revisions can be checked to decode alike.
 */
export const decode = async (n, rounds) => {
  const { decodeValue, parseValueType } = await import("/_templstack/wireValues.js");
  const type = parseValueType("[{ID:i,Name:t,Owner:t,Cents:i,Due:t,Status:t,Active:b}]");
  const rows = Array.from({ length: n }, (_, i) => ({
    ID: String(1000 + i),
    Name: `Item & report ${i}`,
    Owner: "Ana Souza",
    Cents: String(((i * 7919) % 100000) - 500),
    Due: "2026-01-01",
    Status: "open",
    Active: i % 3 === 0,
  }));
  const text = JSON.stringify(rows);
  const seen = [];
  let value;
  for (let i = 0; i < rounds + 2; i++) {
    const parsed = JSON.parse(text);
    const t0 = performance.now();
    value = decodeValue(type, parsed);
    if (i > 1) seen.push(performance.now() - t0);
  }
  const shape = (v) => [typeof v, Object.isFrozen(v), Object.getPrototypeOf(v) === Object.prototype];
  const digest = JSON.stringify(value, (k, v) => (typeof v === "bigint" ? `${v}n` : v)) + JSON.stringify([shape(value), shape(value[1]), typeof value[1].ID]);
  let hash = 0;
  for (let i = 0; i < digest.length; i++) hash = (Math.imul(hash, 31) + digest.charCodeAt(i)) | 0;
  return { samples: seen, digest: `${digest.length}:${hash}` };
};
