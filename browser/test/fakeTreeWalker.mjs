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
 * last returns the last node inside node in document order, or node itself.
 */
const last = (node) => {
  for (let children = read(node, "childNodes"); children.length > 0; children = read(node, "childNodes")) node = children.at(-1);
  return node;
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

  /**
   * #back returns the last comment at or before node in document order,
   * above and without the root, or null.
   */
  #back(node) {
    while (node !== null && node !== this.#root && read(node, "nodeType") !== 8) node = this.#before(node);
    return node === this.#root ? null : node;
  }

  /**
   * #before returns the node before node in document order: the last one
   * inside its previous sibling, or its parent.
   */
  #before(node) {
    const parent = read(node, "parentNode");
    if (parent === null) return null;
    const siblings = read(parent, "childNodes");
    const at = siblings.indexOf(node);
    return at === 0 ? parent : last(siblings[at - 1]);
  }

  lastChild() {
    return this.#current === this.#root ? this.#move(this.#back(last(this.#root))) : null;
  }

  previousSibling() {
    return this.#current === this.#root ? null : this.#move(this.#back(this.#before(this.#current)));
  }

  #move(node) {
    if (node !== null) this.#current = node;
    return node;
  }
}
