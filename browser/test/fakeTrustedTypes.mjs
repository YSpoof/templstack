// A fake of the browser's Trusted Types factory (window.trustedTypes) for the
// tests of trusted.js and its sinks. It imports no module of the runtime, so
// a test installs it on the global before the runtime's modules load.

/**
 * Trusted stands for a TrustedHTML or TrustedScriptURL: the text a policy's
 * rule returned, which a sink reads as a string.
 */
export class Trusted {
  constructor(kind, policy, text) {
    this.kind = kind;
    this.policy = policy;
    this.text = text;
  }

  toString() {
    return this.text;
  }
}

/**
 * fakeTrustedTypes returns a factory that records every createPolicy call
 * as { name, rules } in created; refuse, when given, is thrown instead.
 */
export const fakeTrustedTypes = ({ refuse } = {}) => {
  const created = [];
  return {
    created,
    createPolicy(name, rules) {
      created.push({ name, rules });
      if (refuse !== undefined) throw refuse;
      return {
        name,
        createHTML: (text) => new Trusted("TrustedHTML", name, rules.createHTML(text)),
        createScriptURL: (url) => new Trusted("TrustedScriptURL", name, rules.createScriptURL(url)),
      };
    },
  };
};

/**
 * trustedText returns the text of a Trusted, and throws for anything else:
 * a sink that got a plain string fails the test.
 */
export const trustedText = (value, kind) => {
  if (!(value instanceof Trusted) || value.kind !== kind || value.policy !== "templstack") throw new TypeError(`${kind} of templstack expected, got ${typeof value}: ${String(value)}`);
  return value.text;
};
