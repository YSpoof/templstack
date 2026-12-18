# Tasks

- [x] 1.1 The first-load check renders the view with the page's query: a bound input, a condition on the query and an island's argument agree with the server's markup, for a query that is present, absent, empty and hostile (`browser` `blockPage.test.mjs`: `URL state starts from the page's query: a bound input, a condition and an island's argument agree`)
- [x] 1.2 The coherence suite writes the same region for controls of every kind bound to URL state with the query absent, present, empty, repeated and hostile (`internal/coherence/pages` `TestPagesCoherence`: pages `bindquery`, `bindsearch`)
- [x] 1.3 The same for storage signals, a snapshot and states from expressions (`internal/coherence/pages` `TestPagesCoherence`: page `bindstorage`)
- [x] 2.1 `Resources()` lists exactly the tree's resources, sorted, with argument types, `ZeroArgs()` and the live flag (`ui/uitest` `TestResourcesListTheTree`)
- [x] 2.2 Two clients of two trees list and reach their own tree's resources only (`ui/uitest` `TestResourcesTwoTrees`)
- [x] 2.3 `ResourceByName` reaches a guarded resource through its middleware: anonymous refused with 403, a member answered (`ui/uitest` `TestResourceByNameAnonymous`)
- [x] 2.4 Its arguments are those `Resource` sends, and a resource's zero arguments are answered (`ui/uitest` `TestResourceByNameArguments`)
- [x] 2.5 A name the handler does not serve, one of another tree and a wrong number of arguments fail the test (`ui/uitest` `TestResourceByNameMisuse`)
- [x] 2.6 The guide's test that every resource refuses an anonymous visitor runs as an example (`ui/uitest` `TestResourcesRefuseAnonymous`)
- [x] 3.1 `nil` given to a component's `*string` parameter in a view is `null`, in the page's view source and in the coherence page's markup (`internal/templgen` `TestPageViewSources`, `TestPageViewsChangeOnlyTheirLines`: `testdata/pageviews/views.js.golden`, `views.diff.golden`; `internal/coherence/pages` `TestPagesCoherence`: page `Optional`). Already required by "An optional string parameter in a view": no delta.
