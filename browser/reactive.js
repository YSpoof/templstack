// Reactive core: signals hold values, computeds derive values from them, and
// effects run when what they read changes. Owners group the effects and
// listeners of one part of the page so they can be released together.
//
// Changes propagate in two steps. A write marks its readers stale at once:
// direct readers dirty, readers further down "check". The work happens in
// one flush per microtask, where each scheduled effect first brings the
// computeds it read up to date and runs only if one of them really changed.
// So a computed whose value stays the same does not re-run its readers, and
// a computed read by many bindings evaluates once per change.
//
// The functions of the page's effects run after the bindings: within one
// update every scheduled binding is brought up to date first, then the
// deferred tasks (afterBindings) run in the order their before() gives (the
// runtime's: document order). What one writes is brought to the bindings
// before the next runs; the run limit counts each node's runs over all
// rounds.
//
// A write may be one attempted: the code that made it reads it back, and it
// is taken back before anything on the page shows it (attempt).

/**
 * An effect that keeps scheduling itself would hang the page; it is stopped
 * after this many runs in one flush.
 */
export const runLimit = 100;

const clean = 0;
const check = 1; // a computed it read may have changed
const dirty = 2; // something it read changed

let running = null; // the computed or effect whose reads are being tracked
let nextId = 0; // creation order of effects
const pending = new Set(); // effects scheduled for the next flush
const deferred = new Set(); // tasks to run once the bindings are up to date
let flushQueued = false;

/**
 * track records that the running computation read source.
 */
const track = (source) => {
  if (running === null) return;
  source.attempted?.add(running);
  source.subscribers.add(running);
  running.sources.add(source);
};

const unsubscribe = (node) => {
  for (const source of node.sources) source.subscribers.delete(node);
  node.sources.clear();
};

/**
 * mark tells node that something it read may have changed. A computed passes
 * "check" on to its own readers; only pulling it shows whether it changed.
 */
const mark = (node, state) => {
  const was = node.state;
  if (was >= state) return;
  node.state = state;
  if (was !== clean) return; // already passed on
  if (node.kind === "effect") schedule(node);
  else for (const reader of node.subscribers) mark(reader, check);
};

/**
 * refresh brings node up to date: a computed is evaluated again and an
 * effect runs, but only when one of their sources really changed.
 */
const refresh = (node) => {
  if (node.state === check) {
    for (const source of node.sources) {
      if (source.kind === "computed") refresh(source);
      else if (source.attempted) node.state = dirty;
      if (node.state === dirty) break;
    }
    if (node.state === check) node.state = clean;
  }
  if (node.state === dirty) node.update();
};

/**
 * readAs runs fn with reader as the computation whose reads are tracked
 * (null: none).
 */
const readAs = (reader, fn) => {
  const outer = running;
  running = reader;
  try {
    return fn();
  } finally {
    running = outer;
  }
};

/**
 * runTracked runs fn with node as the reader, after dropping node's previous
 * sources: a value read only in a branch no longer taken stops counting.
 */
const runTracked = (node, fn) => {
  unsubscribe(node);
  return readAs(node, fn);
};

/**
 * untracked runs fn without recording its reads.
 */
export const untracked = (fn) => readAs(null, fn);

/**
 * bookkeeping writes the runtime's own state of a request (a call, a shard
 * request, a form's submission): not a read of an effect it starts in.
 */
export const bookkeeping = (fn) => untracked(fn);

/**
 * canonical writes a value as tagged data: a struct's fields in name order,
 * so two decodes of equal data, or a struct built anew from the same values,
 * compare equal. Anything that is not a value of the reactive vocabulary
 * throws.
 */
const canonical = (v) => {
  switch (typeof v) {
    case "bigint":
      return ["i", v.toString()];
    case "number":
      return ["f", Object.is(v, -0) ? "-0" : String(v)];
    case "string":
      return ["t", v];
    case "boolean":
      return ["b", v];
  }
  if (v === null) return null; // a nil optional value
  if (Array.isArray(v)) return ["[", ...v.map(canonical)];
  const proto = v === null || typeof v !== "object" ? undefined : Object.getPrototypeOf(v);
  if (proto !== Object.prototype && proto !== null) throw new Error("not a value");
  return ["{", ...Object.keys(v).sort().map((name) => [name, canonical(v[name])])];
};

