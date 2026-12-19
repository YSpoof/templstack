## MODIFIED Requirements

### Requirement: Batched resource requests
The browser SHALL send the sets of one resource name that one update
wants in one request, at most 32 sets each, more in further requests,
each set once; with `ui.Debounce` it SHALL send after the delay without a
new want. Sets that no binding shows when the request is built SHALL NOT
be sent. A refresh SHALL send the sets wanted in its update with it, the
debounced ones included, and none of them again after the delay.

#### Scenario: Twenty rows
- **WHEN** forty rows read `price.Get(ctx, row.ID)` for forty ids the page does not hold
- **THEN** two requests carry 32 and 8 sets

#### Scenario: A debounced burst
- **WHEN** a debounced resource's argument changes five times within the delay
- **THEN** one request carries the last set only

#### Scenario: A change and a refresh in one turn
- **WHEN** a handler changes a debounced resource's argument and calls `Refresh()`, in either order
- **THEN** one request carries the new set at once, and none follows the delay
