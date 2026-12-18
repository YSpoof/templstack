## MODIFIED Requirements

### Requirement: Resources after a mutation
When a procedure call or a form submission is sent, the browser SHALL drop
the sets nothing shows, and a refreshed set that nothing shows when its
request is built SHALL be dropped, not kept with its old value. The names of `X-Templstack-Resources` SHALL be
asked again, one request per name with every set the page shows, unless
the answer refreshes the page. A set whose item the answer carries (a
resource declared with `ui.Refreshes`, see `single-flight`) SHALL not be
asked for; the other sets of the name, those that did not ride, SHALL be.

#### Scenario: A call refreshes posts
- **WHEN** a call's answer carries `X-Templstack-Resources: posts.list` while the page shows pages 1 and 2 of it
- **THEN** one request carries the sets of 1 and 2

#### Scenario: A set did not ride
- **WHEN** the answer carries `X-Templstack-Resources: posts.list` and `null` for the one set the page shows
- **THEN** one request carries that set, and the page shows its answer

#### Scenario: A set rode
- **WHEN** the answer carries `X-Templstack-Resources: posts.list` and the item of the one set the page shows
- **THEN** no resource request is sent
