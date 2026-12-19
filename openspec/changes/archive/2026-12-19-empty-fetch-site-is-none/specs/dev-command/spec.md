## MODIFIED Requirements

### Requirement: Development stream protections
The development stream SHALL answer 403 to a request whose `Sec-Fetch-Site`
header is present and is neither `same-origin` nor `none`; an empty value
SHALL count as none. The stream SHALL
end when the server shuts down, also when the shutdown begins right after the
stream opened.

#### Scenario: Cross-site request
- **WHEN** a request to `/_templstack/dev/events` carries `Sec-Fetch-Site: cross-site`
- **THEN** the response has status 403 and no stream is opened

#### Scenario: Empty Sec-Fetch-Site
- **WHEN** a request to `/_templstack/dev/events` carries `Sec-Fetch-Site` with an empty value and no `Origin`
- **THEN** the stream opens, as without the header (`TestDevEventsSecFetchSiteValues`)

#### Scenario: Shutdown just after opening
- **WHEN** the server begins to shut down right after a client opened the stream
- **THEN** the stream ends and the shutdown completes
