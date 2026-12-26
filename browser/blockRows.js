// Lists of rows (block-rows-rebound-alone): the rows of a for loop of a
// block (block.js) that the browser renders again one by one. The server
// and the block's function write <!--ts%r TOKEN --> and <!--/ts%r TOKEN-->
// around each list, one element per row and nothing between rows; the
// function marks each row's range of its markup and gives it a live list of
// its own (blockRender.js), so a row's markup does not depend on the rows
// before it. Each row is bound under an owner of its own, a child of the
// block's content owner, so a render of the whole region still disposes
// every row.
//
// A record holds what the region shows: per list, in document order, its
// comments and its rows { node, owner, key, html, live }; and the skeleton,
// the markup outside the rows, with its live list.

import { createOwner } from "./reactive.js";
import { call, commentNode, elementNode, get, htmlNamespace, insertBefore, localName, moveBefore, nextSibling, nodeType, parentNode, precedes, removeChild } from "./dom.js";
import { morph, morphChildren } from "./morph.js";
import { settling, settlingRadios } from "./morphChoice.js";
import { keyOf, staticKept } from "./keep.js";
import { focusIn, restoreFocus } from "./shardRequest.js";
import { sameEncoded, signalInfo } from "./wire.js";
import { check, encodeValue, isPlainObject } from "./wireValues.js";

// What the page's parser leaves directly under a <table>: any other row
// (a <tr>, a <col>) gets a section of its own there.
const tableSections = new Set(["caption", "colgroup", "thead", "tbody", "tfoot"]);

/**
 * tagOf returns the name of the element a row's markup starts with, as the
 * HTML parser names it.
 */
const tagOf = (html) => html.slice(1, html.search(/[\s/>]/)).toLowerCase();

/**
 * isRow reports whether node can show the row whose markup is html: an
 * element of the row's name, and of the namespace of like, the node it
 * replaces or another row of its list, when there is one.
 */
const isRow = (node, html, like = null) =>
  node !== undefined && nodeType(node) === elementNode && localName(node).toLowerCase() === tagOf(html) && (like === null || get(node, "namespaceURI") === get(like, "namespaceURI"));

const isComment = (node, data) => node !== undefined && node !== null && nodeType(node) === commentNode && node.data === data;

/**
 * rowsRecord returns an empty record for a walk to fill (bindRows). made are
 * the lists of the render whose markup the walk binds, whose rows' markers
 * name their live lists; null for markup the block did not render: the
 * server's, whose markers carry their captures, or a page view's, whose rows'
 * markers name the view's list, the walk's (blockRender.js flat). The walk meets the lists in the order of their start
 * comments, as the render wrote them: none of them is inside an element the
 * walk does not enter (rowsInPlace). The rows' owners are children of
 * content; the bindings outside rows belong to outside, its child, which
 * the walk binds them under.
 */
export const rowsRecord = (made, content) => ({ lists: [], misplaced: false, made, content, outside: createOwner(content.signals, content) });

/**
 * effectsIn holds, per element that shows a keyed row, the Effects of the
 * row's last binding (effectMarker.js), { ref, path, handOver }, in document
 * order.
 */
const effectsIn = new WeakMap();

/** effectEntries returns the Effects' entries of a live list: they have pairs. */
const effectEntries = (live) => live.filter(({ pairs }) => pairs !== undefined);

/**
 * known reports whether the path of an Effect is: it is undefined in markup
 * the block did not render, in a page view and in code of an older
 * generator, and empty outside any scope.
 */
const known = ({ path }) => path !== undefined && path !== "";

/**
 * indexScope matches, in a path, the scope of a row named by its index,
 * "#0", not by a key; a key's quotes are escaped (blockRender.js effect).
 */
