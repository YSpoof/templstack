## ADDED Requirements

### Requirement: Shard options at registration
`ui.NewShard0` to `ui.NewShard3` SHALL take, after the component function,
any number of `ui.ShardOption` values, made only by `ui.Debounce` and
`ui.Every`. A shard without options SHALL behave and render exactly as
before. An option kind given twice SHALL make the constructor panic, naming
the shard.

#### Scenario: Registration with an option
- **WHEN** a program declares `ui.NewShard1("hello.results", Results, ui.Debounce(300*time.Millisecond))`
- **THEN** it starts and `@results.Component(query)` renders the component in place

#### Scenario: Same option twice
- **WHEN** a shard is created with `ui.Every(time.Second), ui.Every(2*time.Second)`
- **THEN** the program panics while starting, naming the shard

### Requirement: Option limits
`ui.Debounce(d)` SHALL panic unless 1 ms <= d <= 10 s, and `ui.Every(d)`
unless 1 s <= d <= 24 h; both SHALL round to whole milliseconds. The limits
SHALL be those of the shared table `browser/testdata/shards.json`.

#### Scenario: Polling too fast
- **WHEN** a program calls `ui.Every(100*time.Millisecond)`
- **THEN** it panics, naming the minimum of 1 s

### Requirement: Debounced requests
For a shard registered with `ui.Debounce(d)`, a change of a signal argument
SHALL send the request only after `d` passed without a further change of
its signal arguments, with the values current then. The signal and the
bindings that read it SHALL update at once. `Pending()` SHALL be true from
the change until the answer for the latest values is shown. `Refresh()`, a
deferred or lazy load and polling SHALL NOT wait for the delay.

#### Scenario: Burst of keystrokes
- **WHEN** a visitor types `golang` into a field bound to the argument of a shard with a debounce of 300 ms, one key every 100 ms
- **THEN** one shard request is sent, 300 ms after the last key, carrying `golang`

#### Scenario: Spinner while typing
- **WHEN** the first key is typed
- **THEN** `results.Pending()` is true at once, and stays true until the answer for `golang` is shown

#### Scenario: Refresh skips the delay
- **WHEN** a handler runs `results.Refresh()` while a debounced change waits
- **THEN** one request is sent in the next flush and none when the delay would have ended

### Requirement: Polling
For a shard registered with `ui.Every(d)`, each instance on the page SHALL
render again `d` after its last request ended, the first time later by a
random part of up to a tenth of `d`. A request SHALL never be sent
by the timer while one of the instance is queued or under way. The timer
SHALL stop when the instance's part of the page is released. A poll SHALL NOT
empty navigation's cache of fetched pages.

#### Scenario: Live counter
- **WHEN** a page places a shard registered with `ui.Every(5*time.Second)` and stays visible for 16 s without other requests
- **THEN** three requests are sent, at about 5, 10 and 15 s, each up to 0.5 s later

#### Scenario: Released
- **WHEN** the shard's parent renders again without it, or the visitor navigates away
- **THEN** no further poll is sent

### Requirement: Polling pauses and backs off
While the document is hidden no poll SHALL be sent; a poll that came due
SHALL be sent when the document becomes visible. After a failed request the
wait SHALL double, up to 8 times the interval, and return to the interval
after a success. After an answer with a 4xx status other than 408 and 429,
polling SHALL stop until the next argument change or `Refresh()`.

#### Scenario: Hidden tab
- **WHEN** the document is hidden for a minute and then shown
- **THEN** no request is sent while it is hidden and one is sent when it is shown

#### Scenario: Failures
- **WHEN** polls of a 5 s shard keep failing
- **THEN** the waits are 10, 20, 40, 40 s, and after one success 5 s again

#### Scenario: Signed out
- **WHEN** a poll is answered with 401 after the visitor signed out in another tab
- **THEN** no further poll is sent until the shard's arguments change or it is refreshed

### Requirement: Lazy placement
`@results.Lazy(args..., fallback)` on `ui.Shard0` to `ui.Shard3` SHALL place
the shard as `Defer` does, with the word `lazy` in place of `defer`. The
browser SHALL load it when the first element of its fallback comes within
200 px of the viewport, through `IntersectionObserver`. Without an element in
the fallback or without `IntersectionObserver`, it SHALL load when bound, as
a deferred shard. Inside a render again `Lazy` SHALL render like `Component`.

#### Scenario: Below the fold
- **WHEN** a page places `@comments.Lazy(post, Placeholder())` far below the viewport
- **THEN** no request is sent at page start, and one when the visitor scrolls the placeholder into view

#### Scenario: No observer
- **WHEN** the browser has no `IntersectionObserver`
- **THEN** the shard is requested as soon as the page is bound

#### Scenario: In a render again
- **WHEN** a shard whose content places `@detail.Lazy(id, Spinner())` renders again
- **THEN** the answer holds the detail's content between ordinary shard comments and no spinner

### Requirement: A lazy shard before its first load
Before a lazy shard's first load, `Refresh()` and changes of its arguments
SHALL send nothing; the load SHALL carry the values current then.

#### Scenario: Refreshed before it is seen
- **WHEN** a procedure's answer names a shard placed lazily fifty times below the fold
- **THEN** no request is sent until an instance comes near, and that instance's load carries the current arguments
