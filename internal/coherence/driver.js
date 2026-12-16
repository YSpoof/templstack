// Runs the coherence plan in node. The harness prepends the declarations of
// `helperURL` and `plan`, so this file only works as part of that module.

const $ = await import(helperURL);
// The form state of the runtime, for a form at rest.
const { form } = await import(new URL("form.js", helperURL));

const view = new DataView(new ArrayBuffer(8));

const decode = ([type, text]) => {
  switch (type) {
    case "int":
      return BigInt(text);
    case "float":
      if (text === "nan") return NaN;
      view.setBigUint64(0, BigInt(`0x${text}`));
      return view.getFloat64(0);
    case "string":
    case "bool":
      return text;
    // Frozen, so a translation that changed a value in place, where Go
    // would have changed a copy, throws instead of passing.
    case "slice":
      return Object.freeze(text.map(decode));
    case "struct":
      return Object.freeze(Object.fromEntries(text.map(([key, v]) => [key, decode(v)])));
    case "proc":
      if (!Object.hasOwn(procs, text)) throw new Error(`unknown procedure ${text}`);
      return procs[text];
    // A snapshot of the event's state, as Go's rx.Event is and as the
    // runtime hands to handlers when the event fires.
    case "event": {
      const e = JSON.parse(text);
      // preventDefault does nothing here, as Go's does on the server: the
      // statements around it are what both sides compare.
      return { value: () => e.Value, checked: () => e.Checked, key: () => e.Key, preventDefault: () => {} };
    }
  }
  throw new Error(`unknown value type ${type}`);
};

// encode tags a value by its JavaScript type, so a number where Go has an
// int shows up as a mismatch instead of being converted.
const encode = (v) => {
  switch (typeof v) {
    case "bigint":
      return ["int", String(v)];
    case "number":
      if (Number.isNaN(v)) return ["float", "nan"];
      view.setFloat64(0, v);
      return ["float", view.getBigUint64(0).toString(16).padStart(16, "0")];
    case "string":
      return ["string", v];
    case "boolean":
      return ["bool", v];
    case "object":
      if (Array.isArray(v)) return ["slice", v.map(encode)];
      if (v !== null && Object.getPrototypeOf(v) === Object.prototype) {
        return ["struct", Object.keys(v).map((key) => [key, encode(v[key])])];
      }
  }
  throw new Error(`value of JavaScript type ${typeof v}`);
};

// Fake procedures for the JavaScript-only procedure tests. Each resolves only
// after a timer, so a handler that does not wait, or a driver that does not
// wait for the handler, sees the old values.
const later = (settle) => {
  const { promise, resolve, reject } = Promise.withResolvers();
  setTimeout(() => settle(resolve, reject), 0);
  return promise;
};

// pending and failed return fixed states, which the browser would track.
const idle = { pending: () => false, failed: () => "" };

let refreshes = 0;

const procs = {
  double: { ...idle, call: (n) => later((resolve) => resolve(n * 2n)) },
  // Names the JavaScript type of each argument, to show the value form.
  kinds: { ...idle, call: (...args) => later((resolve) => resolve(args.map((a) => typeof a).join(" "))) },
  // A stream of n values 0, 10, 20, ...: each value after a timer, so a
  // handler that does not wait for the end sees fewer.
  rows: {
    ...idle,
    each: async (n, fn) => {
      for (let i = 0n; i < n; i++) {
        await later((resolve) => resolve());
        fn(i * 10n);
      }
    },
  },
  fail: {
    pending: () => true,
    failed: () => "earlier failure",
    call: () => later((_, reject) => reject(new Error("procedure failed"))),
  },
  // A shard, whose state an expression reads like a procedure's.
  results: idle,
  // A shard a handler refreshes; failed() shows how often it was.
  list: { pending: () => false, failed: () => `refreshed ${refreshes}`, refresh: () => refreshes++ },
  upload: form(["upload", {}], { forms: new Map() }),
};

// The navigation calls of a run, as "go DEST REPLACE EXTERNAL" and
// "back", in order: the translations of ui.Go, ui.Replace and ui.Back call
// the helper module's go and back, which hand them to the navigation
// installed here.
let navigations = [];
$.navigateWith({
  go: (to, { replace, external }) => navigations.push(`go ${to} ${replace} ${external}`),
  back: () => navigations.push("back"),
});

const signal = (initial) => {
  let current = initial;
  return {
    get: () => current,
    set: (v) => {
      current = v;
    },
  };
};

const failure = (e) =>
  e instanceof $.Panic
    ? { kind: "panic", message: e.message }
    : { kind: "error", message: String(e) };

// run calls one translation with one row of inputs. Form A's source returns
// the case's function; form B's source is the returned expression with the
// parameters it uses as captures, or the fields it reads of them
// (form.fields); form S's source is the returned handler
// of a shared case, which takes the inputs after the case literal's
// (c.outer). A handler that calls a procedure is async (form.async), so its
// result is awaited before signals are read.
const run = async (translated, c, form, row) => {
  const args = row.map((v, i) => {
    if (c.signals[i]) return signal(decode(v));
    // A derived value can only be read; frozen, so a translated set throws.
    if (c.derived?.[i]) return Object.freeze({ get: () => decode(v) });
    return decode(v);
  });
  let out;
  navigations = [];
  try {
    const made = translated(...form.captures.map((i, k) => (form.fields?.[k] ?? []).reduce((v, f) => v[f], args[i])));
    let result = made;
    if (form.name === "A") result = made(...args);
    if (form.name === "S") result = made(...args.slice(c.outer));
    // Only a handler that calls a procedure may return a promise; anywhere
    // else a promise is a translator bug and must not pass as a value.
    if (form.async) result = await result;
    else if (result instanceof Promise) throw new Error("result is a promise");
    if (c.result === "func") {
      if (typeof result !== "function") throw new Error("result is not a function");
      if (result() instanceof Promise) throw new Error("returned function gave a promise");
    }
    out =
      c.result === "value"
        ? { kind: "value", value: encode(result), text: typeof result === "object" ? undefined : $.text(result) }
        : { kind: "none" };
  } catch (e) {
    out = failure(e);
  }
  try {
    out.signals = args.filter((_, i) => c.signals[i]).map((s) => encode(s.get()));
  } catch (e) {
    out = { kind: "error", message: `reading signals: ${e}`, signals: [] };
  }
  if (navigations.length > 0) out.navigations = navigations;
  return out;
};

// Each translation is its own module, imported from a data URL, so a syntax
// error in one translation fails only that case and form. It binds `$` the
// way generated code will.
const load = (source) =>
  import(
    "data:text/javascript," +
      encodeURIComponent(
        `import * as $ from ${JSON.stringify(helperURL)};\nexport default (${source});\n`,
      )
  );

for (const c of plan) {
  for (const form of c.forms) {
    const line = { key: c.key, form: form.name };
    try {
      const translated = (await load(form.source)).default;
      line.outcomes = [];
      // One call at a time, so the calls of one case never interleave.
      for (const row of c.inputs) line.outcomes.push(await run(translated, c, form, row));
    } catch (e) {
      line.error = String(e);
    }
    process.stdout.write(`${JSON.stringify(line)}\n`);
  }
}
