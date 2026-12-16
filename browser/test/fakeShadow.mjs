// A small tree for the tests of e.TargetMatches (handlers.js): nodes whose
// members live on their prototype, as in a browser, with shadow roots.
// Elements have a name that closest matches (a comma-separated list of
// names; "[" is a malformed selector) and attributes (attrs); text nodes and
// shadow roots only a
// parent. As in a browser, closest stops at a shadow root and contains does
// not see into one: the shadow root is a node of kind 11, not an element,
// whose host is not its parent.

export const fakeTree = () => {
  const node = {
    get nodeType() {
      return this.kind;
    },
    get parentNode() {
      return this.parent;
    },
  };
  const element = Object.create(node, {
    closest: {
      value(selector) {
        if (selector.includes("[")) throw new SyntaxError(`'${selector}' is not a valid selector`);
        const names = selector.split(",").map((s) => s.trim());
        for (let el = this; el !== null && el.kind === 1; el = el.parent) if (names.includes(el.name)) return el;
        return null;
      },
    },
    getAttribute: {
      value(name) {
        return this.attrs?.[name] ?? null;
      },
    },
    contains: {
      value(other) {
        for (let n = other; n !== null; n = n.parent) if (n === this) return true;
        return false;
      },
    },
  });
  const make = (proto, kind, name, parent) => Object.assign(Object.create(proto), { kind, name, parent });
  return {
    el: (name, parent = null, attrs = {}) => Object.assign(make(element, 1, name, parent), { attrs }),
    text: (parent) => make(node, 3, "", parent),
    /**
     * shadow attaches an open shadow root to host: its parent is null, as
     * a shadow root's is.
     */
    shadow: (host) => Object.assign(make(node, 11, "#shadow", null), { host }),
  };
};
