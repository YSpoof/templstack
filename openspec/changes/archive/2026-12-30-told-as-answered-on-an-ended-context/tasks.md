## 1. The error hook hears the status answered on an ended context

Tests are in `ui`: `endedfailure_test.go` and `resourceserve_test.go`.

- [x] 1.1 A page's and a resource's own failure is told with 503, with 500 once the client left (`TestFailureOfAnEndedRequestToldAsAnswered`)
- [x] 1.2 A resource's panic after a deadline is told with 503 (`TestResourceEndpointDeadline`)
- [x] 1.3 Page data request, view navigation, rider, chosen and refused statuses (`TestEndedRequestToldOnEveryPath`)
- [x] 1.4 A direct stream's own error before its first frame is told with 503 (`TestEndedRequestToldOnEveryPath`: `stream`, `stream,_outside`)
- [x] 1.5 A stream's error is not told once its client left (`TestEndedStreamClientGoneNotTold`)
- [x] 1.6 Whether the client left is read once for the status told and the answer (`TestClientLeavesWhileTheFailureIsTold`)

## 2. Docs

- [x] 2.1 `docs/serveranswers.md`: no test, read against the code