/**
 * sameValue reports whether two values are equal: primitives by Object.is,
 * structs and slices by content. Translated code makes a new object for
 * every change, so equal content means no change.
 */
export const sameValue = (a, b) => {
  if (Object.is(a, b)) return true;
  if (typeof a !== "object" || typeof b !== "object" || a === null || b === null) return false;
  try {
    return JSON.stringify(canonical(a)) === JSON.stringify(canonical(b));
  } catch {
    return false;
  }
};

const nodeOf = new WeakMap(); // signal -> its node

const notify = (node) => {
  for (const reader of node.subscribers) mark(reader, dirty);
};

/**
 * A signal shows its value, or the newest of its optimistic layers
 * (add-optimistic): get() reads what it shows, value() its value, each
 * tracked on a node of its own. A layer is an entry { run, value }, owned by
 * the run of the handler or Effect function that set it; set() writes the
 * value under the layers.
 */
export const signal = (initial) => {
  let value = initial;
  const node = { kind: "signal", subscribers: new Set(), layers: [], attempted: null }; // what it shows
  const base = { kind: "signal", subscribers: new Set(), attempted: null }; // its value
  const shown = () => (node.layers.length > 0 ? node.layers.at(-1).value : value);
  // relayer replaces the layers; the readers of what it shows run when
  // that changed.
  node.relayer = (layers) => {
    const before = shown();
    node.layers = layers;
    if (!sameValue(before, shown())) notify(node);
  };
  // attempt and takeBack: see below. Readers are told to check, which finds
  // no change once the value is back.
  let before;
  const nodes = () => (node.layers.length === 0 ? [base, node] : [base]);
  node.attempt = (next) => {
    if (base.attempted === null) {
      before = value;
      node.attempted = base.attempted = new Set();
      attempting.add(node);
    }
    value = next;
    for (const { subscribers } of nodes()) for (const reader of subscribers) mark(reader, check);
  };
  node.takeBack = () => {
    if (base.attempted === null) return undefined;
    const tried = value;
    value = before;
    const readers = base.attempted;
    node.attempted = base.attempted = null;
    attempting.delete(node);
    for (const reader of readers) if (reader.kind === "computed") mark(reader, dirty);
    return tried;
  };
  node.settled = () => {
    track(base);
    return base.attempted === null ? value : before;
  };
  const s = {
    get() {
      track(node);
      return shown();
    },
    value() {
      track(base);
      return value;
    },
    set(next) {
      node.takeBack();
      if (sameValue(value, next)) return;
      value = next;
      notify(base);
      if (node.layers.length === 0) notify(node);
    },
    /**
     * optimistic shows next over the value until run ends; a run that sets
     * the signal again replaces its layer and makes it the newest.
     */
    optimistic(next, run) {
      if (!runs.has(run)) throw new Error("SetOptimistic works only in an event handler or an Effect function");
      run.signals.add(s);
      layeredRuns.add(run);
      node.relayer([...node.layers.filter((layer) => layer.run !== run), { run, value: next }]);
    },
  };
  nodeOf.set(s, node);
  return s;
};

/**
 * attempt gives signal s the value next for the code running now alone:
 * what it reads until takeBack(s) sees next, through computeds too, and no
 * effect sees next. takeBack gives s its value back, as set does first; a
 * caller takes it back beforeBindings. An effect that reads a computed that
 * code read meanwhile runs once more, with the values it had: the computed
 * kept no value but the one of next, so its old one is a change. An
 * Effect's function is not called for it (effectMarker.js compares).
 */
export const attempt = (s, next) => nodeOf.get(s).attempt(next);
export const takeBack = (s) => nodeOf.get(s).takeBack();

/**
 * settled reads the value of signal s, under its layers and under a value
 * only attempted: what the page on screen stands for. Everything the runtime
 * itself does with a signal's value reads it so: an address, a request, what
 * a swap keeps.
 */
export const settled = (s) => nodeOf.get(s).settled();

/**
 * beneath runs fn, code of the application that is not the code that
 * attempted (another handler, a leave guard's condition, a leave handler),
 * which the latter's call caused: it sees the settled values, and may
 * attempt its own. What was attempted before is again so after it.
 */
