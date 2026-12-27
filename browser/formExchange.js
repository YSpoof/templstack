// What a form submitted in place sends and gets back: the body of a
// submission, URL-encoded or multipart, within the server's limits
// (browser/testdata/forms.json), and the reading of its answer; split from
// form.js.

import { envelopeOf, refreshesPage, refreshNames } from "./shardRefresh.js";
import { resourceHeader, takeLive } from "./resourceRides.js";
import { mediaType } from "./shardRequest.js";
import { staleAnswer, staleText } from "./stale.js";
import { parseOutcome } from "./signalTable.js";
import { formLimits, isErrorKey } from "./formMarker.js";

/**
 * isErrors reports whether v is a map of error keys to messages.
 */
export const isErrors = (v) =>
  v !== null && typeof v === "object" && !Array.isArray(v) && Object.entries(v).every(([key, message]) => isErrorKey(key) && typeof message === "string");

/**
 * crlf writes the line breaks of text as CRLF, as the browser does in a
 * form it sends itself.
 */
const crlf = (text) => text.replace(/\r\n|\r|\n/g, "\r\n");

/**
 * entryPairs returns the entries of a form's data, [name, value] with value
 * a string or a file, as the name-value pairs the browser sends for them
 * itself: a file as its name, line breaks as CRLF.
 */
export const entryPairs = (entries) => entries.map(([name, value]) => [crlf(name), crlf(typeof value === "string" ? value : value.name)]);

/**
 * encodeEntries returns the body of entries, a form's data, as the browser
 * would send them itself, line breaks as CRLF and a file as its name, so
 * the function gets the same text with JavaScript or without; null when it
 * is over the limits.
 */
export const encodeEntries = (entries) => {
  const params = new URLSearchParams(entryPairs(entries));
  const names = [...params.keys()];
  const body = params.toString();
  const tooLong = names.some((name) => new TextEncoder().encode(name).length > formLimits.nameBytes);
  return tooLong || names.length > formLimits.pairs || body.length > formLimits.bodyBytes ? null : body;
};

/**
 * partFraming is about the bytes of multipart framing around one entry:
 * its boundary line, its Content-Disposition, Content-Type and blank lines,
 * besides its name and file name. Browsers choose boundaries of 30 to 70
 * characters.
 */
export const partFraming = 200;

/**
 * uploadBody returns the entries of el and submitter, then the text entries
 * extra, as FormData for a multipart submission, files included, or null
 * when they are over the
 * limits: the body's estimate (each entry's framing, name and file name,
 * with the files and the text values) above limit, the text values above
 * the limit of a body, more entries than pairs, or a name or a file's name
 * too long. Text is counted as sent, UTF-8 with CRLF line breaks. The
 * server stays the authority: a body its estimate puts just under the
 * limit may still get a 413.
 */
export const uploadBody = (el, submitter, limit, extra = []) => {
  const data = new FormData(el, submitter ?? undefined);
  for (const [name, value] of extra) data.append(name, value);
  const bytes = (text) => new TextEncoder().encode(crlf(text)).length;
  let entries = 0;
  let text = 0;
  let body = 0;
  for (const [name, value] of data) {
    entries++;
    const named = bytes(name);
    if (named > formLimits.nameBytes) return null;
    body += partFraming + named;
    if (typeof value === "string") {
      text += bytes(value);
      continue;
    }
    const fileName = bytes(value.name);
    if (fileName > formLimits.fileNameBytes) return null;
    body += fileName + value.size;
  }
  return entries > formLimits.pairs || text > formLimits.bodyBytes || body + text > limit ? null : data;
};

/**
 * answerOf reads the answer of a submission: { go } for the redirect
 * answer, { stay, keep, refresh, resources, refreshPage, shards, items,
 * live } for the stay answer (keep when the controls keep their values,
 * refresh, the shards to render again, resources, the resources to ask
 * again, refreshPage, a refresh of the page, each only when set; shards,
 * items and live, the render of shards, the items of resources and the
 * generations of the live ones among them, of a 200 stay alone),
 * { errors, outcome } for a 422 with field errors, outcome the failed
 * submission it carries (parseOutcome), only when it carries one; anything
 * else throws an error whose short text failed() shows, with the answer's
 * status.
 */
export const answerOf = async (response) => {
  const short = (text) => Object.assign(new Error(text), { short: text, status: response.status });
  // Both headers are read by presence: a stay beside any redirect, the
  // empty one included, is no answer the server writes.
  const to = response.headers.get("X-Templstack-Redirect");
  const stay = response.headers.get("X-Templstack-Stay");
  const stayed = () => {
    if ((stay !== "1" && stay !== "keep") || to !== null) throw short("malformed response");
    const answer = { stay: true };
    if (stay === "keep") answer.keep = true;
    const refresh = refreshNames(response);
    if (refresh.length > 0) answer.refresh = refresh;
    const resources = refreshNames(response, resourceHeader);
    if (resources.length > 0) answer.resources = resources;
    if (refreshesPage(response)) answer.refreshPage = true;
    return answer;
  };
  if (response.status === 204) {
    if (stay !== null) return stayed();
    if (to === null || to === "") throw short("malformed response");
    return { go: to };
  }
  // A stay that carries the render of shards or the items of resources
  // (ui.Refreshes): {"shards": ENTRIES, "resources": ITEMS, "live": GENS}.
  if (response.status === 200 && stay !== null) {
    const answer = stayed();
    try {
      if (mediaType(response) !== "application/json") throw new Error("not JSON");
      const [body, live] = takeLive(await response.json());
      const carried = envelopeOf(body, []);
      answer.shards = carried.shards;
      answer.items = carried.resources;
      answer.live = live;
    } catch {
      throw short("malformed response");
    }
    return answer;
  }
  if (response.status === 422) {
    let body;
    try {
      body = await response.json();
    } catch {
      throw short("malformed response");
    }
    const keys = body !== null && typeof body === "object" ? Object.keys(body) : [];
    if (keys.some((key) => key !== "errors" && key !== "o") || !isErrors(body?.errors)) throw short("malformed response");
    if (!Object.hasOwn(body, "o")) return { errors: body.errors };
    try {
      const outcome = parseOutcome(body.o);
      if (outcome !== null) return { errors: body.errors, outcome };
    } catch {
      // Refused below, as an empty list is, which the server never writes.
    }
    throw short("malformed response");
  }
  // A page of another build the visitor kept (add-build-check).
  if (staleAnswer(response)) throw short(staleText);
  if (!response.ok) throw short(`status ${response.status}`);
  throw short("malformed response");
};
