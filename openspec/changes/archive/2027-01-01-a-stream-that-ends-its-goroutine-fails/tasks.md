# Tasks

- [x] 1.1 A function that ends its goroutine fails its stream: 500 before the first frame, `["fail", ID]` on the live connection after a value, and the program serves on (`ui` `TestGoexitStreamBeforeValue`, `TestGoexitAttached`)
- [x] 1.2 Logged in one line and told once, of no panic (`ui` `TestGoexitStreamTold`)
- [x] 1.3 A panic in the function's deferred call after `runtime.Goexit` is the failure logged and told (`ui` `TestGoexitThenPanic`)
- [x] 1.4 `panic(nil)` under `GODEBUG=panicnil=1` fails the stream and is logged (`ui` `TestStreamPanicsNil`)
- [x] 2.1 An error hook that ends an attached stream's goroutine leaves the page its last frame (`ui` `TestGoexitHookOfAttached`)
- [x] 3.1 A log handler and a wrapped writer that panic on an attached stream's goroutine (`ui` `TestStreamLogPanics`, `TestStreamWriterPanicsOnce`, `TestStreamWriterPanicsAlways`)
- [x] 3.2 A wrapped writer that panics on a ping (`ui` `TestStreamPingPanics`)
