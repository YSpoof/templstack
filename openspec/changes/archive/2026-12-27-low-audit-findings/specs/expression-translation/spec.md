## MODIFIED Requirements

### Requirement: The server's Go holds no value of a build-target constant
Generated server Go SHALL NOT hold the value a constant of the build target
has where the generator runs: `Keep`'s names SHALL be written as the template
writes them, and a key of URL state that the seed of a `State` or `LiveState`
reads SHALL be refused at the key. A key that no seed reads is the server's
own. One exception: the registration of a password input's path
(`gen.RegisterPasswords`) SHALL hold the path this build has, with the input
type's values withheld ("A password path of the build target withholds its
values" of capability `forms`).

#### Scenario: Keep's names
- **WHEN** a page spreads `Keep` with such a constant and `"data-"+runtime.GOOS`
- **THEN** the generated Go passes the expressions (`internal/templgen` `TestTargetConstantInServerGo`)

#### Scenario: A seed's key
- **WHEN** a `State` is seeded from `Query`, `QueryFlag` or a `Derived` of one whose key is such a constant
- **THEN** generation fails once at the key, and with a constant of every target the key stands in `SeedKeys` (`TestTargetConstantInServerGo`)

#### Scenario: A password input's path
- **WHEN** a password input's path is a constant of the build target
- **THEN** the generated Go registers this build's path and withholds the input type's values, and generation succeeds with a note (`internal/templgen` `TestTargetConstantInPasswordPath`)
