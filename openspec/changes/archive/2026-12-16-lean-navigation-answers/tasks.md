## 1. Implementation

- [x] 1.1 `navigating(ctx)` in `ui/render.go`; `Scripts` skips the links for a navigation
- [x] 1.2 `servePage` adds `Vary: X-Templstack-Navigate` to the page answer of GET and HEAD, error pages included
- [x] 1.3 Tests in `ui/leannav_test.go` and `ui/uitest/client_test.go`
- [x] 1.4 Docs: navigation, reference, server
