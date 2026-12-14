// Call policies of procedures (add-proc-policy): what the runtime does with a
// call made while a call of the same procedure is under way on the page.
// The server writes the policy into the procedure's payload entry: the name
// alone for overlap, [name, policy] otherwise, and [name, policy, "restart"]
// for a stream declared with ui.Restart, overlap written then.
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
 * procedureEntry reads a procedure's payload entry: { name, policy,
 * restart }.
 */
export const procedureEntry = (entry) => {
  if (typeof entry === "string" && entry !== "") return { name: entry, policy: "overlap", restart: false };
  const named = Array.isArray(entry) && typeof entry[0] === "string" && entry[0] !== "";
  const pair = named && entry.length === 2 && isPolicy(entry[1]);
  const restart = named && entry.length === 3 && entry[2] === "restart" && (isPolicy(entry[1]) || entry[1] === "overlap");
  if (!pair && !restart) fail(`procedure expected, got ${JSON.stringify(entry)}`);
  return { name: entry[0], policy: entry[1], restart };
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
