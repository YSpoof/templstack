// The unchanged answer of a shard (design decision 12 of add-live-shards).
// Every successful answer carries X-Templstack-Digest, the server's digest
// of its content. An instance keeps the digest of the last answer it
// applied with nothing kept, with the request body it would send right
// after; a later request carries the digest only when its body is that
// text, so the server can answer 204 for the same content. The browser
// never computes a digest: it only gives back what the server sent.

export const digestHeader = "X-Templstack-Digest";

/**
 * digestForm is the form of a digest: 22 characters of unpadded base64url.
 */
const digestForm = /^[A-Za-z0-9_-]{22}$/;

/**
 * validDigest reports whether value is of the form of a digest.
 */
export const validDigest = (value) => typeof value === "string" && digestForm.test(value);

/**
 * shardDigest returns the digest state of one instance: sendWith(text)
 * gives the digest a request with body text carries, null for none;
 * applied(response, bodyText) records the digest of an answer put on the
 * page with nothing kept (response null: none), and bodyText() the body
 * the instance would send now.
 */
export const shardDigest = () => {
  let held = null; // { digest, text }
  return {
    sendWith: (text) => (held !== null && held.text === text ? held.digest : null),
    applied: (response, bodyText) => {
      const digest = response?.headers.get(digestHeader) ?? null;
      held = validDigest(digest) ? { digest, text: bodyText() } : null;
    },
  };
};

/**
 * withDigest returns fetch adding the header of digest to a request, or
 * fetch itself for no digest.
 */
export const withDigest = (fetch, digest) => {
  if (digest === null) return fetch;
  return (url, init) => fetch(url, { ...init, headers: { ...init.headers, [digestHeader]: digest } });
};

/**
 * unchanged reports whether a 204 answer says the content of a request
 * that carried digest sent is unchanged: it echoes that digest.
 */
export const unchanged = (response, sent) => sent !== null && response.status === 204 && response.headers.get(digestHeader) === sent;
