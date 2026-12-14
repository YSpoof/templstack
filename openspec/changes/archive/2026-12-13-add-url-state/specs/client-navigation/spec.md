## ADDED Requirements

### Requirement: Leave guard and URL state
A navigation that changes only the page's URL state (add-url-state) SHALL
NOT be asked by the leave guard: the document stays.

#### Scenario: Pager under a guard
- **WHEN** a leave guard is true and the visitor follows a link that changes only a declared URL-state key
- **THEN** no confirmation appears

## MODIFIED Requirements

### Requirement: Back and forward fetch again
Going back or forward to an entry of another page SHALL fetch the page
again, so state in the page starts fresh. An entry of the page on screen
that differs only in the page's URL-state keys SHALL NOT be fetched: its
URL state is set from the entry's URL.

#### Scenario: State after back
- **WHEN** a visitor raises a counter, follows a link and goes back
- **THEN** the counter shows the value the server rendered

#### Scenario: Back within URL state
- **WHEN** a visitor on `/posts?page=2`, reached by a link from `/posts` that declares `page`, goes back
- **THEN** nothing is fetched and `page` is 1
