// Call policies of procedures (add-proc-policy): what the runtime does with a
// call made while a call of the same procedure is under way on the page.
// The server writes the policy into the procedure's payload entry: the name
// alone for overlap, [name, policy] otherwise, and [name, policy, "restart"]
// for a stream declared with ui.Restart, overlap written then, and [name,
// policy, SHARDS] or [name, policy, SHARDS, RESOURCES] for a procedure
// declared with ui.Refreshes: the names of the shards whose render, and of
// the resources whose items, its answer may carry. A procedure declared with
// ui.TimeLimit has its limit last, a number (timeLimit below).
// browser/testdata/procedures.json pins the names for both sides.

const fail = (message) => {
  throw new Error(message);
};

const policies = new Set(["drop", "latest", "queue"]);

/**
 * isPolicy reports whether value is the wire name of a policy other than
 * overlap, which has none.
 */
export const isPolicy = (value) => typeof value === "string" && policies.has(value);

/**
 * isShardName reports whether value is of the form of a shard's name, the
 * server's rule of the names of procedures, streams, resources and shards
 * (ui/proc.go namePattern). A name is the last segment of its request's
 * address: none of the rule is "." or "..", or holds a slash.
 */
const shardNameForm = /^[A-Za-z0-9][A-Za-z0-9._-]*$/;
export const isShardName = (value) => typeof value === "string" && shardNameForm.test(value);

/**
 * isShardNames reports whether list is an array of unique shard names, not
 * empty.
 */
export const isShardNames = (list) => Array.isArray(list) && list.length > 0 && list.every(isShardName) && new Set(list).size === list.length;

/**
 * isDeclared reports whether list is what a declaration names of one kind
 * beside the other: [] or unique names.
 */
export const isDeclared = (list) => (Array.isArray(list) && list.length === 0) || isShardNames(list);

/**
 * timeLimit is how long the runtime waits for the answer of a procedure
 * call's request by default, in milliseconds: from its send until its
 * answer is read whole. ui.TimeLimit changes it per procedure, in whole
 * milliseconds up to setTimeout's 2^31-1, or lifts it: noTimeLimit.
 */
export const timeLimit = 30_000;
export const noTimeLimit = -1;

/**
 * isTimeLimit reports whether value is a time limit as it travels.
 */
export const isTimeLimit = (value) => value === noTimeLimit || (Number.isInteger(value) && value >= 1 && value <= 2 ** 31 - 1);

/**
 * withTimeLimit makes one request, send(signal), aborted with signal, and
 * aborts it too once ms pass from now (noTimeLimit: never): its rejection
 * is then timedOut(error) instead. The timer is cleared as soon as the
 * request settles or signal aborts, so an abort of signal (a release, a
 * policy) never becomes a timeout.
 */
export const withTimeLimit = async (signal, ms, send, timedOut) => {
  if (ms === noTimeLimit) return send(signal);
  const timer = new AbortController();
  const id = setTimeout(() => timer.abort(), ms);
  const clear = () => clearTimeout(id);
  signal.addEventListener("abort", clear, { once: true });
  try {
    return await send(AbortSignal.any([signal, timer.signal]));
  } catch (error) {
    throw timer.signal.aborted && !signal.aborted ? timedOut(error) : error;
  } finally {
    clear();
    signal.removeEventListener("abort", clear);
  }
};

/**
 * procedureEntry reads a procedure's payload entry: { name, policy,
 * restart, shards, resources, limit }, shards and resources the names it
 * declares with ui.Refreshes: [NAME, POLICY, SHARDS] or [NAME, POLICY,
 * SHARDS, RESOURCES], SHARDS [] then for none; limit the time limit of its
 * calls (ui.TimeLimit), a number after the rest, POLICY written then too.
 */
