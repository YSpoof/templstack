## ADDED Requirements

### Requirement: A rider holds the generation of its answer
The browser SHALL read the member `live` of a mutation's answer, and a set
of a live resource whose item lands from the answer SHALL make its name hold
the answer's generation, as after a fill from member `l`, unless a refresh of
the page's own was asked for it after the rider left; a frame of the held
generation SHALL ask nothing, a newer one SHALL ask once for every set shown,
quietly, and after a loss the page SHALL list the generation the rider
brought. A live refresh of the same generation as the rider's SHALL not make
the rider older (both read after the same invalidation, the rider after the
mutation too); a refresh of the page's own, asked after the rider left,
SHALL win over it whatever its generation. A rider SHALL clear `Failed()` as
its own request would, and a rider for a set the page stopped showing SHALL
land in the cache, where nothing shows it. A malformed member `live` SHALL
fail the call and land nothing.

#### Scenario: The frame of the mutation's own invalidation
- **WHEN** a call's answer carries the riders of `queue.rows` with generation 9, then a frame of generation 9 arrives, then one of generation 10
- **THEN** the riders show with no resource request, the first frame asks nothing, the second one asks once for the shown sets, and `Pending()` stays false

#### Scenario: A loss
- **WHEN** the connection is lost and made again after such an answer
- **THEN** the page lists the resource at generation 9

#### Scenario: A frame before the rider lands
- **WHEN** the frame of generation 9 arrives while the call is under way and the answer then carries riders with generation 9
- **THEN** no resource request is sent and the riders show

#### Scenario: A newer frame before the rider lands
- **WHEN** a frame of generation 10 arrives while the call is under way and the answer carries riders with generation 9
- **THEN** the riders land, then one request asks for every set shown, the landed ones too, and the page lists generation 10

#### Scenario: A refresh of the page's own
- **WHEN** the page refreshes the resource after the call left and the answer then carries riders
- **THEN** the page shows the refresh's result, not the riders

#### Scenario: A rider clears Failed
- **WHEN** a set failed and the answer carries a rider for it
- **THEN** `Failed()` is false and the rider's value shows

#### Scenario: A set the page stopped showing
- **WHEN** a rider is for a set the page stopped showing while the call ran
- **THEN** it lands in the cache, and the next frame asks for the shown set only

#### Scenario: A malformed member
- **WHEN** an answer carries a `live` member that is malformed
- **THEN** the call fails, nothing lands and no request is made

### Requirement: A frame waits for the mutation that rides its resource
A frame for a live resource that arrives while a call or a submission in
place that rides the resource is under way SHALL wait for its answer, with
no request meanwhile. The answer's generation SHALL settle it when it is the
frame's; otherwise, once no mutation rides the name, the page SHALL ask once,
quietly, for every set it shows, the landed ones too, with the name's
refresh. A call that fails, and a submission that fails, SHALL release the frame:
one quiet request. A frame that
arrives after riders without a generation landed SHALL ask once.

#### Scenario: A frame during a call
- **WHEN** a frame arrives while a call that rides `queue.rows` is under way, and the answer carries riders without a generation
- **THEN** no request is sent while the call is under way, the riders land, and one request then asks for every set shown

#### Scenario: A call that fails
- **WHEN** a frame arrives while such a call is under way and the call fails
- **THEN** one quiet request is sent after it, and `Pending()` does not show it

#### Scenario: A frame after the riders landed
- **WHEN** riders without a generation have landed and a frame arrives
- **THEN** one request is sent

#### Scenario: A form's submission
- **WHEN** a frame arrives while a submission in place that rides the resource is under way, and the stay carries the frame's generation; and when it fails
- **THEN** the stay settles the frame with no request, and the failure asks once

#### Scenario: Two tabs
- **WHEN** two tabs show a live resource and one clicks the button whose procedure invalidates and refreshes it
- **THEN** both show the new count with no page load, the clicking tab made no resource request, the other made one, and nothing is asked while nothing changes
