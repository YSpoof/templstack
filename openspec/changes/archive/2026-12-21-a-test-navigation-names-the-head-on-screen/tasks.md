# Tasks

## 1. NavigateFrom and LoadsDocument

- [x] 1.1 From a page of the same head the page comes whole; the request is a `GET` with `X-Templstack-Navigate: 1` and the one `X-Templstack-Head` of the page on screen (`ui/uitest/navigatefrom_test.go`: `TestNavigateFromSameHead`)
- [x] 1.2 From a page of another head the answer is the short answer, no redirect, not viewed, no body, with the build and `Cache-Control: no-store`, and it consumed nothing: the flash waits for the `Get` that follows (`TestNavigateFromOtherHead`)
- [x] 1.3 A redirecting destination still answers its redirect (through `ViewNavigate` naming another head), and `Navigate` names no page on screen: no head sent, page whole (`TestNavigateFromRedirectAndNavigate`)
- [x] 1.4 A page on screen with no head sends none, so the page comes whole; a nil `from` and a path that is no path fail the test (`TestNavigateFromNoHead`)
- [x] 1.5 `LoadsDocument()` is true for a `204` with the page's build and no redirect only (`TestLoadsDocument`)

## 2. ViewNavigate names the head

- [x] 2.1 `ViewNavigate` sends the head of the page on screen, none when it has none; the same frame gets the frame document whatever head is named; another frame and another head gets the short answer (`TestViewNavigateHead`)
- [x] 2.2 From a page of another frame the answer holds no item: the short answer for another head, the page whole when the page on screen names none (`ui/uitest/viewnavigate_test.go`: `TestViewNavigateOtherFrame`)

## 3. Docs

- [x] 3.1 The docs snippet of `NavigateFrom` is a test (`ui/uitest/example_test.go`: `TestNavigateFromThePage`); `docs/testing.md`, `docs/packages.md` and `docs/navigation.md` (head depending on state: the first navigation in place after the change is a document load) say it
