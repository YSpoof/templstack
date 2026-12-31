// The bookkeeping of the live connection (live.js) that holds none of its
// state: the limits, the queue of the requests frames cause, the key and
// the generations of the names a connection lists, and the count of the
// owners that list a name.

import { precedes } from "./dom.js";

/**
 * liveLimits are those of the shared table (browser/testdata/shards.json):
 * names a connection lists, bytes of a line, frame-caused requests under
 * way per page.
 */
export const liveLimits = { liveNames: 64, liveLineBytes: 4096, liveRequests: 4 };

/**
 * frameRequests returns the queue of the requests caused by frames:
 * push(member, cause) asks for member's request (its pushed(done, again, cause):
 * done() gives its place back, again(cause) asks for one more; cause is
 * stale.js's, that of all pushes it stands for), unqueue(member) takes it out
 * of those waiting for their turn.
 */
export const frameRequests = () => {
  // Requests caused by frames: at most liveRequests under way, the others
  // waiting in document order.
  const waiting = [];
  const causes = new Map(); // of those waiting
  let running = 0;
  // A resource holds no place in the document: it asks first.
  const order = (a, b) => {
    if (a.start === null) return b.start === null ? 0 : -1;
    if (b.start === null) return 1;
    return precedes(a.start, b.start) ? -1 : 1;
  };
  const pump = () => {
    waiting.sort(order);
    while (running < liveLimits.liveRequests && waiting.length > 0) {
      const instance = waiting.shift();
      const cause = causes.get(instance);
      causes.delete(instance);
      running++;
      let done = false;
      instance.pushed(
        () => {
          if (done) return;
          done = true;
          running--;
          pump();
        },
        (next) => push(instance, next),
        cause,
      );
    }
  };
  const push = (instance, cause) => {
    if (waiting.includes(instance)) {
      causes.set(instance, causes.get(instance) & cause);
      return;
    }
    causes.set(instance, cause);
    waiting.push(instance);
    pump();
  };
  /**
   * unqueue takes member out of the requests waiting for their turn.
   */
  const unqueue = (member) => {
    causes.delete(member);
    const at = waiting.indexOf(member);
    if (at >= 0) waiting.splice(at, 1);
  };
  return { push, unqueue };
};

/**
 * generation returns the generation to list for name of the members of:
 * the one they share, else 0, which the server answers with a frame.
 */
export const generation = (name, of) => {
  const gens = new Set(of.filter((m) => m.name === name).map((m) => m.gen));
  return gens.size === 1 ? [...gens][0] : 0;
};

/**
 * knownGenerations returns the generation a connection knows current of
 * each name it lists (shards or resources). listed(gens, all) takes the
 * generations its request lists of the names the server compares: all at
 * connect, those it did not know at an update of its names; 0, for members
 * that differ, makes the name unknown until the frame the server always
 * sends for it. It forgets the names no longer listed. framed(name, gen)
 * takes a frame's; of(name) returns the one known, or undefined.
 * renew(members) notes that all members of their names are to ask again, for
 * another tab's news of a session change, whatever generation an answer from
 * before it brings; renewing(name) reports one of the names until its next
 * frame.
 */
export const knownGenerations = () => {
  const known = new Map(); // name -> generation
  const renewed = new Set();
  return {
    listed: (gens, all) => {
      for (const names of [known, renewed]) for (const name of names.keys()) if (!Object.hasOwn(gens, name)) names.delete(name);
      for (const [name, gen] of Object.entries(gens)) {
        if (!all && known.has(name)) continue;
        if (gen === 0) known.delete(name);
        else known.set(name, gen);
      }
    },
    framed: (name, gen) => {
      known.set(name, gen);
      renewed.delete(name);
    },
    renew: (members) => members.forEach((member) => renewed.add(member.name)),
    renewing: (name) => renewed.has(name),
    of: (name) => known.get(name),
  };
};

/**
 * keyOf returns the key of the names listed: two lists of the same names
 * have the same key.
 */
export const keyOf = (listed) => [...listed.shards, "", ...listed.resources, "", ...listed.events].join("\n");

/**
 * count adds one owner to those that list key in counts; the function it
 * returns takes it back, and reports whether it was the last.
 */
export const count = (counts, key) => {
  counts.set(key, (counts.get(key) ?? 0) + 1);
  return () => {
    const left = counts.get(key) - 1;
    if (left > 0) counts.set(key, left);
    else counts.delete(key);
    return left === 0;
  };
};
