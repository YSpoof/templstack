## MODIFIED Requirements

### Requirement: Member v
In development, a page render whose region recorded a view SHALL write
member `v` `[FILE, PAYLOAD, READS]`, READS every resource read of the
region with a value; the first record in the region's own scope SHALL win. When the
result of one of those reads holds text that is not valid UTF-8, the table
SHALL leave out member `v`, a warning naming the resource and holding no text
of the result SHALL be logged, and the render SHALL NOT fail for it.

#### Scenario: Region reads only
- **WHEN** a layout and the page region each read a resource
- **THEN** member `v` lists the region's read only

#### Scenario: No record
- **WHEN** the record is made in a shard, outside the region, for an unregistered key, or outside development
- **THEN** no member `v` is written

#### Scenario: A page called as a component
- **WHEN** the region of a route calls another page's component, which records its own view first
- **THEN** member `v` names the route's view only

#### Scenario: Both routes of a page with a tail
- **WHEN** a page with a rest parameter is loaded without the tail
- **THEN** it carries member `v` as with it

#### Scenario: Strict shape in the browser
- **WHEN** the browser reads a table whose member `v` is malformed
- **THEN** the whole table is refused, as for any member

#### Scenario: A result that cannot travel
- **WHEN** a development page of a view reads, without a consumer, a resource whose result holds text that is not valid UTF-8, on a `GET` navigation and then a view navigation that sends the read
- **THEN** the page answers 200 with U+FFFD in its place and no member `v`, one warning names the resource and no failure is told; the view navigation answers 200 with the page and the hook is told once, with kind `resource` and the name (`ui` `TestInvalidTextOfAnUnfollowedReadInDevelopment`; `internal/render` `TestInvalidTextOfAResource`)

## ADDED Requirements

### Requirement: A view navigation whose read cannot travel
A view navigation whose read gave a result with text that is not valid UTF-8
SHALL be answered as the page's `GET` navigation, and its failure SHALL be told
to the error hook once: with kind `page` when that render fails on the same
read, with kind `resource` when it shows the read, one the browser does not
follow.

#### Scenario: A read with such text
- **WHEN** a view navigation sends a read whose resource returns such text to a page that reads it
- **THEN** the answer is 500, the hook is told once with kind `page` and an error naming `ui: resource "NAME": value`, and nothing holds the text (`ui` `TestInvalidTextOfAViewNavigation`)
