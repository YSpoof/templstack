// withoutNoscript removes the noscript elements of a page's head from its
// HTML text before navigation parses it, and leaves everything else as it is.
//
// Navigation parses fetched pages with DOMParser, which parses with
// scripting off. Then a noscript element in the head that holds content not
// allowed there (<noscript><img src=...></noscript>, a common tracking
// snippet) ends the head early: the image and every head element after it
// land in the body, the image is fetched, and the head no longer compares
// equal. With scripting on, as when the browser loads the page, a noscript
// element's content is text that is never shown, so removing the region from
// the text gives DOMParser what a page load sees. That must happen on the
// text: once parsed, the head is already broken.
//
// The removal is kept to the head on purpose. A scanner that removed
// noscript everywhere would have to follow the whole HTML tokenizer and tree
// builder (foreign content, select, plaintext, CDATA, script escapes), and
// every place it differs could expose markup a normal load hides. A
// noscript left in the text after this removal, in the body or past where
// the scan stopped, makes navigation load the page as a document: parsed
// with scripting off, an end tag in its content can close an ancestor and
// carry what follows out of it. So the scan stops where
// the head ends for the parser: at "</head", at "<body", at any other
// element the head cannot hold, or at text that is not white space. It
// skips comments and the raw text of script, style, title and noframes; a
// "<!" or "<?" construct that is not a comment ends at the first ">". A
// script whose text holds "<!--" can enter the tokenizer's escape states,
// which this scanner does not follow: removal stops there, and what was
// removed so far stays removed. Stopping early is safe: a head that still
// differs makes the navigation a document load.
//
// An unclosed noscript in the head runs to the end of the text with
// scripting on: a normal load shows nothing after it. No text removal gives
// DOMParser that page, so withoutNoscript returns null and the page loads
// as a document.

/**
 * The elements a head may hold. noscript is handled on its own.
 */
const headElements = new Set(["base", "basefont", "bgsound", "link", "meta", "template", "html", "head"]);
/**
 * The head elements whose content the tokenizer reads as text up to their
 * end tag.
 */
const rawText = new Set(["script", "style", "title", "noframes"]);

const isSpace = (c) => c === " " || c === "\t" || c === "\n" || c === "\f" || c === "\r";
const isLetter = (c) => (c >= "a" && c <= "z") || (c >= "A" && c <= "Z");

/**
 * commentEnd returns the index after the comment that starts at i ("<!--").
 */
const commentEnd = (html, i) => {
  const body = i + 4;
  // "<!-->" and "<!--->" are complete, empty comments.
  if (html.startsWith(">", body)) return body + 1;
  if (html.startsWith("->", body)) return body + 2;
  for (let j = body; j < html.length; j++) {
    if (html.startsWith("-->", j)) return j + 3;
    if (html.startsWith("--!>", j)) return j + 4;
  }
  return html.length;
};

/**
 * tagEnd returns the index after the tag whose name ends at i: attribute
 * values may hold ">" inside quotes.
 */
const tagEnd = (html, i) => {
  let j = i;
  while (j < html.length) {
    const c = html[j];
    if (c === ">") return j + 1;
    j++;
    if (c !== "=") continue;
    while (j < html.length && isSpace(html[j])) j++;
    const quote = html[j];
    if (quote !== '"' && quote !== "'") continue;
    const close = html.indexOf(quote, j + 1);
    if (close < 0) return html.length;
    j = close + 1;
  }
  return html.length;
};

/**
 * find returns the index of the first match of pattern (global, case
 * insensitive) from i, or -1.
 */
const find = (html, pattern, i) => {
  pattern.lastIndex = i;
  return pattern.exec(html)?.index ?? -1;
};
const endTagOf = (name) => new RegExp(`</${name}(?=[\\t\\n\\f\\r />]|$)`, "gi");

export const withoutNoscript = (html) => {
  let out = "";
  let kept = 0; // start of the text not yet copied to out
  let i = 0;
  // The scan ends where the head ends, or where it cannot follow the text.
  while (i < html.length) {
    const open = html.indexOf("<", i);
    // Text that is not white space starts the body.
    if (/[^\t\n\f\r ]/.test(html.slice(i, open < 0 ? html.length : open))) break;
    if (open < 0) break;
    if (html.startsWith("<!--", open)) {
      i = commentEnd(html, open);
      continue;
    }
    const first = html[open + 1] ?? "";
    if (first === "!" || first === "?") {
      // A doctype or a bogus comment: up to the first ">".
      const close = html.indexOf(">", open);
      i = close < 0 ? html.length : close + 1;
      continue;
    }
    const isEnd = first === "/";
    const nameStart = open + (isEnd ? 2 : 1);
    if (!isLetter(html[nameStart] ?? "")) break; // a "<" in text, or a bogus end tag: leave the head alone
    let nameEnd = nameStart;
    while (nameEnd < html.length && !isSpace(html[nameEnd]) && html[nameEnd] !== "/" && html[nameEnd] !== ">") nameEnd++;
    const name = html.slice(nameStart, nameEnd).toLowerCase();
    if (isEnd) {
      if (name === "head") break;
      i = tagEnd(html, nameEnd);
      continue;
    }
    const end = tagEnd(html, nameEnd);
    if (name === "noscript") {
      const close = find(html, endTagOf("noscript"), end);
      if (close < 0) return null;
      out += html.slice(kept, open);
      i = kept = tagEnd(html, close + "</noscript".length);
      continue;
    }
    if (rawText.has(name)) {
      const close = find(html, endTagOf(name), end);
      if (close < 0) break;
      if (name === "script" && html.slice(end, close).includes("<!--")) break;
      i = tagEnd(html, close + name.length + 2);
      continue;
    }
    if (!headElements.has(name)) break; // <body>, or an element that starts the body
    i = end;
  }
  return out + html.slice(kept);
};
