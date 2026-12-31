// The mark of a session change that a plain net/http handler made
// (ui.SessionChanged): a cookie, since no script sees the answer to a
// document. And what a message of session news is made of. This module
// imports nothing: a page without the runtime carries it too
// (sessionNewsScript.js).

/** kind is that of the messages, { id, tag }: a random id, and a tag or null. */
export const kind = "session";

/** newId returns the id of a new message. */
export const newId = () => Array.from(crypto.getRandomValues(new Uint8Array(16)), (byte) => byte.toString(16).padStart(2, "0")).join("");

/** marks are the mark's names, each with what its deletion needs: the prefix is for secure origins only. */
const marks = [
  ["__Host-templstack-news", "; Secure"],
  ["templstack-news", ""],
];

/**
 * takeSessionMark deletes the mark, under both names, and returns whether
 * document had one, whatever its value. A mark that outlives its deletion
 * is none: a cookie of that name which another site of the domain set, or
 * one of another path, would else count at every start. A document that
 * may not read its cookies (a sandboxed one throws) has none.
 */
export const takeSessionMark = (document) => {
  // Through the prototype: an element named cookie shadows document.cookie.
  const proto = Object.getPrototypeOf(document);
  const count = (name) => Reflect.get(proto, "cookie", document).split("; ").filter((cookie) => cookie.startsWith(`${name}=`)).length;
  try {
    let took = false;
    for (const [name, secure] of marks) {
      const before = count(name);
      if (before === 0) continue;
      Reflect.set(proto, "cookie", `${name}=; Path=/; Max-Age=0${secure}`, document);
      took ||= count(name) < before;
    }
    return took;
  } catch {
    return false;
  }
};