export const procedureEntry = (entry) => {
  const limited = Array.isArray(entry) && entry.length > 2 && typeof entry.at(-1) === "number";
  const read = entryOf(limited ? entry.slice(0, -1) : entry, limited);
  if (read === null || (limited && (read.restart || !isTimeLimit(entry.at(-1))))) fail(`procedure expected, got ${JSON.stringify(entry)}`);
  return { ...read, limit: limited ? entry.at(-1) : timeLimit };
};

/**
 * entryOf reads a procedure entry without its time limit, or returns null;
 * one that had a limit (limited) may write overlap alone.
 */
const entryOf = (entry, limited) => {
  if (isShardName(entry)) return { name: entry, policy: "overlap", restart: false, shards: [], resources: [] };
  const named = Array.isArray(entry) && isShardName(entry[0]);
  const written = named && (entry.length === 3 || entry.length === 4) && (isPolicy(entry[1]) || entry[1] === "overlap");
  const pair = named && entry.length === 2 && (isPolicy(entry[1]) || (limited && entry[1] === "overlap"));
  const restart = written && entry.length === 3 && entry[2] === "restart";
  const shards = written && entry.length === 3 && isShardNames(entry[2]);
  const resources = written && entry.length === 4 && isDeclared(entry[2]) && isShardNames(entry[3]);
  if (!pair && !restart && !shards && !resources) return null;
  return { name: entry[0], policy: entry[1], restart, shards: shards || resources ? entry[2] : [], resources: resources ? entry[3] : [] };
};

/**
 * stopped is the error of a call that was dropped or replaced. It stops the
 * awaiting handler or effect there and is no failure: disposed is the flag
 * reportFailure in bind.js treats as "stopped, not failed". The reason is
 * in the message only: nothing reads it.
 */
export const stopped = (name, reason) => Object.assign(new Error(`procedure ${name}: call ${reason}`), { disposed: true });

/**
 * A turn is one call's passage through the gate: signal aborts its request,
 * ready (null or a promise) is what it waits for before it is sent,
 * stopped() returns its stop error or null, redirected() says that its
 * answer was a redirect, and end() is called once when it is over.
 */
const overlapTurn = (signal) => ({ signal, ready: null, stopped: () => null, redirected() {}, end() {} });

/**
 * callGate returns the gate of procedure name's calls on one page. begin
 * takes the abort signal of the caller's page part and returns the call's
 * turn; it throws the stop error for a call the policy drops at once.
 */
export const callGate = (name, policy) => {
  let busy = false; // drop: a call is under way
  let current = null; // latest: the controller of the newest call
  let tail = null; // queue: ends when the last call in the queue ends
  let generation = 0; // queue: a redirect drops the calls made before it
  const drop = (owner) => {
    if (busy) throw stopped(name, "dropped");
    busy = true;
    return { ...overlapTurn(owner), end: () => (busy = false) };
  };
  const latest = (owner) => {
    current?.abort();
    const mine = new AbortController();
    current = mine;
    return {
      ...overlapTurn(AbortSignal.any([owner, mine.signal])),
      stopped: () => (mine.signal.aborted ? stopped(name, "replaced") : null),
      end: () => {
        if (current === mine) current = null;
      },
    };
  };
  const queue = (owner) => {
    const ready = tail;
    const { promise, resolve } = Promise.withResolvers();
    tail = promise;
    let mine = generation;
    let redirecting = false;
    return {
      ...overlapTurn(owner),
      ready,
      stopped: () => (generation !== mine ? stopped(name, "dropped") : null),
      redirected: () => {
        generation++;
        mine++; // the redirected call itself is not dropped
        redirecting = true;
      },
      end: () => {
        // The calls made while the redirect was followed wait behind this
        // one: they are dropped too.
        if (redirecting) generation++;
        if (tail === promise) tail = null;
        resolve();
      },
    };
  };
  const begin = { overlap: overlapTurn, drop, latest, queue }[policy];
  if (begin === undefined) fail(`unknown policy ${JSON.stringify(policy)}`);
  return { begin };
};