export const beneath = (fn) => {
  const tried = [...attempting].map((node) => [node, node.takeBack()]);
  try {
    return fn();
  } finally {
    for (const [node, next] of tried) node.attempt(next);
  }
};
const attempting = new Set(); // the nodes of the signals with a value attempted

const runs = new WeakSet();
const layeredRuns = new Set(); // the runs with a layer on some signal

/**
 * createRun returns a run: one invocation of a handler or execution of an
 * Effect function, which owns the layers it sets.
 */
export const createRun = () => {
  const run = { signals: new Set() };
  runs.add(run);
  return run;
};

/**
 * endRun removes the layers of run from every signal it set.
 */
export const endRun = (run) => {
  for (const s of run.signals) {
    const node = nodeOf.get(s);
    node.relayer(node.layers.filter((layer) => layer.run !== run));
  }
  run.signals.clear();
  layeredRuns.delete(run);
};

/**
 * endLayeredRuns removes the layers of every run.
 */
export const endLayeredRuns = () => {
  for (const run of [...layeredRuns]) endRun(run);
};

/**
 * clearLayers removes every layer of signal s.
 */
export const clearLayers = (s) => nodeOf.get(s).relayer([]);

/**
 * hasLayers reports whether signal s shows an optimistic layer.
 */
export const hasLayers = (s) => nodeOf.get(s).layers.length > 0;

/**
 * reads reports whether the computation running now has read a node for
 * which wanted is true, directly or through computeds.
 */
const reads = (wanted) => {
  const visited = new Set();
  const visit = (node) => {
    for (const source of node.sources) {
      if (wanted(source)) return true;
      if (source.kind === "computed" && !visited.has(source)) {
        visited.add(source);
        if (visit(source)) return true;
      }
    }
    return false;
  };
  return running !== null && visit(running);
};

/**
 * readsAny reports whether the computation running now has read one of the
 * signals in targets, directly or through computeds.
 */
export const readsAny = (targets) => {
  const wanted = new Set(Array.from(targets, (s) => nodeOf.get(s)));
  return reads((node) => wanted.has(node));
};

/**
 * runtimeState marks signal s as the runtime's own state of a page (a
 * form's, a procedure's, a shard's), which only the browser knows: the
 * server renders it at rest, the value s is made with. It returns s.
 */
const runtimeNodes = new WeakMap(); // node -> [signal, its value at rest]
export const runtimeState = (s) => {
  runtimeNodes.set(nodeOf.get(s), [s, untracked(() => s.get())]);
  return s;
};

/**
 * readsRuntimeState reports whether the computation running now has read a
 * signal of runtimeState, directly or through computeds; with moved, only
 * one whose value is no longer its value at rest.
 */
export const readsRuntimeState = (moved = false) =>
  reads((node) => {
    const entry = runtimeNodes.get(node);
    return entry !== undefined && (!moved || !sameValue(untracked(() => entry[0].get()), entry[1]));
  });

/**
 * storedState marks signal s as a storage signal (storageState.js), whose
 * value the browser read from storage: the server rendered its initial
 * value. It returns s.
 */
const storedNodes = new WeakSet();
export const storedState = (s) => {
  storedNodes.add(nodeOf.get(s));
  return s;
};

/** isStored reports whether s is a storage signal (storedState). */
export const isStored = (s) => storedNodes.has(nodeOf.get(s));

/**
 * readsUnrendered reports whether the computation running now has read,
 * directly or through computeds, a value the server did not render: a
 * signal that shows an optimistic layer, or one of storedState.
 */
export const readsUnrendered = () => reads((node) => node.layers?.length > 0 || storedNodes.has(node));

/**
 * NotYet is what a read of a resource whose answer has not arrived throws
 * (resource.js): the run stops where it is, keeps what it shows, reports
 * nothing, and runs again when the answer lands, since the reads made
 * before the throw stay tracked. force() asks for that answer even when no
 * binding shows the value: a handler's read needs it for its next run.
 * effect and computed here let it pass silently; any other caller that
 * catches the errors of translated functions must too (isNotYet).
 */
export class NotYet {
  message = "templstack: waiting for a resource's answer";
  constructor(force) {
    this.force = force;
  }
}

