// The signal table of a page or shard answer (add-signal-table): the server
// writes each signal, derived value and form that the render's markers
// capture once, in the comment
//
//   <!--ts= TOKEN {"s":[ENTRY,...],"f":[[NAME,ERRORS],...],"m":[MODULE,...],"r":[RESULT,...]}-->
//
// (m names the code modules the markers' expressions are in: code.js; r
// holds the results of the resources the render's browser reads, each
// [NAME, ARGS, TYPE, VALUE]: resource.js; l the generations of the live
// resources among them, each [NAME, GEN]; v, in development only, the
// page's view: blockPage.js; d the descriptors of the forms a render in
// the browser writes, each [NAME, MULTIPART, LIMIT, FIELDS, SENSITIVE,
// SHARDS, RESOURCES]: formRender.js; u the application's words for a file
// of a direct form that could not be uploaded, each [FORM, FIELD, TEXT]:
// form.js; o the failed submission a 422 page
// shows, [[NAME, KEY, TEXTS, INPUT]]: form.js; k, on a render that has a
// render key, each State of the page region, [ID, TYPE, SITE, KEYS]:
// regionState.js), and
// the markers refer to them, a signal or derived value as [id], a form
// by its name, an instance of a form with a key (ui.Form.At) as [NAME, KEY],
// whose entry is [NAME, KEY, ERRORS]. A page holds its table before the body's end tag, a shard
// answer at its end. Only a table with the render's token counts, the last
// one; it is checked whole here, and its entries are decoded by wire.js and
// form.js on every reference. A render without a table (ui.NewContext)
// writes its captures inline, which wire.js reads as before.

import { call, commentNode, nodeType, ownerDocument, parentNode, removeChild } from "./dom.js";

const documentNode = 9;
const containers = new Set([1, 9, 11]); // element, document, fragment
const showComment = 0x80; // NodeFilter.SHOW_COMMENT

/**
 * A signal's identity, the server's forms (parseSignalID in ui/shardserve.go):
 * an integer from 0 to 2^53-1 outside every shard and the page region,
 * "INSTANCE:n" inside a shard, "0:n" inside the page region (region.js).
 * A shard instance is its place among the shards of each level: 1, 2.1,
 * ..., after "0." in the page region: 0.1, 0.2.1, ...
 */
const scopedForm = /^(0|(0\.)?[1-9][0-9]{0,5}(\.[1-9][0-9]{0,5}){0,7}):(0|[1-9][0-9]{0,8})$/;
export const isIdentity = (id) => (Number.isSafeInteger(id) && id >= 0) || (typeof id === "string" && scopedForm.test(id));

/** quiet holds the errors already reported for their root, which the binding that meets one does not report again. */
const quiet = new WeakSet();

/**
 * reportSkipped reports a binding skipped with error, unless the error is
 * one the signal table reported once for its root already.
 */
export const reportSkipped = (text, error) => {
  if (!quiet.has(error)) console.error(text, error);
};

/**
 * lastTable returns the last comment, in document order, under the nodes
 * given (searched from the end, their subtrees included) whose text starts
 * with prefix, or null. A subtree is searched by a tree walker that shows
 * comments only, from its last one back: the browser steps over the other
 * nodes, so a page without a table costs no step in script per node. The
 * walker is the runtime's own object, not page content: its members are
 * read directly.
 */
const lastTable = (nodes, prefix) => {
  for (let i = nodes.length - 1; i >= 0; i--) {
    const node = nodes[i];
    const type = nodeType(node);
    if (type === commentNode && node.data.startsWith(prefix)) return node;
    if (!containers.has(type)) continue;
    const walker = call(type === documentNode ? node : ownerDocument(node), "createTreeWalker", node, showComment);
    for (let found = walker.lastChild(); found !== null; found = walker.previousSibling()) {
      if (found.data.startsWith(prefix)) return found;
    }
  }
  return null;
};

/**
 * isReference reports whether entry is a reference to a table entry, [id].
 */
export const isReference = (entry) => Array.isArray(entry) && entry.length === 1;

/** isSignalEntry reports whether entry has the shape of a signal entry, [id, TYPE, value] or with a binding. */
const isSignalEntry = (e) => (e.length === 3 || e.length === 4) && typeof e[1] === "string" && e[1] !== "=";

