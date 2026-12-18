// The browser side of format's differential (format/differential_test.go):
// run as a program, it reads a plan from standard input, the Go results of
// thousands of generated calls and the list of code points Go's case
// mapping changes, and checks browser/format.js against both. It prints
// each mismatch, at most maxReports, as a JSON line, then one summary line:
// {"checked": N, "mismatches": M}. format.test.mjs imports the argument
// reading, which the shared table uses too.
import * as format from "../format.js";

// kinds gives the type of each argument of a call: i an int (a BigInt), f a
// float64 from its bits in hex, s a string.
export const kinds = {
  date: "isi",
  number: "is",
  decimal: "iis",
  money: "is",
  fixed: "fis",
  plural: "iss",
  upperFirst: "s",
  toUpper: "s",
  toLower: "s",
  queryEscape: "s",
  pathEscape: "s",
  url: "s",
};

const bits = new DataView(new ArrayBuffer(8));
const float = (hex) => {
  bits.setBigUint64(0, BigInt(hex));
  return bits.getFloat64(0);
};

/**
 * argument reads an argument of a call from its text. lone, "high" or "low",
 * puts a lone surrogate where the text has U+FFFD: the string the browser
 * holds when Go received U+FFFD through the wire.
 */
export const argument = (kind, text, lone = "") => {
  switch (kind) {
    case "i":
      return BigInt(text);
    case "f":
      return float(text);
  }
  switch (lone) {
    case "high":
      return text.replaceAll("�", "\uD800");
    case "low":
      return text.replaceAll("�", "\uDC00");
  }
  return text;
};

const maxReports = 50;

/**
 * check runs a plan, { cases: [{ call, args, want, lone }], caseChanges:
 * [[code point, upper, lower]] }, and returns the first mismatches, their
 * count and the number of checks. Every code point but the surrogates is mapped both ways:
 * those caseChanges lists as it says, the others to themselves.
 */
export const check = (plan) => {
  const mismatches = [];
  let count = 0;
  let checked = 0;
  const report = (m) => {
    if (count++ < maxReports) mismatches.push(m);
  };
  for (const { call, args, want, lone } of plan.cases) {
    checked++;
    const values = args.map((a, i) => argument(kinds[call][i], a, lone));
    let got;
    try {
      got = format[call](...values);
    } catch (e) {
      got = `threw ${e}`;
    }
    if (got !== want) report({ call, args, lone, want, got });
  }
  const changes = new Map(plan.caseChanges.map(([r, up, low]) => [r, [up, low]]));
  for (let r = 0; r <= 0x10ffff; r++) {
    if (r >= 0xd800 && r <= 0xdfff) continue;
    checked++;
    const [up, low] = changes.get(r) ?? [r, r];
    const s = String.fromCodePoint(r);
    const gotUp = format.toUpper(s).codePointAt(0);
    const gotLow = format.toLower(s).codePointAt(0);
    if (gotUp !== up || gotLow !== low) report({ codePoint: r, want: [up, low], got: [gotUp, gotLow] });
  }
  return { mismatches, count, checked };
};

if (import.meta.main) {
  const chunks = [];
  for await (const chunk of process.stdin) chunks.push(chunk);
  const { mismatches, count, checked } = check(JSON.parse(Buffer.concat(chunks).toString("utf8")));
  for (const m of mismatches) process.stdout.write(JSON.stringify(m) + "\n");
  process.stdout.write(JSON.stringify({ checked, mismatches: count }) + "\n");
}
