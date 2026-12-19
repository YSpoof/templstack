# Tasks

- [x] 1.1 `.md` and `.csv` are text types of the table; the table's types for `.txt`, `.json`, `.webmanifest`, `.wasm`, `.js.map`, `.svg`, `.avif`, `.webp`, `.woff2`, `.ico`, `.xml`, `.pdf`, a name with no extension and one the host registered (`.zzhost`), each with `nosniff` (`ui` `TestFilesContentTypesFixed`)
- [x] 1.2 The known and unknown extensions of a plain set keep their types (`ui` `TestFilesContentTypes`)
- [x] 2.1 A query is never a version: `?v=1` and `?v=` of 24 hexadecimal digits on a plain address answer 200 with `no-cache`; the hashed address with `?v=1` keeps `public, max-age=31536000, immutable` (`ui` `TestFilesQueryNoVersion`)
- [x] 3.1 A set behind `ui.HostsFunc`: the allowed host gets 200, another host and an empty one 403 (`ui` `TestFilesBehindHostRule`)
- [x] 4.1 Every answer for `icons.svg`, `img/DOC.SVG`, `feed.xml` and a streamed `big.svg` carries exactly one `Content-Security-Policy: script-src 'none'`, on GET, gzip, HEAD, 304 and range answers, at the plain and the hashed address, in production and development mode; `logo.png`, `app.js`, `app.css`, `data.json`, `notes.md`, `page.html` and `site.webmanifest` carry none (`ui` `TestFilesNoScriptDocuments`, `ui/filesbox_test.go`)
- [x] 4.2 A policy the application sets before the set serves stays: the set adds its own beside it for `.svg` and `.xml`, and adds none for `logo.png` and `app.js` (`ui` `TestFilesNoScriptBesideApplicationPolicy`)
- [ ] 4.3 Chrome: a sprite still draws as `<img>`, a CSS background and `<use>`; the active SVG runs no script in an object, an embed, an iframe or opened directly, and neither does the XML file; the same files served without the policy do (`examples/files` `TestFilesNoScriptInTheBrowser`, written, not run)