const indexScope = /(?<=[[,])"#\d+"/g;

/** indexed reports whether path has such a scope: another row may take it. */
const indexed = (path) => path.search(indexScope) >= 0;

/**
 * callOf returns which call of the template made an Effect of a row, or its
 * live entry: its references, which the calls of one component share, and
 * the path of the scopes around the call (blockRender.js effect), without
 * the indexes in it.
 */
const callOf = ({ ref, path }) => `${ref} ${path?.replace(indexScope, '"#"')}`;

/**
 * bindRow binds the row node under an owner of its own, a child of content,
 * and returns the owner. key is null for a row without a key, or in a list
 * where one repeats: such rows match by place, so an element may show another
 * row now. live is the row's live list, undefined for markup the block did
 * not render.
 *
 * ctx.row of its walk tells an Effect bound there that the row it was bound
 * in before is this one, still shown by its element. before(effect, here)
 * adds the Effect about to be bound, and returns the one it goes on from, if
 * any: the one the same call made in the row's last binding. here, the one
 * bound last at its comment, is it where a path is not known, and, when it is
 * of the same call, where several share the call or a row named by its index
 * is around it. Once the row is bound, what no Effect went on from is over.
 */
const bindRow = (node, key, live, content, ctx, walk, pass) => {
  const owner = createOwner(ctx.signals, content);
  const last = effectsIn.get(node) ?? [];
  const now = [];
  if (key === null) effectsIn.delete(node);
  else effectsIn.set(node, now);
  const [olds, news] = [last, effectEntries(live ?? [])].map((effects) => Map.groupBy(effects, callOf));
  const before = (effect, here) => {
    now.push(effect);
    if (!known(effect)) return here;
    const call = callOf(effect);
    const old = olds.get(call) ?? [];
    if (old.length === 1 && news.get(call).length === 1 && !indexed(effect.path)) return old[0];
    return here === undefined || !known(here) || callOf(here) === call ? here : undefined;
  };
  walk(node, nextSibling(node), { ...ctx, owner, row: key === null ? null : { owner, node, key, before }, rows: undefined, live: live ?? ctx.live }, pass);
  for (const effect of last) effect.handOver = null;
  return owner;
};

/**
 * nameEffects gives the Effects bound in row, a row of the server's markup,
 * the paths of the render it was paired with (attach). When the two do not
 * hold the same Effects in order, the paths stay unknown.
 */
const nameEffects = ({ node, live }) => {
  const effects = effectsIn.get(node) ?? [];
  const entries = effectEntries(live);
  if (entries.length !== effects.length || entries.some(({ ref }, i) => ref !== effects[i].ref)) return;
  entries.forEach(({ path }, i) => (effects[i].path = path));
};

/**
 * bindRows binds the list of rows that starts at the comment anchor, in a
 * walk of a block's region (ctx.rows, a record): each row under an owner of
 * its own. It returns the end comment, after which the walk goes on. Outside
 * such a walk the comments are inert. When anything but elements stands
 * before the end comment among the anchor's siblings, or there is none (the
 * parser moved the rows: a <tr> without its <tbody>), the record is marked
 * misplaced and the walk binds the nodes as the region's own. pass is the
 * walk's (runtime.js), which the rows' walks share.
 */
export const bindRows = (anchor, ctx, walk, pass) => {
  const record = ctx.rows;
  if (record === undefined) return undefined;
  // A walk of the markup outside rows (reshape) passes them.
  if (record.ends !== undefined) {
    check(record.ends.has(anchor), "a list's rows are not as recorded");
    return record.ends.get(anchor);
  }
  const close = `/ts%r ${ctx.token}`;
  const nodes = [];
  let end = nextSibling(anchor);
  while (end !== null && nodeType(end) === elementNode) {
    nodes.push(end);
    end = nextSibling(end);
  }
  const made = record.made?.[record.lists.length];
  if (!isComment(end, close) || (record.made !== null && made?.length !== nodes.length)) {
    record.misplaced = true;
    return undefined;
  }
  const keys = nodes.map(keyOf);
  const named = keys.filter((key) => key !== null);
  const unique = new Set(named).size === named.length;
  const rows = nodes.map((node, i) => ({ node, owner: bindRow(node, unique ? keys[i] : null, made?.[i].live, record.content, ctx, walk, pass) }));
  record.lists.push({ anchor, end, rows });
  return end;
};

/**
 * asRendered reports whether each signal of signals holds the value of its
 * declaration (wire.js signalInfo): for a signal of the page, the value the
 * server rendered. A derived value, which has no declaration, cannot tell.
 */
export const asRendered = (signals) =>
  signals.every((s) => {
    const info = signalInfo.get(s);
    return info !== undefined && sameEncoded(encodeValue(info.type, s.value()), info.initial);
  });

/**
 * attach completes the record a walk filled with the render b of the same
 * markup, and returns it; null when the walk found other lists than b has,
 * a list's keys repeat (rows matched by position), or a row stands under
 * another key (keep.js keyOf) than b's row. The rows' Effects get the paths
 * of b's (nameEffects).
 */
export const attach = (record, b) => {
  if (record.misplaced || record.lists.length !== b.lists.length) return null;
  for (const [k, { rows }] of record.lists.entries()) {
    const made = b.lists[k];
    if (rows.length !== made.length || new Set(made.map((row) => row.key)).size !== made.length) return null;
    for (const [i, row] of rows.entries()) {
      const key = keyOf(row.node);
      if (!isRow(row.node, made[i].html) || (key !== null && key !== made[i].key)) return null;
      Object.assign(row, { key: made[i].key, html: made[i].html, live: made[i].live });
    }
  }
  for (const { rows } of record.lists) rows.forEach(nameEffects);
  return Object.assign(record, { skeleton: b.skeleton, live: b.live });
};

/**
 * rowsInPlace reports whether the lists of rows of the render b stand in
 * nodes, its markup parsed, as the markup puts them, where the walk meets
 * them: each start comment, in order, followed by one element per row, of
 * the row's name, and its end comment. Rows hold no list, so they are not
 * entered; nor is an element kept whole (keep.js), which the walk does not
 * enter: a list there is not in place.
 */
export const rowsInPlace = (nodes, b, token) => {
  const open = `ts%r ${token} `;
  const close = `/ts%r ${token}`;
  let k = 0;
  const visit = (children) => {
    for (let i = 0; i < children.length; i++) {
      const node = children[i];
      if (nodeType(node) === elementNode) {
        if (!staticKept(node, token, false) && !visit(get(node, "childNodes"))) return false;
        continue;
      }
      if (!isComment(node, open)) continue;
      const rows = b.lists[k++];
      if (rows === undefined) return false;
      for (const row of rows) {
        if (!isRow(children[++i], row.html)) return false;
      }
      if (!isComment(children[++i], close)) return false;
    }
    return true;
  };
  return visit(nodes) && k === b.lists.length;
};

/**
 * same reports whether two captured values are the same for a binding:
 * Object.is, or two arrays, or two plain objects with no function among
 * their fields, whose members are the same in turn. Data compares by value:
 * decoded values are frozen (wireValues.js decodeValue) and translated code makes
 * a new value for every change (expr.js), so a binding holding an equal one
 * acts alike. Anything else compares by identity: signals and the objects
 * of a procedure, a shard, a form or a ref, which carry functions, Maps and
 * other classes. -0 and 0 differ. again compares their members.
 */
export const same = (a, b, again = same) => {
  if (Object.is(a, b)) return true;
  if (Array.isArray(a)) return Array.isArray(b) && a.length === b.length && a.every((x, i) => again(x, b[i]));
  if (!isPlainObject(a) || !isPlainObject(b)) return false;
  const keys = Object.keys(a);
  return keys.length === Object.keys(b).length && keys.every((key) => Object.hasOwn(b, key) && typeof a[key] !== "function" && again(a[key], b[key]));
};

/**
 * remembered returns same, which compares each pair of objects once: rows
 * that capture one slice compare it once per render, not once per row.
 */
const remembered = () => {
  const known = new Map(); // a -> b -> same
  const again = (a, b) => {
    if (typeof a !== "object" || a === null || typeof b !== "object" || b === null) return same(a, b, again);
    if (!known.has(a)) known.set(a, new Map());
    const byB = known.get(a);
    if (!byB.has(b)) byB.set(b, same(a, b, again));
    return byB.get(b);
  };
  return again;
};

/**
 * sameEntries reports whether two live lists (blockRender.js) bind alike:
 * entry by entry the same reference and function, the same path of an
 * Effect's call, and the same captures, model or pairs, as eq compares them.
 */
const sameEntries = (a, b, eq = same) =>
  a.length === b.length && a.every((x, i) => x.ref === b[i].ref && x.fn === b[i].fn && x.path === b[i].path && eq(x.captures, b[i].captures) && eq(x.model, b[i].model) && eq(x.pairs, b[i].pairs));

/**
 * updateRows shows the render b in the region of record, the rows rendered
 * again one by one, and returns what changed: { outside, rows }, whether the
 * markup outside rows was morphed and the elements of the rows added or
 * changed; null when it did not, and the whole region is to be rendered
 * again. It does not when the number of lists
 * changed, a list's keys repeat, a row other than a section goes into a
 * <table> (the page's parser gives a <tr> a <tbody>, a <col> a
 * <colgroup>), the parse of a list's rows to show, in the context of the
 * list's parent, is not one element per row of the namespace of the row it
 * replaces or of another row of the list, or, after the markup outside rows
 * was morphed (reshape), a list's comments are no longer around its rows or
 * the lists changed order: then only that markup has changed, and its
 * bindings stopped. A row whose markup and live list are the same is kept
 * with its element and bindings; a changed row is disposed, morphed in place
 * and bound again, an added one parsed and bound, a removed one disposed and
 * removed; the elements are then put in order. The focused element keeps
 * its focus and selection. env holds parse, walk, ctx, the region's comments
 * start and end, and morph's options. It throws when the DOM is not as the
 * record says.
 */
export const updateRows = (record, b, env) => {
  if (b.lists.length !== record.lists.length) return null;
  const eq = remembered();
  const plans = [];
  for (const [k, list] of record.lists.entries()) {
    const old = new Map(list.rows.map((row) => [row.key, row]));
    const keys = new Set(b.lists[k].map((row) => row.key));
    if (keys.size !== b.lists[k].length) return null;
    const next = b.lists[k].map((row) => ({ row, old: old.get(row.key) }));
    for (const n of next) n.kept = n.old !== undefined && n.old.html === n.row.html && sameEntries(n.old.live, n.row.live, eq);
    plans.push({ list, next, removed: list.rows.filter((row) => !keys.has(row.key)) });
  }
  // A list's rows are parsed where they go, so that they get the
  // namespace of the list's parent, as the page's parser gave the others.
  for (const { list, next } of plans) {
    const fresh = next.filter((n) => !n.kept);
    if (fresh.length === 0) continue;
    const parent = parentNode(list.anchor);
    if (localName(parent) === "table" && get(parent, "namespaceURI") === htmlNamespace && fresh.some((n) => !tableSections.has(tagOf(n.row.html)))) return null;
    const nodes = env.parse(fresh.map((n) => n.row.html).join(""), parent);
    const like = list.rows[0]?.node ?? null;
    if (nodes.length !== fresh.length || fresh.some((n, i) => !isRow(nodes[i], n.row.html, n.old?.node ?? like))) return null;
    fresh.forEach((n, i) => (n.node = nodes[i]));
  }
  const outside = b.skeleton !== record.skeleton || !sameEntries(b.live, record.live, eq);
  const skeleton = outside ? env.parse(b.skeleton) : null;
  const focus = focusIn(env.start, env.end);
  // What a select around a list, and the radio buttons, show is read before
  // anything changes.
  const fresh = plans.flatMap(({ next }) => next.filter((n) => !n.kept).map((n) => n.node));
  const olds = plans.flatMap(({ next, removed }) => [...removed, ...next.filter((n) => !n.kept && n.old !== undefined).map((n) => n.old)].map((row) => row.node));
  const settled = [...record.lists.map((list) => settling(parentNode(list.anchor))), settlingRadios(parentNode(env.start), olds, [...fresh, ...(skeleton ?? [])])];
  try {
    if (outside && !reshape(record, b, skeleton, env)) return null;
    show(record, plans, settled, env);
  } finally {
    restoreFocus(focus);
  }
  Object.assign(record, { skeleton: b.skeleton, live: b.live });
  return { outside, rows: plans.flatMap(({ next }) => next.filter((n) => !n.kept).map((n) => n.node)) };
};

/**
 * reshape shows the skeleton of the render b, parsed as nodes, around the
 * recorded lists, whose rows the morph does not see (opaque): the bindings
 * outside rows stop, the skeleton is morphed into the region, and, when
 * every list's comments stayed around its rows in the region and the lists
 * kept their order (the morph may move an element with a list inside, and
 * the render's lists pair with the record's by order), its bindings are
 * made anew under a new owner and it returns true.
 */
const reshape = (record, b, nodes, env) => {
  const { ctx, start, end } = env;
  const ends = new Map(record.lists.map((list) => [list.anchor, list.end]));
  record.outside.dispose();
  morph(parentNode(start), start, end, nodes, { ...env.options, opaque: (node) => ends.get(node) });
  const inPlace = ({ anchor, end: close, rows }) => {
    let node = anchor;
    for (const row of rows) if ((node = nextSibling(node)) !== row.node) return false;
    return nextSibling(node) === close && isComment(anchor, `ts%r ${ctx.token} `) && isComment(close, `/ts%r ${ctx.token}`) && call(parentNode(start), "contains", anchor);
  };
  const inOrder = record.lists.every((list, k) => k === 0 || precedes(record.lists[k - 1].end, list.anchor));
  if (!record.lists.every(inPlace) || !inOrder) return false;
  record.outside = createOwner(ctx.signals, record.content);
  env.walk(nextSibling(start), end, { ...ctx, owner: record.outside, live: b.live, rows: { ends } });
  return true;
};

/**
 * show makes the DOM of each planned list its rows, then binds the rows that
 * are new or changed under owners of their own. A select around a list, and
 * the radio buttons, are settled as after a morph (morphChoice.js), once every
 * list has its rows: settled are the functions that do.
 */
const show = (record, plans, settled, env) => {
  const { ctx } = env;
  for (const { list, next, removed } of plans) {
    const parent = parentNode(list.anchor);
    for (const row of removed) {
      row.owner.dispose();
      removeChild(parent, row.node);
    }
    for (const n of next) if (n.kept) n.node = n.old.node;
    // A changed row is morphed between its siblings, in document order.
    const changed = new Map(next.filter((n) => !n.kept && n.old !== undefined).map((n) => [n.old.node, n]));
    for (let before = list.anchor; changed.size > 0; before = nextSibling(before)) {
      const node = nextSibling(before);
      check(node !== list.end, "a list's rows are not as recorded");
      const n = changed.get(node);
      if (n === undefined) continue;
      changed.delete(node);
      n.old.owner.dispose();
      morphChildren(parent, before, nextSibling(node), [n.node], env.options);
      n.node = nextSibling(before);
    }
    let at = nextSibling(list.anchor);
    for (const n of next) {
      if (n.node === at) at = nextSibling(at);
      else if (n.old !== undefined) moveBefore(parent, n.node, at);
      else insertBefore(parent, n.node, at);
    }
    check(at === list.end, "a list's rows are not as recorded");
  }
  for (const settle of settled) settle?.();
  for (const { list, next } of plans) {
    list.rows = next.map(({ row, old, kept, node }) => {
      if (kept) return old;
      const owner = bindRow(node, keyOf(node) === row.key ? row.key : null, row.live, record.content, ctx, env.walk);
      return { node, owner, key: row.key, html: row.html, live: row.live };
    });
  }
};
