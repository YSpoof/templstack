# Design

## Context

See proposal.md. The generated `Handler()` redirected only unclean paths
(`templstackClean` on `r.URL.EscapedPath()`), tested the browser files on the
decoded `r.URL.Path`, and handed the rest to an `http.ServeMux`, which
matches each segment percent-decoded (net/http `firstSegment` in
routing_tree.go, `pathUnescape` in pattern.go; patterns are decoded the same
way). So every percent-encoding of a literal segment matched. The mux also
treats a segment that decodes to `/` as the trailing-slash marker
(`matchPath` skips wildcards for `seg == "/"` and looks up the child `/` that
`{$}` and a trailing slash register), so `/%2F` matched `/{$}`. The mux
itself redirects only unclean paths and `/tree` to `/tree/`; a malformed
escape never reaches a handler: `http.ReadRequest` parses the target with
`url.ParseRequestURI` and the server answers 400.

## Goals / Non-Goals

**Goals:**
- One spelling per path for everything behind the generated handler, the
  one typed links write, so a link never redirects.
- `Serves` and `Handler` agree.

**Non-Goals:**
- Browser code (`browser/navigateRules.js` decodes segments before it
  matches the page list); reported, not changed.
- Paths that `ui.Page` sees behind a mux of the application's own.

## Decisions

- Canonical spelling: the normal form of RFC 3986 section 6.2.2, per
  segment of the escaped path (split at `/`): every escape in upper-case
  hex; an escape of an unreserved character (ALPHA, DIGIT, `-`, `.`, `_`,
  `~`) decoded; every other escape and every raw character left as it is
  (`EscapedPath` holds only valid escapes, unreserved and reserved
  characters). Then clean as `ServeMux` does, keeping a trailing slash: one
  redirect for a path both unclean and non-canonical. A segment written
  escaped that would become `.` or `..` keeps its dots escaped (`%2E`): the
  mux and the earlier rule treat it as data (a value that names no page).
  The result is a fixed point. One generated helper, `templstackCanonical`,
  replaces `templstackClean`.
- Not `url.PathEscape` of the decoded segment, a first version: it gave
  links built with `encodeURIComponent` (which escapes `$&+,:;=@` and leaves
  `!'()*` raw) a 307, and the runtime fetches pages with
  `redirect: "manual"`, so such a link loaded as a document instead of in
  place (`TestMainInTheBrowser` hung on its forged `/posts/` link). RFC 3986
  holds a reserved character and its escape different, so both stay; the
  mux gives a parameter the same decoded value for both.
- Literal segments have one spelling all the same: the generator allows only
  letters, digits, `-`, `.` and `~` in file and directory names that become
  segments (`validSegment` in `internal/routes/check.go`), so a literal
  holds no reserved character, and a non-ASCII letter has one escape once
  hex case is normalised.
- Typed links emit `url.PathEscape` output, which is canonical: unreserved
  characters raw, escapes upper case. A value holding `/` becomes one
  segment with `%2F` and comes back as the same value.
- The redirect is the existing one: 307, every method, target built from the
  canonical path and the raw query only.
- `templstackAsset` takes the canonical escaped path; `_templstack` has no
  character to escape, so the prefix test works on segments.
- `templstackFound` returns false for a path with a segment exactly `%2F`
  (uppercase after canonicalising): the mux's slash confusion. A typed link
  refuses the text `/`, the only value that would produce such a segment.
- `ui.Rules` (`ruled`) compares the canonical spelling with its own copy,
  `canonicalPath`, so the handler's 307 comes before any rule.
- `ui.Assets()` answers 404 when `r.URL.EscapedPath() != r.URL.Path`: every
  name it serves matches `[A-Za-z0-9._-]` or is a fixed ASCII file name, so
  only the plain spelling is a name. 404, not a redirect: behind the
  generated handler the path is already canonical, and mounted alone the
  runtime only requests plain names.

## Risks / Trade-offs

- A parameter value with a reserved character has two spellings, raw and
  escaped; a cache may hold both. Literal paths, which rules of an
  application name, have one.
- `/docs/%2e%2E` was a 404 for its parameter; it is now a 307 to
  `/docs/%2E%2E`, then the same 404.