/** isNotYet reports whether error is a NotYet. */
export const isNotYet = (error) => error instanceof NotYet;

/**
 * stoppedWaiting handles a NotYet that stopped code that runs once, not
 * again on landing (a handler, a ui.After function): it asks for the value,
 * so the next run finds it, and tells the author once per label: a value
 * shown only through a derived value is not there yet when nothing else
 * asked for it.
 */
const warned = new Set();
export const stoppedWaiting = (label, error) => {
  error.force();
  if (warned.has(label)) return;
  warned.add(label);
  console.warn(`templstack: ${label} stopped: a value it read is still waiting for a resource; read the resource in the handler (res.Get) or show the value on the page`);
};

/**
 * observed reports whether signal s is read by a live effect, directly or
 * through computeds: a computed that no effect reads any more keeps its
 * sources, but shows nothing.
 */
export const observed = (s) => {
  const visited = new Set();
  const live = (node) => {
    for (const reader of node.subscribers) {
      if (reader.kind === "effect") return true;
      if (!visited.has(reader)) {
        visited.add(reader);
        if (live(reader)) return true;
      }
    }
    return false;
  };
  return live(nodeOf.get(s));
};

/**
 * computed returns a value derived by fn, with get() only. It is lazy: fn
 * runs on the first read and again only after something it read changed. A
 * computed that throws is reported and keeps its last value. label names it
 * in reports. One that throws a NotYet keeps its last value silently; before
 * its first value, its get() throws that NotYet too, so its readers wait with it
 * instead of reading undefined.
 */
export const computed = (fn, label = "computed") => {
  let value;
  let computing = false;
  let had = false; // fn gave a value once
  let waiting = null; // the NotYet fn threw before it gave a value
  const node = {
    kind: "computed",
    state: dirty,
    sources: new Set(),
    subscribers: new Set(),
    update() {
      node.state = clean;
      computing = true;
      try {
        const next = runTracked(node, fn);
        const waited = waiting !== null;
        had = true;
        waiting = null;
        if (!waited && sameValue(next, value)) return;
        value = next;
        for (const reader of node.subscribers) if (reader.state === check) reader.state = dirty;
      } catch (error) {
        if (!isNotYet(error)) console.error(`templstack: ${label} failed`, error);
        else if (!had) waiting = error;
      } finally {
        computing = false;
      }
    },
  };
  return {
    get() {
      if (computing) throw new Error(`${label} reads itself`);
      refresh(node);
      track(node);
      if (waiting !== null) throw waiting;
      return value;
    },
  };
};

/**
 * effect runs fn now and again whenever a value it read in its last run
 * changes. label names it in error reports. It returns stop: after stop the
 * effect never runs again. A run that throws a NotYet ends silently.
 */
export const effect = (fn, label = "effect") => {
  live++;
  const node = {
    kind: "effect",
    id: nextId++,
    state: dirty,
    sources: new Set(),
    stopped: false,
    update() {
      node.state = clean;
      if (node.stopped) return;
      try {
        runTracked(node, fn);
      } catch (error) {
        if (!isNotYet(error)) console.error(`templstack: ${label} failed`, error);
      }
      // An effect that stopped itself must not keep what it read meanwhile.
      if (node.stopped) unsubscribe(node);
    },
    label,
  };
  node.update();
  return () => {
    if (!node.stopped) live--;
    node.stopped = true;
    unsubscribe(node);
    pending.delete(node);
  };
};

/**
 * liveEffects returns the number of effects not stopped, for tests that
 * check that a released part of the page leaves none behind.
 */
let live = 0;
export const liveEffects = () => live;

/**
 * Writes are collected until the current task's synchronous code is done, so
 * several writes in one handler lead to one run of each affected effect.
 */
const schedule = (node) => {
  pending.add(node);
  queueFlush();
};

const queueFlush = () => {
  if (flushQueued) return;
  flushQueued = true;
  queueMicrotask(flush);
};

const byCreation = (a, b) => a.id - b.id;

/**
 * afterBindings runs task.run() in the current update once every scheduled
 * binding is up to date, ordered among the other tasks by task.before(other).
 * A task asked for twice in one round runs once.
 */
