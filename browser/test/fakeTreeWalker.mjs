// The tree walker of the fake of fakeDom.mjs, whose document makes it
// (createTreeWalker), as browsers' documents do.

/**
 * read returns the member name of node through the getter on its
 * prototypes, as a test may shadow the public members of a node (see
 * clobber). The getter is the fake Node's, the same for every node: it is
 * looked up once, so a test that counts lookups counts none here.
 */
const getters = new Map();
const read = (node, name) => {
  if (!getters.has(name)) {
    let found;
    for (let proto = Object.getPrototypeOf(node); found === undefined; proto = Object.getPrototypeOf(proto)) found = Object.getOwnPropertyDescriptor(proto, name);
    getters.set(name, found.get);
  }
  return getters.get(name).call(node);
};

/**
 * TreeWalker stands for a tree walker that shows comments only (whatToShow
 * 0x80, SHOW_COMMENT), the one kind the runtime makes: the logical children
 * of its root are root's comments in document order, at any depth. It reads
 * the tree on each step; the runtime changes nothing while it walks.
 */
export class TreeWalker {
  #root;
  #current;

  constructor(root, whatToShow) {
    if (whatToShow !== 0x80) throw new Error("fake DOM: a tree walker shows comments only");
    this.#root = root;
    this.#current = root;
  }

  get currentNode() {
    return this.#current;
  }

  #comments() {
    const found = [];
    const visit = (node) => {
      for (const child of read(node, "childNodes")) {
        if (read(child, "nodeType") === 8) found.push(child);
        visit(child);
      }
    };
    visit(this.#root);
    return found;
  }

  lastChild() {
    const last = this.#current === this.#root ? (this.#comments().at(-1) ?? null) : null;
    if (last !== null) this.#current = last;
    return last;
  }

  previousSibling() {
    if (this.#current === this.#root) return null;
    const comments = this.#comments();
    const previous = comments[comments.indexOf(this.#current) - 1] ?? null;
    if (previous !== null) this.#current = previous;
    return previous;
  }
}
