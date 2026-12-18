# Tasks

- [x] 1 A navigation made before the view navigation exists loads the view of its route once it is made, a press before and a click after, or both before (`browser/test/navigate.viewLoad.test.mjs`: "a press before the view navigation exists, the click after ...", "a press and its click before the view navigation exists ...")
- [x] 2 A page fetched ahead loads its view's module, the next navigation is the browser's (`navigate.viewLoad.test.mjs`: "a link marked hover to a page whose view is not loaded ...")
- [x] 3 A module that fails to load is imported once and its route stays the server's (`navigate.viewLoad.test.mjs`: "a view module that fails to load after a page fetched ahead ...")
- [x] 4 A slash tree, either form of the address (`navigate.viewLoad.test.mjs`: "a slash tree: to/x/ marked hover ...", "a slash tree: to/y marked hover ...")
- [x] 5 In Chrome (`examples/slash` `TestSlashEarlyPressLoadsTheView`)
- [x] 6 Documentation: `docs/pageviews.md`
