# Tasks

## 1. Fixed words in the examples

- [x] 1.1 The root's error page of `examples/layouts` says `Nothing lives at this address.` for `/nowhere`, inside the root layout, with status 404 (`examples/layouts` `TestLayouts`)
- [x] 1.2 The error page of `examples/params` says `No page answers this address.` for `/users`, inside the layout (`examples/params` `TestParameters`)
- [x] 1.3 The error page of `examples/routing` says `Nothing lives at this address.` for `/books/two` and `/nowhere`, inside the layout (`examples/routing` `TestRoutes`)
- [x] 1.4 The error page of `examples/statuses` says `Only the lead of the team may enter this page.` for a refused `/staff`, as a document and in place, and `Nothing lives at this address.` for `/nowhere`, whose page does not hold `nowhere` (`examples/statuses` `TestStaffRoom`, `TestChosenStatuses`)

## 2. The framework still lets an error page read the request

- [x] 2.1 An error page that writes `ui.Request(ctx).URL.Path` renders that path escaped for `/missing` and `/posts/missing` (`internal/integration` `TestRoutes`)
