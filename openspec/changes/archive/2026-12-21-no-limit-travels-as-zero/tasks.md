# Tasks

## 1. The server writes 0

- [x] 1.1 A procedure declared with `ui.TimeLimit(ui.NoLimit)` ends its entry with `0`, every other limit its whole milliseconds, the default nothing (`ui` `TestTimeLimitInPayload`; `internal/render` `TestProcLimitInComment`)
- [x] 1.2 `ui.NoLimit` travels as the shared table's `noLimit`, and the table's whole numbers are accepted by a declaration exactly when it marks them valid (`ui` `TestSharedTimeLimits`; `browser/testdata/procedures.json`: `timeLimits`)
- [x] 1.3 A form declared with `ui.TimeLimit(ui.NoLimit)` writes `0` as the eighth member of its marker and of its descriptor, in a table comment too (`ui` `TestFormTimeLimitMember`; `internal/render` `TestFormLimitInComment`)
- [x] 1.4 The server's reader of a table's descriptors accepts `0`, `300` and 2^31-1 as the eighth member, and refuses -1, -2, 2^31, 1.5, `"300"` and a ninth member (`internal/render` `TestFormDescriptorTimeLimit`)
- [x] 1.5 A table comment of procedures and forms of every limit is JSON after the browser's unescaping, and the reader of the server's table takes it (`internal/render` `TestProcLimitInComment`, `TestFormLimitInComment`)
- [x] 1.6 A table comment holding every kind of capture that writes a number is JSON, and each marker payload stays JSON once escaped as a comment (`internal/render` `TestCommentPayloadsStayJSON`)
- [x] 1.7 The test client reads a table comment whose entry and descriptor have no limit (`ui/uitest` `TestNoLimitProcedureInTable`)

## 2. The browser reads 0

- [x] 2.1 A procedure entry's limit is read in 0 to 2^31-1, and refused below 0, as a fraction or above 2^31-1, from the shared table (`browser/test/procedure.limit.test.mjs`: `call limits follow the shared table`; `runtime.policy.test.mjs`: `a procedure entry of another form skips its binding`; `limit.wire.test.mjs`: `a table comment's procedures and forms without a limit read as none`)
- [x] 2.2 `wordLimit` reads the default without a number, `noTimeLimit` for `0`, else the milliseconds (`limit.wire.test.mjs`: `a limit word's milliseconds: the default without it, none for 0`)
- [x] 2.3 A procedure whose entry ends with `0` sets no timer: pending ten minutes later, and 2^31-1 ms later, nothing failed or aborted (`procedure.limit.test.mjs`: `an entry's own limit: 100 ms fails at 100 ms, none never fails and sets no timer`)
- [x] 2.4 A form descriptor of eight members is read with `300` or `0`, and refused with -1, -2, 2^31, 1.5, `"300"` or `null` (`limit.wire.test.mjs`: `a form descriptor of eight members holds a time limit`)
- [x] 2.5 A form marker ending with `300` or `0` binds, one ending with -1 or -2 is skipped with a console error (`limit.wire.test.mjs`: `a form marker whose limit is negative is malformed and skipped: 0 is none`)
- [x] 2.6 A form's marker carries its limit last with every list before it (`limit.wire.test.mjs`: `a form's marker carries its limit last, with every list before it`)
- [x] 2.7 A form marker ending with `0` sets no timer (`browser/test/form.limit.test.mjs`: `a marker's limit of 300 ms fails then; 0 sets no timer`, `files: once the body is sent the answer has 30 s, the marker's limit`)
- [x] 2.8 A form with `0` and files: 60 s without upload progress still fails, no answer timer runs once the body is sent, a body that never reports is bounded by 60 s (`browser/test/limit.rest.test.mjs`: the three `files under ui.NoLimit` tests)
- [x] 2.9 A table comment's procedures and forms without a limit read as none (`limit.wire.test.mjs`: `a table comment's procedures and forms without a limit read as none`)

## 3. In a real browser

- [x] 3.1 `Rename` (`internal/coherence/pages/view/data.go`) and `Profiles` (`formsdata.go`) are declared with `ui.TimeLimit(ui.NoLimit)`; the pages that capture them bind (`internal/coherence/pages` `TestPagesCoherence`, run at integration)
