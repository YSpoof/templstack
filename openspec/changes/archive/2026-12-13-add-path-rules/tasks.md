# Tasks

Every command runs through `scripts/test.sh`, `scripts/e2e.sh` or
`scripts/capped.sh`. The tasks assume the recommended answers to the open
questions of `design.md`. `add-redirects` is built; nothing else is needed
first. Group 1 comes first; groups 2 and 3 can be built in parallel after it.

## 1. Rules (`ui`)

- [x] 1.1 Add `Rule` and `Rules` with every refusal at construction: pattern through a `ServeMux` (its panic wrapped with the rule), no method or host, not under the framework prefix, `Redirect` xor `Header`, `Status` 301/302/303/307/308 and only with `Redirect`, conflicting redirect patterns naming both, header names and values of design decision 7 (new `ui/rules.go`); verify with `ui/rules_test.go` for each scenario of "Declaring path rules" and "Headers a rule may not set"
- [x] 1.2 Build destinations: wildcards only in the path part, rest only last, names from the pattern; sample build checked with `redirectAllowed` at construction (absolute origins admitted before); per-segment `url.PathEscape`; query kept when the destination has none, fragment after it; runtime check through `refuseRedirect` as a guard (`ui/rules.go`); verify with the table `ui/testdata/rules.json` (pattern, destination, path, query, expected destination or "no match") read by `ui/rules_test.go`, covering each scenario of "Redirect destinations of path rules" and "Destinations are checked when the rules are made"
- [x] 1.3 Serve: target `*`, unclean escaped paths and the framework prefix to `h`; requests with `%2F`, `%5C`, `%00` or a `.`/`..` segment match nothing; header rules in order; the most specific redirect through `answerPageRedirect` with `currentBuild()`; the mux's trailing-slash redirect is no match (`ui/rules.go`); verify with `httptest` cases in `ui/rules_test.go` for each scenario of "Order of path rules", "Matching path rules", "Answers of redirect rules" and "Headers by path" (the digest case through a `ui.Page` with a policy rule), and by running the unclean-path and `/%5Ftemplstack` rows of `internal/routes/handlertest` against `Rules(Handler())` of a golden tree

## 2. Docs

- [x] 2.1 Write "Redirects and headers by path" in `docs/routing.md` (form, pattern syntax, order, rules over pages, destinations and escaping, query, answers in place, headers and refusals, rules beside directory middleware); add to `docs/security.md` the open redirect through decoded wildcards and why `Cache-Control` is refused; add `Rules` and `Rule` to `docs/reference.md`; verify the snippets compile as an `Example` in `ui/rules_example_test.go`

## 3. Example and end-to-end

- [x] 3.1 Wrap the example's handler in `examples/hello/main.go` (`func app() http.Handler`) with redirect rules (`/blog/{rest...}` to `/posts/{rest...}`, 308; `/posts/latest` to `/posts/3`, 307, a rule over the page pattern `/posts/{id}`) and a header rule (`/`, `X-Frame-Options: DENY`: on every page, so the head digests stay equal and links stay in place); verify with the example's server test `examples/hello/main_test.go` (document load 308, navigate fetch 204, header present, `/_templstack/runtime.js` without it)
- [x] 3.2 Extend the example's Chrome test of the later pages, once per driver (`examples/hello/e2e_more_test.go`, `examples/hello/e2eMore.js`): a link to `/posts/latest`, a rule over the page pattern `/posts/{id}`, shows `/posts/3` in place; a link to `/blog/1` is no page of the list, so the browser loads it as a document and follows the 308 (checked by the server test, not in Chrome); verify `scripts/e2e.sh` passes

## 4. Integration

- [x] 4.1 Walk each scenario of the delta spec and confirm it maps to a test; verify `scripts/test.sh` and `scripts/e2e.sh` pass, no source file exceeds 800 lines, and `openspec validate add-path-rules --strict` passes
