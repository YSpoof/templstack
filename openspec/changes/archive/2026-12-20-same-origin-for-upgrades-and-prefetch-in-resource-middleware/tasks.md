# Tasks

## 1. Same origin for a GET upgrade

- [x] 1.1 `ui.SameOrigin` answers each kind of origin for a WebSocket upgrade and for a `POST` alike, and as the cross-origin check of an endpoint answers that `POST` (`ui` `TestSameOrigin`)
- [x] 1.2 It is an exported name of `ui` (`ui` `TestExportedNames`); the refusal of unsafe methods is unchanged (`ui/uitest` `TestCrossSiteRefusalIsOneAnswer`, `ui` `TestEveryEndpointRefusesAlike`)
- [x] 1.3 `docs/routing.md` (Endpoints) gives the recipe; `docs/security.md` and `docs/packages.md` name the function

## 2. A prefetch in a resource's middleware

- [x] 2.1 A read of a page data request fetched ahead, a view navigation's included, runs behind its resource's chain with `IsPrefetch` true; the click's own and a request to the resource's endpoint with the header do not (`ui` `TestIsPrefetchInResourceChain`)
- [x] 2.2 Around `Handler()` the runtime's `GET` prefetch is one, a data request fetched ahead only while `ServerNavigation(false)` is set (`ui/uitest` `TestIsPrefetchAroundHandler`)
- [x] 2.3 `docs/middlewareruns.md`, `docs/navigation.md` and `docs/sessions.md` say so, and that a prefetch declined while a flash waits ran the page's chain

## 3. Nothing kept while KeepState is off

- [x] 3.1 With `render.KeepState` off a render records no region `State` and no seed; on, both (`internal/render` `TestKeepStateOffHoldsNothing`; unchanged: `rx/ref` `TestSeedKeysMember`, `internal/coherence/pages` `TestKeepSitesEntries`)
