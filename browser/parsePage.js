// Parsing a page fetched for a navigation in place (navigatePage.js): the
// checks that it can be shown in place, and the load of the code modules its
// signal table names (code.js) before it is shown.

import { readFrame, readHead, readToken, readVisitor } from "./ownScript.js";
import { withoutNoscript } from "./noscript.js";
import { loadPageCode } from "./code.js";
import { answerHtml } from "./trusted.js";
import { newHandler } from "./morph.js";
import { get } from "./dom.js";

/**
 * parsePage parses a fetched page and checks that it can be shown in
 * place of the page in document: shownHead is the head digest of the page
 * on screen.
 */
export const parsePage = (document, page, shownHead) => {
  // DOMParser parses with scripting off, so the content of noscript
  // elements becomes elements and comments, while on a full load the same
  // bytes are inert text. The head's go before parsing (see noscript.js):
  // data placed there must not announce a token or carry markers, nor move
  // head elements into the body. Any other noscript, in the body or where
  // the head's scan stopped, makes the page a document load: an end tag in
  // its content (</div>) can close an ancestor, and what follows would
  // leave the noscript and run in the live document.
  const text = withoutNoscript(page.text);
  if (text === null) throw new Error(`${page.url} has an unclosed noscript in its head`);
  if (/<noscript/i.test(text)) throw new Error(`${page.url} has a noscript outside its head`);
  const next = new DOMParser().parseFromString(answerHtml(text), "text/html");
  const head = readHead(next, { url: page.url });
  if (shownHead === null || head === null || head !== shownHead) {
    throw new Error(`${page.url} needs another head`);
  }
  // Inline event handlers of the html element are not copied (writing one
  // is a Trusted Types sink): a page whose handlers differ loads as a
  // document.
  const [html, nextHtml] = [get(document, "documentElement"), get(next, "documentElement")];
  if (newHandler(html, nextHtml) || newHandler(nextHtml, html)) throw new Error(`${page.url} has other event handlers on its html element`);
  // The destination announces its own render's token in its head, which
  // is compared but not swapped: the new body is bound with that token;
  // and the digest of its frame, which decides whether the page region
  // alone is replaced (navigatePage.js).
  return { next, url: page.url, head, token: readToken(next, { url: page.url }), visitor: readVisitor(next, { url: page.url }), frame: readFrame(next, { url: page.url }) };
};

/**
 * parseReady is parsePage once the code modules the page's table names
 * are loaded for document (code.js), so the swap and the binding run in one
 * task; a module that fails throws, and the page loads as a document.
 */
export const parseReady = async (document, page, shownHead) => {
  const parsed = parsePage(document, page, shownHead);
  const code = loadPageCode(document, [parsed.next], parsed.token);
  if (code !== null) await code;
  return parsed;
};