export const afterBindings = (task) => {
  if (!deferred.has(task)) {
    deferred.add(task);
    added = true;
  }
  queueFlush();
};
let added = false; // a task was deferred since the last sort

const byPosition = (a, b) => (a.before(b) ? -1 : 1);

/**
 * flush runs the scheduled effects in rounds, each round in creation order.
 * An effect scheduled again after its turn runs in a later round. Once none
 * is left, the deferred tasks run in their order, sorted once per round and
 * again only when a task was added meanwhile. After each one, what it wrote
 * brings the bindings and the values of the tasks not yet run up to date
 * first, so a later task runs once, with the latest value. A task asked for
 * again after it ran waits for the next round.
 * Whatever throws, a later write queues a flush again.
 */
const flush = () => {
  try {
    const runs = new Map();
    for (;;) {
      runBindings(runs);
      if (deferred.size === 0) break;
      const ran = new Set();
      let order = [];
      added = true;
      for (;;) {
        if (added) {
          order = [...deferred].filter((task) => !ran.has(task)).sort(byPosition);
          added = false;
        }
        const task = order.shift();
        if (task === undefined) break;
        deferred.delete(task);
        ran.add(task);
        try {
          task.run();
        } catch (error) {
          console.error("templstack: an effect failed", error);
        }
        runBindings(runs);
      }
    }
  } finally {
    flushQueued = false;
    for (const fn of [...flushed.splice(0), ...watchers]) {
      try {
        fn();
      } catch (error) {
        console.error("templstack: a task after an update failed", error);
      }
    }
  }
};

/** onUpdate runs fn after each update, for as long as the document lives. */
const watchers = new Set();
export const onUpdate = (fn) => watchers.add(fn);

/**
 * beforeBindings runs fn once, before the next binding or effect runs, in
 * the update under way or the next. runFirst runs what it was given now.
 */
const first = [];
export const beforeBindings = (fn) => {
  first.push(fn);
  queueFlush();
};
export const runFirst = () => {
  while (first.length > 0) for (const fn of first.splice(0)) fn();
};

/**
 * whenFlushed runs fn once the current update, or the next one, is over:
 * every binding and deferred task has run.
 */
const flushed = [];
export const whenFlushed = (fn) => {
  flushed.push(fn);
  queueFlush();
};

const runBindings = (runs) => {
  for (;;) {
    runFirst();
    if (pending.size === 0) return;
    for (const node of [...pending].sort(byCreation)) {
      runFirst();
      pending.delete(node);
      const count = (runs.get(node) ?? 0) + 1;
      runs.set(node, count);
      if (count <= runLimit) refresh(node);
      else {
        // Dropped for this flush; a later change schedules it again. A
        // computed it read is brought up to date first: left stale, it would
        // pass no later change on, and the effect would never run again.
        for (const source of node.sources) if (source.kind === "computed") refresh(source);
        node.state = clean;
        if (count === runLimit + 1) {
          console.error(`templstack: ${node.label} ran ${runLimit} times in one update and was stopped`);
        }
      }
    }
  }
};

/**
 * createOwner returns the owner of the bindings of one part of the page.
 * dispose stops its effects, removes its listeners and disposes its child
 * owners, so a replaced part leaves nothing running. Signals stay: another
 * part may share them. parent is the owner it is a child of (null for
 * none), which within reads.
 */
export const createOwner = (signals, parent = null) => {
  const cleanups = new Set();
  let detach = null;
  const owner = {
    signals,
    parent,
    disposed: false,
    /**
     * onDispose runs fn when the owner is disposed, at once if it is already.
     */
    onDispose(fn) {
      if (owner.disposed) fn();
      else cleanups.add(fn);
      return () => cleanups.delete(fn);
    },
    dispose() {
      if (owner.disposed) return;
      owner.disposed = true;
      for (const fn of cleanups) fn();
      cleanups.clear();
      detach?.(); // the parent need not keep a disposed child
    },
  };
  detach = parent?.onDispose(owner.dispose) ?? null;
  return owner;
};

/**
 * within reports whether owner is scope or one of its descendants.
 */
export const within = (owner, scope) => {
  for (let o = owner; o !== null && o !== undefined; o = o.parent) if (o === scope) return true;
  return false;
};
