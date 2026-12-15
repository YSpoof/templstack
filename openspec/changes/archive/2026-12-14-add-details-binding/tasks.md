# Tasks

## 1. Server and generator

- [x] 1.1 `ref.OpenRef` in rx/ref/bind.go, with tests: `open` for a true bool, none for false, panic for a non-bool binding; `BindFieldRef` and `BindAtRef` wrapped
- [x] 1.2 Generator: `OpenRef` around the bool form on `<details>`, the content form for a `<details>` with its own `open`, refusals of a non-bool and of options; golden and error cases
- [x] 1.3 `rx.Bind` doc comment names `<details>`

## 2. Browser

- [x] 2.1 `detailsModel` in browser/model.js: follow into `open`, write from `toggle` when it differs
- [x] 2.2 Node tests: both directions, no loop, two elements on one signal, named group, a shard update with the signal true and with another server value, BindField and BindAt
- [x] 2.3 Chrome end-to-end test: summary click and text, close button, a refreshed shard three times, a named group of three

## 3. Example and docs

- [x] 3.1 Example with a bound `<details>` and a close button; README
- [x] 3.2 docs/templates.md: `<details>` among Bind's elements, why not `open?={ ... }`; docs/reference.md if elements are listed
