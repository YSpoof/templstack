# Design

## Context

See proposal.md - Why. The accepted engineering design is
`.templstack/design-direct-uploads.md` of the main checkout; this file
records how it is built and where the build chose. Today a file field is a
`*multipart.FileHeader` and its bytes pass through the application; the
runtime makes no cross-origin request; `ui.Secret` derives one key per
purpose (`ui/secret.go`).

## Goals / Non-Goals

**Goals:** one protocol, "PUT these byte ranges to these URLs with this
header, keep one response header per part", covering S3, R2, MinIO and
GCS-XML multipart, a single presigned PUT and Azure Put Block; no
application JavaScript; the reference the form's function gets is one the
application issued and completed.

**Non-Goals:** presigned POST with fields, GCS resumable sessions, tus;
`StoredFile` beside `*multipart.FileHeader` in one form; translated
messages; `Content-MD5` per part.

## Decisions

1. **Hooks at the form's own address.** `?_form=NAME(&_key=K)&_upload=WORD`,
   so the hooks pass exactly the form's guard and middleware and run the
   page function. Rejected: four procedures per form (more names, and the
   call path skips the page's guard).
2. **Order of checks on a hook request.** `checkForm` as for any submission
   (405, no-store, cross-site 403, cross-origin 403, 412, 404 unknown form,
   400 key), then for `_upload`: word once and known (400), `Direct` (404),
   `X-Templstack-Request: 1` (403), `application/json` (415), body bounded at
   1 MiB; then the page's middleware; then `serveForm`'s placement (404) and
   page (404), then `serveDirect`: strict JSON (413, 400), the word's checks
   and token (400), the hook under `recoverPanic`, the answer.
3. **Sealed tokens.** `ts1.` + base64url(JSON payload) + `.` +
   base64url(HMAC-SHA256(key, NAME + "\n" + KEY + "\n" + "ts1." + payload
   base64)), no padding, NAME the form's and KEY the instance's ("" for the
   form itself), neither of which holds a control character (the name rule
   of `NewForm`; `render.ValidFormKey`, checked by `Form.At` and for a
   request's `_key`). Keys derived through `derivedKey` with the purposes
   `templstack directUpload begun` and `templstack directUpload stored`, so
   one kind never opens as the other. Payload: field path, ref, name,
   type, size, expiry (unix seconds, 24 h), plus part size, part count and
   collected header for a begun token; the form and instance are in the tag
   only, as a form's name has no length limit. A token over 8 KiB is
   refused before hashing: the payload's worst case under the rules is
   about 6 KiB once base64-encoded, `Ref` holding no control character.
4. **render does no cryptography.** `decodePairs` keeps a stored field's
   values raw (`FormValues.Stored`); `ui` opens them and sets the field
   (`render.SetStored`). The no-JavaScript answers come out of the same
   path: a file name does not open.
5. **The browser's PUTs go through the page's `loadFetch` with
   `onProgress`.** The runtime's transport already sends such a request
   through `upload.js` (XMLHttpRequest), which refuses an answer reached by
   a redirect (tagged `redirected`: the part fails at once) and sends no
   cookie cross-origin; `loadFetch`, unlike `fetch`, forgets no page
   navigation fetched. The request carries no `X-Templstack-Request`, and
   `Begin` may not name an `X-Templstack-*` header, so no build header goes
   to the store. The node tests fake the same `fetch` and `loadFetch`.
6. **Leaving the page.** The page's release fires on a navigation in place,
   not on a document unload: while uploads run a `pagehide` listener aborts
   the submission's controller. Cancel, the release and `pagehide` thus
   take one path: the controller's abort sends the one abort request.
7. **Test helpers reach the sealing through `ui/internal/link`,** in a new
   file `link/direct.go` (`SealStored`), so the shared `link.go` is not
   touched. A stored field without an option is simply not sent, which the
   server reads as empty.
8. **Size.** `ui/formserve.go` gains only the branch and the call;
   everything else of the server is in `ui/formdirect.go` (types, option,
   tokens, opening) and `ui/formdirecthooks.go` (serving the hooks, URL and
   header rules), each under 800 lines; the runtime's part is
   `browser/formDirect.js`.
9. **Plain HTTP as for cookies.** An http URL is taken for a plain HTTP page
   only, decided by `plainPage`, the cookies' rule (development mode, or a
   request without TLS through `ui.PlainHTTP`): behind a proxy that ends
   TLS the page is https, and the browser would block the PUT.

## Risks / Trade-offs

- [Replay of a visitor's own stored token within 24 h] → the docs tell the
  application to record the owner at `Begin` and attach a reference once.
- [Declared size is the visitor's] → `Complete` checks the real size at the
  store and returns `Invalid`.
- [Uploads finished but never submitted] → the store's lifecycle rule and
  the application's sweep; documented.
- [Replicas without a shared secret] → tokens of another replica do not
  open; documented beside `ui.Secret`.
- [CSP `connect-src 'self'` blocks the PUTs] → documented; the console shows
  the refusal and the field shows `could not be uploaded`.

## Migration Plan

Additive; no existing form changes behaviour.