/** isDerivedEntry reports whether entry has the shape of a derived entry, [id, "=", REF, PAYLOAD]. */
const isDerivedEntry = (e) => e.length === 4 && e[1] === "=" && typeof e[2] === "string" && Array.isArray(e[3]);

/** isMapOf reports whether v is an object, not an array, whose values all pass ok. */
const isMapOf = (v, ok) => v !== null && typeof v === "object" && !Array.isArray(v) && Object.values(v).every(ok);

/** isErrorMap reports whether v is an object whose values are strings. */
const isErrorMap = (v) => isMapOf(v, (m) => typeof m === "string");

/** isName reports whether v can be a form's name or an instance's key: a string that is not empty. */
export const isName = (v) => typeof v === "string" && v !== "";

/**
 * instanceKey returns the key of a form instance in a page's maps: the name
 * for the form itself (key ""), else [NAME, KEY] as JSON, which no name
 * can be.
 */
export const instanceKey = (name, key) => (key === "" ? name : JSON.stringify([name, key]));

/**
 * formParts returns [NAME, KEY, ERRORS] of a form entry, [NAME, ERRORS] or
 * [NAME, KEY, ERRORS], KEY "" for the form itself, or null for anything else.
 * ERRORS is not checked.
 */
export const formParts = (e) => {
  if (!Array.isArray(e) || !isName(e[0])) return null;
  if (e.length === 2) return [e[0], "", e[1]];
  return e.length === 3 && isName(e[1]) ? e : null;
};

/**
 * isCodeName reports whether name can name a code module (code.js): code-,
 * 24 lowercase hexadecimal digits, .js.
 */
export const isCodeName = (name) => typeof name === "string" && /^code-[0-9a-f]{24}\.js$/.test(name);

/**
 * isViewName reports whether name can name a page's view module
 * (blockPage.js): view-, 24 lowercase hexadecimal digits, .js.
 */
export const isViewName = (name) => typeof name === "string" && /^view-[0-9a-f]{24}\.js$/.test(name);

/**
 * sorted returns an encoded value with the keys of every object in sorted
 * order: the server writes a struct's fields in declaration order, the
 * translated code builds objects in any.
 */
const sorted = (v) => {
  if (Array.isArray(v)) return v.map(sorted);
  if (v !== null && typeof v === "object") return Object.fromEntries(Object.keys(v).sort().map((name) => [name, sorted(v[name])]));
  return v;
};

/**
 * keyOf returns the key of an encoded argument array of a resource read
 * (resource.js). The codec writes
 * each number and string in one canonical form on both sides, so the
 * browser's key of a set equals the key of the server's ARGS for the same
 * values; were they to differ, the set would cost one request, never a
 * wrong value.
 */
export const keyOf = (args) => JSON.stringify(sorted(args));

/** setOf names a set of resource name: its arguments' key (keyOf). */
export const setOf = (name, args) => JSON.stringify([name, keyOf(args)]);

/**
 * isResourceEntry reports whether e has the shape of a resource result,
 * [NAME, ARGS, TYPE, VALUE]: a name, an argument array and a type.
 */
const isResourceEntry = (e) => Array.isArray(e) && e.length === 4 && isName(e[0]) && Array.isArray(e[1]) && typeof e[2] === "string";

/**
 * checkResources checks entries, resource results: each well formed, each
 * name and arguments (keyOf) once. It returns entries.
 */
const checkResources = (entries) => {
  const sets = new Set();
  for (const entry of entries) {
    if (!isResourceEntry(entry)) throw new Error(`malformed resource entry ${JSON.stringify(entry)}`);
    const set = setOf(entry[0], entry[1]);
    if (sets.has(set)) throw new Error(`resource set ${set} twice`);
    sets.add(set);
  }
  return entries;
};

/**
 * checkLive reads member l, the generations of the live resources whose
 * results member r holds, read before they ran: each [NAME, GEN], a name
 * once, GEN a whole number from 0 to 2^53 - 1. It returns a map of name to
 * generation.
 */
