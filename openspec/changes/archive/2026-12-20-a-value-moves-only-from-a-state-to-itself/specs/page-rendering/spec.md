## ADDED Requirements

### Requirement: The table echoes the request's values, and cannot be broken out of
The page's signal table SHALL carry the value of a `Query` key that is a render
key although no marker reads it (requirement "Render keys" in `url-state`), and
a `State` whose initial value comes from the request (a query value, a path
parameter, a header) once a marker captures it or a shard makes it. Whatever
the request holds SHALL be written in the table as data and SHALL NOT end the
comment that holds it: the table is JSON inside one comment `<!--ts= ...-->`
whose `-`, `<`, `>` and `&` are written as `\u002d`, `\u003c`, `\u003e` and
`\u0026`, so that no `-->`, `--!>`, `<!--` or `</script>` occurs in it, and the
JSON decodes to the values as they were.

#### Scenario: A hostile query value
- **WHEN** a page whose render key `q` seeds a `State` that a marker captures is rendered for `/?q=` followed by `--><script>alert(1)</script>`, `--!>`, `<!--`, `<!-->`, `</script>`, `a&amp;b`, U+2028 and U+2029, the control characters U+0000, U+0001, U+001F and U+007F, a carriage return and a line feed, or `"\`
- **THEN** the table is one comment that holds no `-`, `<`, `>` or `&` after its first brace, and its entries hold the seeded state's value (the query value and `!`) and the key's value, decoded unchanged (`rx` `TestRenderKeyHostileValueInTheTable`)
