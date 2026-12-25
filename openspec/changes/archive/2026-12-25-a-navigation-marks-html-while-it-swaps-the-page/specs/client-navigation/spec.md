## MODIFIED Requirements

### Requirement: Attributes of the html element
A navigation SHALL copy the attributes of the destination's `html` element
that differ to the current one and remove those the destination lacks,
except attributes starting with `data-ts-` or `on` and the runtime's own
marks, `data-templstack`, `data-templstack-pending`, `data-templstack-busy`,
`data-templstack-live` and `data-templstack-navigation`, which SHALL be
neither copied nor removed with them. Bindings on the `html` element SHALL NOT
be supported.

#### Scenario: Language attribute
- **WHEN** a visitor navigates in place from a page with `<html lang="en">` to one with `<html lang="pt">`
- **THEN** the `html` element has `lang="pt"`

#### Scenario: Binding marker on the html element
- **WHEN** the destination's `html` element carries an attribute starting with `data-ts-`
- **THEN** that attribute is not copied to the current `html` element

#### Scenario: Pending mark during the swap
- **WHEN** a slow navigation set `data-templstack-pending` on the `html` element and the destination's `html` element lacks it
- **THEN** the swap leaves it, and the runtime removes it once the destination is shown

#### Scenario: Unchanged attributes
- **WHEN** both pages have `<html class="dark" onkeydown="k()">` and differ in `lang`
- **THEN** of the pages' attributes the swap writes `lang` only, beside the runtime's `data-templstack-navigation`

## ADDED Requirements

### Requirement: A navigation marks html while it swaps the page
While a navigation in place swaps the page, the runtime SHALL hold
`data-templstack-navigation` on the `html` element, with or without a view
transition and with no opt-in, under both drivers. It SHALL set it before the
new content goes in, in a view transition inside its update, after the old
state was captured, and hold it while the new page is bound. Its value SHALL
be `back` for a back traversal and `forward` for any other navigation, with
`same` beside it, space separated, when the destination has the path of the
page on screen, compared as "Transition types" says.

The runtime SHALL remove it when the swap's view transition has finished or
was skipped. Without one, also where the browser refuses it or animated the
traversal itself, it SHALL remove it two animation frames after the swap, or 200 ms after the swap where they have not come by then, the new
content styled with it first. A swap that fails SHALL remove it too. The removal for an older navigation SHALL NOT
remove the value of a newer one.

Nothing but a navigation in place that reaches its swap SHALL set it: not a
move to a fragment, a write of URL state or of a render key,
`ui.RefreshPage()`, a shard's update, a document load, a navigation that
changes only URL state the browser follows, nor a navigation cancelled or
superseded before its swap. `ui.Go` and a redirect answer that navigates SHALL
set it. A refresh or a shard's update that lands while it is held is styled
with it, being under the same `html` element.

The attribute is the runtime's: a swap SHALL neither copy it from the
destination's `html` element nor remove it with the other attributes. One
that the served document carries SHALL stay until the first navigation, which
writes its own value over it and removes it.

#### Scenario: Every swap, from its first change
- **WHEN** a visitor follows a link to another path, goes back, follows a link to another query of the path and goes back, on pages with no transition attribute or with it empty, `paths` or `off`, under both drivers
- **THEN** at each change of the document and while the new page binds, the attribute is `forward`, `back`, `forward same` and `back same` in turn

#### Scenario: ui.Go and a redirect
- **WHEN** a page calls `ui.Go` with another query of its path, then follows a link whose answer redirects to the path on screen
- **THEN** each of the two sets `forward same`

#### Scenario: CSS without a view transition
- **WHEN** a page that opted in to no view transition, in Chrome, styles a card's entry by `@starting-style` except under `html[data-templstack-navigation~="back"]`, and the visitor follows a link, goes back, and does the same within one path, with and without the Navigation API
- **THEN** the rule matches as the new content is inserted, the card enters on the forward moves and not on the back ones, and the attribute is gone a few frames later

#### Scenario: Removed after two frames
- **WHEN** a swap ran without a view transition
- **THEN** the attribute is there after one animation frame and gone after the second

#### Scenario: No frame comes
- **WHEN** no animation frame is rendered after a swap without a view transition
- **THEN** the attribute is there 199 ms after it and removed at 200 ms, the new content styled while it was there

#### Scenario: In a view transition
- **WHEN** the swap runs in a view transition that has not finished, frames having been rendered and a second gone by
- **THEN** the attribute is not set before the swap, stays until the transition finishes, and is then removed

#### Scenario: A transition the browser never starts
- **WHEN** the browser never calls the transition's update and the runtime swaps the page without it
- **THEN** the attribute is removed 200 ms after that swap where no frame comes

#### Scenario: An older navigation ends after a newer one
- **WHEN** a second navigation swaps the page before the frames of the first one's swap, or before the first one's view transition finished
- **THEN** the end of the first leaves the second one's value, which its own end removes

#### Scenario: Superseded before the swap
- **WHEN** a navigation's swap still waits in its view transition and `ui.Go` supersedes it
- **THEN** the attribute is set for the newer navigation alone

#### Scenario: A fragment and a refresh
- **WHEN** a visitor moves to a fragment of the page and the page is then rendered again by `ui.RefreshPage`
- **THEN** the attribute is never set

#### Scenario: URL state and a render key
- **WHEN** a visitor writes URL state and then types into a field bound to a render key, which renders the page again
- **THEN** the attribute is never set

#### Scenario: A document and pages that carry the attribute
- **WHEN** the served document and every fetched page have the attribute on `html` with a value of their own, and the visitor follows a link and the page is rendered again before the frames came
- **THEN** the served one stays until the navigation, both swaps hold `forward`, no page's value is copied, and after the frames the attribute is gone

#### Scenario: A swap that fails
- **WHEN** binding the new page of a back traversal throws, with and without a view transition
- **THEN** `back` is set, and removed with the transition or after the frames

#### Scenario: A transition the browser refuses
- **WHEN** the browser refuses both forms of `startViewTransition`
- **THEN** the page is swapped under `forward`, which is gone after two animation frames

#### Scenario: A skipped transition
- **WHEN** a navigation's view transition is skipped, before its update or during the animation
- **THEN** the attribute is removed

#### Scenario: A traversal the browser animated
- **WHEN** a visitor swipes back on a page that opted in and the browser animated the traversal itself
- **THEN** no view transition is started, the swap holds `back`, and it is gone after two animation frames

#### Scenario: The page region alone
- **WHEN** a navigation replaces the page region and leaves the layouts
- **THEN** the attribute is `forward` and is removed

#### Scenario: A move of a render key
- **WHEN** a render key's signal is `Set` in the visitor's handler, then by a script, and each moves the page to the address with the key written
- **THEN** the attribute is never set

#### Scenario: URL state the browser follows
- **WHEN** a visitor follows a link that changes only URL state the browser follows, and goes back
- **THEN** the page shows each state without a request and the attribute is never set

#### Scenario: Kept by the leave guard
- **WHEN** the leave guard asks about a link and the visitor stays
- **THEN** nothing is requested and the attribute is never set

#### Scenario: A shard's update
- **WHEN** a shard renders again, with and without `data-templstack-transition` around it
- **THEN** the attribute is never set