const checkLive = (entries) => {
  const live = new Map();
  for (const entry of entries) {
    const ok = Array.isArray(entry) && entry.length === 2 && isName(entry[0]) && Number.isSafeInteger(entry[1]) && entry[1] >= 0;
    if (!ok) throw new Error(`malformed live generation ${JSON.stringify(entry)}`);
    if (live.has(entry[0])) throw new Error(`live generation of ${JSON.stringify(entry[0])} twice`);
    live.set(entry[0], entry[1]);
  }
  return live;
};

/**
 * checkKeep reads member k, each State of the page region in render order:
 * [ID, TYPE, SITE, KEYS], an identity "0:N" once, a type, the place of its
 * call ("" for none), KEYS the keys of URL state its seed reads or null for
 * a seed of no known keys. It returns [{ id, typeText, site, keys }], or
 * null without the member.
 */
const checkKeep = (entries) => {
  if (entries === undefined) return null;
  const ids = new Set();
  return entries.map((entry) => {
    const ok = Array.isArray(entry) && entry.length === 4 && isIdentity(entry[0]) && /^0:/.test(entry[0]) && !ids.has(entry[0]) && typeof entry[1] === "string" && entry[1] !== "" && typeof entry[2] === "string";
    if (!ok || (entry[3] !== null && !(Array.isArray(entry[3]) && entry[3].every((key) => typeof key === "string")))) throw new Error(`malformed State entry ${JSON.stringify(entry)}`);
    ids.add(entry[0]);
    return { id: entry[0], typeText: entry[1], site: entry[2], keys: entry[3] };
  });
};

/**
 * parseView reads member v, the page's view, which the server writes in
 * development for a page that has one: [FILE, PAYLOAD, READS], the name of
 * the view's module, the payload of its captures as a marker's, and the
 * results of every resource read of the page region's render, as member r
 * holds them. It returns { file, payload, reads }.
 */
const parseView = (v) => {
  if (v.length !== 3 || !isViewName(v[0]) || !Array.isArray(v[1]) || !Array.isArray(v[2])) throw new Error(`malformed page view ${JSON.stringify(v)}`);
  return { file: v[0], payload: v[1], reads: checkResources(v[2]) };
};

/** isNames reports whether v is null or an array of strings. */
const isNames = (v) => v === null || (Array.isArray(v) && v.every((name) => typeof name === "string"));

/**
 * parseDescriptors reads member d, the descriptors of forms, [NAME,
 * MULTIPART, LIMIT, FIELDS, SENSITIVE, SHARDS, RESOURCES] each: a name, a
 * bool, a whole number from 0, and null or an array of strings for each
 * list, then TIMELIMIT for a form declared with ui.TimeLimit, whole
 * milliseconds up to 2^31-1, 0 for none (policy.js isTimeLimit, written
 * again here: this module imports no policy), or that or null for the
 * default, then ACTION for a form declared with ui.Action (formMarker.js
 * isFixedAction, written again here: a path of the page's origin), then
 * HOOKLIMIT for a form whose direct uploads declare one, as TIMELIMIT,
 * after a TIMELIMIT or null and an ACTION or null; each name once. It
 * returns them by name.
 */
