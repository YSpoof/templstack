// The fields of a shard's start comment, by the rule of
// browser/testdata/shards.json: NAME INSTANCE [WORD...] PAYLOAD. A word is a
// lower-case name, with "=" and a decimal number for an option that takes
// one; the payload is the first field that starts with "[". A word this
// runtime does not know makes the marker malformed: it fails closed.

import { instanceForm } from "./wire.js";
import { check } from "./wireValues.js";

/**
 * nameForm is the server's rule of names (ui/proc.go namePattern), the one
 * policy.js isShardName holds. It is written again here because this
 * module's imports are part of the order pages preload the runtime's
 * modules in, which their bytes pin; runtime.defer.test.mjs keeps the two
 * alike.
 */
const nameForm = /^[A-Za-z0-9][A-Za-z0-9._-]*$/;

/**
 * optionLimits are the limits of the option words, in milliseconds, and
 * the largest generation of a live shard: those of the shared table, which
 * ui's Debounce and Every enforce too.
 */
export const optionLimits = { debounceMinMs: 1, debounceMaxMs: 10_000, everyMinMs: 1000, everyMaxMs: 86_400_000, liveGenMax: Number.MAX_SAFE_INTEGER, limitMaxMs: 2 ** 31 - 1 };

/**
 * knownWords maps each word to the range of its number, or null for a word
 * without one; their order is the order words stand in (rank).
 */
const knownWords = new Map([
  ["defer", null],
  ["lazy", null],
  ["debounce", [optionLimits.debounceMinMs, optionLimits.debounceMaxMs]],
  ["every", [optionLimits.everyMinMs, optionLimits.everyMaxMs]],
  ["limit", [0, optionLimits.limitMaxMs]], // the time limit, 0 for none
  ["live", [0, optionLimits.liveGenMax]],
]);
/**
 * rank orders the words: a placement word, then debounce, every, limit,
 * live.
 */
const rank = (word) => Math.max(1, [...knownWords.keys()].indexOf(word));

const wordForm = /^([a-z]+)(?:=(0|[1-9][0-9]{0,15}))?$/;

/**
 * readShardMarker returns { name, instance, words, payload } of spec, the
 * start comment after its kind and token; words maps each word to true or
 * its number. It throws on any other form.
 */
export const readShardMarker = (spec) => {
  const fields = spec.split(" ");
  const [name = "", instance] = fields;
  check(nameForm.test(name) && instance !== undefined && instanceForm.test(instance), "no name of the rule of names or no instance of the form 1, 2.1, ...");
  let at = name.length + instance.length + 2;
  const words = new Map();
  let last = 0;
  for (let i = 2; i < fields.length && !fields[i].startsWith("["); i++) {
    const found = wordForm.exec(fields[i]);
    check(found !== null, `malformed word ${JSON.stringify(fields[i].slice(0, 40))}`);
    const [, word, number] = found;
    check(knownWords.has(word), `unknown word ${word}`);
    const range = knownWords.get(word);
    check((range !== null) === (number !== undefined), `word ${word}: a number where it takes none, or none where it needs one`);
    check(range === null || (Number(number) >= range[0] && Number(number) <= range[1]), `word ${word}: ${number} outside ${range?.join(" to ")}`);
    check(!words.has(word), `word ${word} twice`);
    check(rank(word) > last, `word ${word} out of order`);
    last = rank(word);
    words.set(word, number === undefined ? true : Number(number));
    at += fields[i].length + 1;
  }
  check(!(words.has("defer") && words.has("lazy")), "defer and lazy together");
  const payload = JSON.parse(spec.slice(at));
  check(Array.isArray(payload), "payload must be an array");
  return { name, instance, words, payload };
};
