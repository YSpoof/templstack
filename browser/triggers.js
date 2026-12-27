// Triggers: handlers that run when an element enters the viewport (visible),
// changes size (size), as time passes (interval), when its page is left in
// place (leave, leave.js), once when it is first bound (mount), or for each
// flash and failure the runtime announces (flash, failure, appEvents.js),
// from the marker data-ts-REF="TOKEN t NAME[/OPTIONS] PAYLOAD". Each
// observer and timer belongs to the element's part of the page; the runs of
// mount, flash and failure, and their ui.After timers, to the page (bind.js).

import { get, has, ownerDocument } from "./dom.js";
import { check } from "./wireValues.js";
import { parseTrigger } from "./options.js";
import { delayed, eventView, reportFailure, startPath } from "./handlers.js";
import { listenOwned } from "./waitingWrites.js";
import { withRun } from "./optimistic.js";
import { addLeave } from "./leave.js";
import { addAnnounced } from "./appEvents.js";
import { timersOf } from "./device.js";

/**
 * observer returns a new observer of the global class name, which calls
 * callback with its entries while owner lives, and disconnects it with
 * owner.
 */
const observer = (name, owner, callback) => {
  const Observer = globalThis[name];
  check(typeof Observer === "function", `this browser has no ${name}`);
  const created = new Observer((entries) => {
    if (!owner.disposed) callback(entries);
  });
  owner.onDispose(() => created.disconnect());
  return created;
};

/**
 * visible runs run each time el goes from out of the viewport to in it,
 * by any pixel, the first report included; with once, only the first time.
 */
const visible = (el, trigger, run, owner) => {
  let inView = false;
  const watch = observer("IntersectionObserver", owner, (entries) => {
    const now = entries[entries.length - 1].isIntersecting === true;
    if (now && !inView) {
      if (trigger.once) watch.disconnect();
      run();
    }
    inView = now;
  });
  watch.observe(el);
};

/**
 * size runs run with el's offsetWidth and offsetHeight, as ints, on the
 * first report and whenever the pair changes, delayed by debounce or
 * throttle.
 */
const size = (el, trigger, run, owner) => {
  let last = "";
  const report = delayed(trigger, owner, ([w, h]) => run(w, h));
  const read = (name) => (has(el, name) ? Math.round(Number(get(el, name)) || 0) : 0);
  observer("ResizeObserver", owner, () => {
    const w = read("offsetWidth");
    const h = read("offsetHeight");
    if (`${w} ${h}` === last) return;
    last = `${w} ${h}`;
    report([BigInt(w), BigInt(h)]);
  }).observe(el, { box: "border-box" });
};

/**
 * interval runs run every trigger.every milliseconds, counted from the end
 * of the previous run (an awaited one included), never while el's document
 * is hidden; when it shows again, a run that came due happens at once.
 */
const interval = (el, trigger, run, owner, ref) => {
  const doc = ownerDocument(el);
  const hidden = () => has(doc, "visibilityState") && get(doc, "visibilityState") === "hidden";
  let timer;
  let running = false;
  let due = Date.now() + trigger.every;
  const schedule = () => {
    clearTimeout(timer);
    if (owner.disposed || running || hidden()) return;
    timer = setTimeout(tick, Math.max(0, due - Date.now()));
  };
  const tick = async () => {
    if (owner.disposed || hidden()) return;
    running = true;
    // A run that never settles would stop the interval silently.
    const stuck = setTimeout(
      () => owner.disposed || console.error(`templstack: interval ${ref}: its handler has not finished after 30 seconds; the interval stays paused until it does`),
      30_000,
    );
    await run();
    clearTimeout(stuck);
    running = false;
    due = Date.now() + trigger.every;
    schedule();
  };
  listenOwned(doc, ["visibilitychange"], schedule, owner);
  owner.onDispose(() => clearTimeout(timer));
  schedule();
};

/**
 * leave registers run with el's document, which navigation starts when the
 * page is left in place (leave.js); with beforeFetch, the destination is
 * fetched after it.
 */
const leave = (el, trigger, run, owner) => addLeave(ownerDocument(el), run, owner, trigger.beforeFetch === true);

/**
 * mounted holds, per element, the references of the mount triggers that ran
 * on it. A binding pass that keeps the element (a shard's morph) binds it
 * anew, and the trigger finds its reference there.
 */
const mounted = new WeakMap();

/**
 * mount runs run once per element and reference, in a microtask after the
 * binding pass that bound el: the pass's element references and bindings
 * exist, and a shard's focus is restored already. A part released, or an
 * element gone, by then runs nothing.
 */
const mount = (el, trigger, run, owner, ref) => {
  if (mounted.get(el)?.has(ref)) return;
  queueMicrotask(() => {
    const refs = mounted.get(el) ?? new Set();
    if (owner.disposed || refs.has(ref) || get(el, "isConnected") !== true) return;
    mounted.set(el, refs.add(ref));
    run();
  });
};

/**
 * flash and failure register run with el's document, which the runtime
 * calls with each flash or failure it announces (appEvents.js).
 */
const flash = (el, trigger, run, owner) => addAnnounced(ownerDocument(el), "flash", run, owner);
const failure = (el, trigger, run, owner) => addAnnounced(ownerDocument(el), "failure", run, owner);

const triggers = { visible, size, interval, leave, mount, flash, failure };

/**
 * bindTrigger binds the trigger field of el's marker ref to handler, owned
 * by owner; timers holds its runs' ui.After timers (device.js): bind.js
 * gives mount, flash and failure the page's.
 */
export const bindTrigger = (el, field, ref, handler, owner, timers = timersOf(owner)) => {
  check(typeof handler === "function", "trigger expression did not give a function");
  const trigger = parseTrigger(field);
  // The run follows the arguments (add-optimistic). A trigger without any
  // passes, where a handler gets its event, a view of its element, which
  // rx.Dispatch dispatches from.
  // ui.After finds the binding's timers on the run.
  const start = (...args) =>
    withRun((run) => {
      run.timers = timers;
      // rx.Dispatch in a trigger with values (on.SizeChange) sends from el,
      // or from its path at the start once an update removed it.
      run.target = el;
      run.path = startPath(el);
      return reportFailure(ref, () => handler(...(args.length > 0 ? args : [eventView(el, {})]), run));
    });
  triggers[trigger.name](el, trigger, start, owner, ref);
};
