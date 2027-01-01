# Tasks

- [x] 1.1 `ui.EndSessions` ends every connection of the ids given and no other; empty, unknown and repeated ids and no id end nothing; the session stays usable (`ui` `TestEndSessions`)
- [x] 1.2 The id of `ui.Session` ends the connections in the secure and in the plain cookie form (`ui` `TestEndSessionsOfSignIn`)
- [x] 1.3 A connection at its checks is ended after its open frame (`ui` `TestEndSessionsDuringChecks`)
- [x] 1.4 Calls from several goroutines beside connects and sign-outs (`ui` `TestEndSessionsConcurrent`)
- [x] 2.1 The function is listed among the exported names (`ui/exported_test.go`)
- [x] 3.1 The docs say so (`docs/securityanswers.md`, `docs/sessions.md`, `docs/liveshards.md`, `docs/packages.md`)
