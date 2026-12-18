// The comparison of a render in the browser with the server's markup for the
// same template (the twin tables, browser/testdata/components.json): the
// markup with the markers' payloads left out, which differ by design (JSON
// on the server, @N in the browser), and apart the identities the markup
// declares, which the development check does not see: an identity shifted
// by one would pass a comparison of markup alone.

import { signalInfo } from "../wire.js";
import { isIdentity } from "../signalTable.js";

/** payloads are the coherence suite's (internal/coherence/pages). */
const payloads = [
  [/<!--ts\$ (\S+) (\S+) [^>]*-->/g, "<!--ts$ $1 $2 P-->"],
  [/<!--ts! (\S+) (\S+) (\S+) [^>]*-->/g, "<!--ts! $1 $2 $3 P-->"],
  [/<!--ts% (\S+) (\S+) [^>]*-->/g, "<!--ts% $1 $2 P-->"],
  [/<!--\/ts% (\S+?)(?: [^>]*)?-->/g, "<!--/ts% $1-->"],
  [/(data-ts-[0-9a-f]+\.[0-9]+="[^ "]+ [^ "]+ [^ "]+) [^"]*"/g, '$1 P"'],
  [/(data-ts-model="[^ "]+) [^"]*?((?: (?:lazy|debounce:[0-9]+))?)"/g, '$1 P$2"'],
];

/**
 * shape returns html without the markers' payloads and the identities of
 * the blocks' end comments.
 */
export const shape = (html) => payloads.reduce((s, [re, to]) => s.replace(re, to), html);

const entities = { "&amp;": "&", "&#34;": '"', "&#39;": "'", "&lt;": "<", "&gt;": ">" };
const decode = (s) => s.replace(/&(amp|#34|#39|lt|gt);/g, (e) => entities[e]);

/**
 * declared matches what declares identities: a reactive text's or a block's
 * payload, a block's end comment, a ref's attribute, a marker attribute's
 * payload.
 */
const declared = /<!--ts[$%] \S+ \S+ ([^>]*)-->|<!--\/ts% \S+ (\[[^\]]*\])-->|data-ts-ref="\S+ ([^"]+)"|data-ts-[0-9a-f]+\.[0-9]+="[^ "]+ [^ "]+ [^ "]+ ([^"]*)"/g;

/**
 * identities lists, in document order, as text, the identities html
 * declares: the state and derived values each marker's payload captures,
 * each block end comment's list, each ref's. A server's payload is JSON,
 * where such a capture is an entry [id, ...]; a browser's render is @N, an
 * entry of render.live, where a capture is named by its key in
 * render.signals, null for state the render gave no identity.
 */
export const identities = (html, render = null) => {
  const named = new Map([...(render?.signals ?? [])].map(([key, value]) => [value, String(JSON.parse(key))]));
  const ids = [];
  for (const [, comment, list, ref, attribute] of html.matchAll(declared)) {
    if (list !== undefined) ids.push(...JSON.parse(list).map(String));
    else if (ref !== undefined) ids.push(ref);
    else {
      const payload = comment ?? decode(attribute);
      if (payload.startsWith("@")) {
        for (const c of render.live[Number(payload.slice(1))].captures) {
          if (named.has(c)) ids.push(named.get(c));
          else if (signalInfo.has(c)) ids.push(null);
        }
      } else {
        for (const e of JSON.parse(payload)) if (Array.isArray(e) && e.length > 1 && isIdentity(e[0])) ids.push(String(e[0]));
      }
    }
  }
  return ids;
};
