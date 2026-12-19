# Tasks

- [x] 1.1 An update inside the debounce drops the pending run: unkeyed rows removed or reordered, keyed rows reordered, a handler that now captures another record, a field with an id outside any list, the same signal rendered with another value; the handler runs for the next event (`browser` `handler.pendingRunDropped.test.mjs`)
- [x] 1.2 An index captured in an unkeyed list, the row removed inside the debounce: no run for another record (`browser` `handler.pendingRunDropped.test.mjs`)
- [x] 1.3 A field kept by the update: the run is dropped and the next event runs the new handler; a field removed: dropped too (`browser` `model.handover.test.mjs`)
- [x] 2.1 A connection remade because the session changed asks every failed member again, a final status too (`browser` `live.askAgain.test.mjs`)
- [x] 2.2 A connection that dropped and came back, and `online`, ask again only the member that got no answer; after the remade connection opened, a drop and reopen does not ask a final status again (`browser` `live.askAgain.test.mjs`)
- [x] 3.1 Delta specs carry the corrected requirements, archived with the change (`openspec validate --all`)