const isDescriptorLimit = (ms) => Number.isInteger(ms) && ms >= 0 && ms <= 2 ** 31 - 1;
const isDescriptorAction = (a) => typeof a === "string" && a.length <= 4096 && /^\/(?!\/)[!-~]*$/.test(a) && !/[\\#]/.test(a);
const parseDescriptors = (entries) => {
  const byName = new Map();
  for (const d of entries) {
    const acted = (d?.[7] === null || isDescriptorLimit(d?.[7])) && isDescriptorAction(d?.[8]);
    const hooked = (d?.[7] === null || isDescriptorLimit(d?.[7])) && (d?.[8] === null || isDescriptorAction(d?.[8])) && isDescriptorLimit(d?.[9]);
    const sized = Array.isArray(d) && (d.length === 7 || (d.length === 8 && isDescriptorLimit(d[7])) || (d.length === 9 && acted) || (d.length === 10 && hooked));
    const ok = sized && isName(d[0]) && typeof d[1] === "boolean" && Number.isSafeInteger(d[2]) && d[2] >= 0 && d.slice(3, 7).every(isNames);
    if (!ok || byName.has(d[0])) throw new Error(`malformed form descriptor ${JSON.stringify(d)}`);
    byName.set(d[0], d);
  }
  return byName;
};

/**
 * parseOutcome reads member o, the failed submission the page shows (the
 * answer to a submission in place holds it too, formExchange.js answerOf): at
 * most one [NAME, KEY, TEXTS, INPUT], TEXTS an object of arrays of strings
 * by field path, INPUT an encoded value or null. It returns { name, key,
 * texts, input }, or null without one.
 */
export const parseOutcome = (entries) => {
  if (entries.length === 0) return null;
  const [o] = entries;
  const isTexts = (v) => isMapOf(v, (t) => Array.isArray(t) && t.every((s) => typeof s === "string"));
  if (entries.length !== 1 || !Array.isArray(o) || o.length !== 4 || !isName(o[0]) || typeof o[1] !== "string" || !isTexts(o[2])) throw new Error(`malformed form outcome ${JSON.stringify(entries)}`);
  return { name: o[0], key: o[1], texts: o[2], input: o[3] };
};

/**
 * parseUploads reads member u, the application's words for a file of a
 * direct form that could not be uploaded, [FORM, FIELD, TEXT] each: a
 * form's name, a field and a text, each form's field once (the server's
 * uploadTextsOK). It returns them as a Map by form of Maps by field.
 */
const parseUploads = (entries) => {
  const byForm = new Map();
  for (const e of entries) {
    const ok = Array.isArray(e) && e.length === 3 && isName(e[0]) && typeof e[1] === "string" && e[1] !== "" && typeof e[2] === "string";
    if (!ok || byForm.get(e[0])?.has(e[1])) throw new Error(`malformed upload words ${JSON.stringify(e)}`);
    if (!byForm.has(e[0])) byForm.set(e[0], new Map());
    byForm.get(e[0]).set(e[1], e[2]);
  }
  return byForm;
};

/**
 * parseTable reads the JSON of a table and checks it whole: members s, f,
 * m, r, l, v, d, u, o and k only, arrays; each signal or derived entry well formed, each
 * identity once; each form entry [NAME, ERRORS] or [NAME, KEY, ERRORS], each
 * name and key once, keyed by instanceKey; each code module name well
 * formed; each resource entry well formed, each name and arguments (keyOf)
 * once; the live resources' generations (checkLive); the page's view
 * (parseView), null without one; the forms' descriptors
 * (parseDescriptors); the words of direct uploads (parseUploads); the
 * outcome (parseOutcome); the page region's States
 * (checkKeep). It throws for a
 * table that fails any check. The values are checked when a reference
 * decodes them, against the type the expression expects, and a resource's
 * when the cache is filled.
 */
export const parseTable = (text) => {
  const table = JSON.parse(text);
  if (table === null || typeof table !== "object" || Array.isArray(table)) throw new Error("a signal table is an object");
  for (const member of Object.keys(table)) {
    if (!["s", "f", "m", "r", "l", "v", "d", "u", "o", "k"].includes(member)) throw new Error(`unknown member ${JSON.stringify(member)}`);
    if (!Array.isArray(table[member])) throw new Error(`member ${member} is not an array`);
  }
  const signals = new Map();
  for (const entry of table.s ?? []) {
    const ok = Array.isArray(entry) && isIdentity(entry[0]) && (isSignalEntry(entry) || isDerivedEntry(entry));
    if (!ok) throw new Error(`malformed entry ${JSON.stringify(entry)}`);
    const key = JSON.stringify(entry[0]);
    if (signals.has(key)) throw new Error(`identity ${key} twice`);
    signals.set(key, entry);
  }
  const forms = new Map();
  for (const entry of table.f ?? []) {
    const parts = formParts(entry);
    if (parts === null || !isErrorMap(parts[2])) throw new Error(`malformed form entry ${JSON.stringify(entry)}`);
    const instance = instanceKey(parts[0], parts[1]);
    if (forms.has(instance)) throw new Error(`form ${JSON.stringify(instance)} twice`);
    forms.set(instance, parts[2]);
  }
  const code = table.m ?? [];
  for (const name of code) if (!isCodeName(name)) throw new Error(`malformed code module ${JSON.stringify(name)}`);
  const resources = checkResources(table.r ?? []);
  const live = checkLive(table.l ?? []);
  const view = table.v === undefined ? null : parseView(table.v);
  return { signals, forms, code, resources, live, view, descriptors: parseDescriptors(table.d ?? []), uploads: parseUploads(table.u ?? []), outcome: parseOutcome(table.o ?? []), keep: checkKeep(table.k) };
};

/**
 * tableComment returns the comment of the signal table of a render under
 * nodes, the last one ts= TOKEN of the render's token, or null: none
 * without a token.
 */
const tableComment = (nodes, token) => (token === null ? null : lastTable(nodes, `ts= ${token} `));

/**
 * readTable parses the table in node, the comment tableComment found for
 * token, as parseTable does its text.
 */
const readTable = (node, token) => parseTable(node.data.slice(token.length + 5));

/**
 * codeNames returns the code modules that the signal table of a render
 * under nodes names (member m), found as takeTable finds it, without taking
 * it out; none without a token or a table, and none for a malformed table,
 * which takeTable reports. Only a table whose text holds `"m":[` is parsed
 * for it: the server writes the member so whenever it names a module.
 */
export const codeNames = (nodes, token) => {
  const node = tableComment(nodes, token);
  if (node === null || !node.data.includes('"m":[')) return [];
  try {
    return readTable(node, token).code;
  } catch {
    return [];
  }
};

/**
 * tableStates returns the States of the page region the signal table of a
 * render under nodes names (member k), found as takeTable finds it, without
 * taking it out; null without them.
 */
export const tableStates = (nodes, token) => {
  const node = tableComment(nodes, token);
  try {
    return node === null ? null : readTable(node, token).keep;
  } catch {
    return null; // takeTable reports it
  }
};

/**
 * tableSnapshots returns the snapshots the signal table of a render under
 * nodes declares, key -> [TYPE, VALUE], found as takeTable finds it,
 * without taking it out; none without a table.
 */
export const tableSnapshots = (nodes, token) => {
  const node = tableComment(nodes, token);
  try {
    const entries = node === null ? [] : [...readTable(node, token).signals.values()];
    return new Map(entries.filter((entry) => entry[1] !== "=" && entry[3]?.[0] === "s").map(([, type, value, [, key]]) => [key, [type, value]]));
  } catch {
    return new Map(); // takeTable reports it
  }
};

/**
 * dropTable removes the signal table of token from nodes, a render's parse,
 * where it stands, without reading it, and returns the table's comment
 * (null for none) and nodes without it.
 */
export const dropTable = (nodes, token) => {
  const node = tableComment(nodes, token);
  if (node === null) return [null, nodes];
  const parent = parentNode(node);
  if (parent !== null) removeChild(parent, node);
  return [node, nodes.filter((n) => n !== node)];
};

/**
 * takeTable finds the signal table of a render under nodes, the last
 * comment ts= TOKEN of the render's token, removes it from its parent, and
 * returns the state of the table that the markers of that render resolve
 * their references in, with nodes without the table. Without a token there
 * is none: no marker counts. A table that fails parseTable is refused
 * whole, reported once. A table that is no page's (page false) sets the
 * words of the forms it carries (keepUploads); a page's are adopted once
 * its page is shown (adoptUploads).
 */
export const takeTable = (nodes, token, page = false) => {
  const state = { signals: null, forms: null, resources: null, live: null, view: null, descriptors: null, uploads: null, outcome: null, keep: null, problem: "missing", reported: false };
  const [node, rest] = dropTable(nodes, token);
  if (node === null) return [state, rest];
  try {
    Object.assign(state, readTable(node, token), { problem: null });
    for (const [name, d] of state.descriptors) descriptors.set(name, d);
    if (!page) keepUploads(state);
  } catch (error) {
    state.problem = "malformed";
    state.reported = true;
    console.error("templstack: malformed signal table refused; no marker that refers to it is bound", error);
  }
  return [state, rest];
};

/**
 * descriptors holds the form descriptors of every table taken (member d),
 * by name, for the renders of the page made later: they are static per
 * build, and public.
 */
const descriptors = new Map();

/** formDescriptor returns the descriptor of the form name a table carried, or undefined. */
export const formDescriptor = (name) => descriptors.get(name);

/**
 * uploads holds the words of direct uploads of every table taken (member
 * u), by form, as descriptors are kept: the forms of a later render, a
 * navigation's included, read them.
 */
const uploads = new Map();

/**
 * keepUploads sets, from state, the table of an answer that is no page's
 * (a shard's, a stay's), the words of each form it carries words or a
 * descriptor for to exactly the table's, none clearing them: they are the
 * request's, which may differ from the page's. A form the table carries
 * neither for keeps its words: a shard that places a direct form whose
 * words are the default writes neither, so after a change of language
 * without a page shown the form keeps the page's words.
 */
const keepUploads = (state) => {
  for (const name of new Set([...state.descriptors.keys(), ...state.uploads.keys()])) {
    if (state.uploads.has(name)) uploads.set(name, state.uploads.get(name));
    else uploads.delete(name);
  }
};

/**
 * adoptUploads replaces every form's words with those of state, the table
 * of the page being shown (runtime.js start, startPageRegion), none when it
 * has none: the words are the request's.
 */
export const adoptUploads = (state) => {
  uploads.clear();
  for (const [name, texts] of state.uploads ?? []) uploads.set(name, texts);
};

/**
 * uploadTexts returns the words a table carried for the files of the form
 * name that could not be uploaded, a Map by field, or undefined.
 */
export const uploadTexts = (name) => uploads.get(name);

/** pages holds the table state of each root start bound, for pageTableOf. */
const pages = new WeakMap();

/**
 * pageTable takes the signal table of root, a page or the body a navigation
 * adopted, as takeTable does, and returns its state.
 */
export const pageTable = (root, token) => {
  const [state] = takeTable([root], token, true);
  pages.set(root, state);
  return state;
};

/**
 * pageTableOf returns the state of the table pageTable took for root, so a
 * test sees that it was released after the binding pass.
 */
export const pageTableOf = (root) => pages.get(root);

/**
 * releaseTable drops a table's entries once the binding pass that read it
 * ended: later requests carry live values and need none of them. The live
 * resources' generations (live) stay: they are a few pairs, kept on purpose
 * (signalTable.members.test.mjs).
 */
export const releaseTable = (state) => {
  state.signals = null;
  state.forms = null;
  state.resources = null;
  state.view = null;
  state.descriptors = null;
  state.uploads = null;
  state.outcome = null;
  state.problem = "released";
};

/**
 * unavailable throws for a reference to a table that is missing or was
 * refused; the root reports it once, and its bindings do not.
 */
const unavailable = (state) => {
  if (state.problem === "released") throw new Error("the signal table was released after binding");
  const error = new Error(`the signal table is ${state.problem}`);
  if (!state.reported) {
    state.reported = true;
    if (state.problem === "missing") console.error("templstack: the signal table is missing; no marker that refers to it is bound", error);
  }
  quiet.add(error);
  throw error;
};

/**
 * tableEntry returns the entry of identity id in the table of ctx's
 * render: a signal entry or a derived entry, as written.
 */
export const tableEntry = (ctx, id) => {
  const state = ctx.signalTable;
  if (state === undefined) throw new Error(`reference [${JSON.stringify(id)}] outside a render with a signal table`);
  if (state.problem !== null) unavailable(state);
  const entry = state.signals.get(JSON.stringify(id));
  if (entry === undefined) throw new Error(`identity ${JSON.stringify(id)} has no entry in the signal table`);
  return entry;
};

/**
 * tableForm returns the errors the table of ctx's render holds for the form
 * instance of key, an instanceKey.
 */
export const tableForm = (ctx, key) => {
  const state = ctx.signalTable;
  if (state === undefined) throw new Error(`form ${JSON.stringify(key)} outside a render with a signal table`);
  if (state.problem !== null) unavailable(state);
  const errors = state.forms.get(key);
  if (errors === undefined) throw new Error(`form ${JSON.stringify(key)} has no entry in the signal table`);
  return errors;
};
