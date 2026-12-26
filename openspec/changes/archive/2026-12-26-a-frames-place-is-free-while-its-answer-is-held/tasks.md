## 1. A place among the four

- [x] 1.1 A held answer and the frames behind it hold no place; one follow-up each at the release, four at a time (Node `runtime.livePlaces.test.mjs`, "held answers and the frames behind them hold no place; the release sends one follow-up each, four at a time")
- [x] 1.2 A frame behind a request under way holds none, and its follow-up takes its turn in the queue (Node `runtime.livePlaces.test.mjs`, "two requests under way with frames behind them leave two places")
- [x] 1.3 An instance followed and also waiting for its turn asks once (Node `runtime.livePlaces.test.mjs`, "an instance that waits for its turn while its request is under way asks once more, not twice")
- [x] 1.4 A click that changes an argument, or refreshes, during the hold carries the frames (Node `runtime.livePlaces.test.mjs`, "a click that changes an argument carries the frames of the held answer: no follow-up, every place free", "a click that refreshes the shard carries the frames of the held answer: no follow-up, every place free")
- [x] 1.5 A page released during the hold sends no follow-up and leaves every place free (Node `runtime.livePlaces.test.mjs`, "a page released while its answers are held sends no follow-up and leaves every place free")

## 2. Debounced waits

- [x] 2.1 A wait's request that replaces a frame's request keeps its one place (Node `coveredOwed.inFlight.test.mjs`, "a frame's follow-up moved to a wait's request leaves one place held with it")
- [x] 2.2 A cancel during a wait leaves the frame to the wait's request (Node `coveredOwed.inFlight.test.mjs`, "a cancel during a wait with a poll due and a frame pending reschedules the poll and leaves the frame to the wait's request")

## 3. Docs

- [x] 3.1 `docs/runtimeevents.md`: the sentence on places kept by held answers is gone; no test, read against the code
