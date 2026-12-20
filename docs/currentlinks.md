# Current links

For someone who has read `docs/navigation.md`. The runtime puts
`aria-current="page"` on every link to the page on screen, so a navigation
bar, a pager or a row of filters shows where the visitor is with CSS alone
(`browser/current.js`, `openspec/specs/client-navigation/spec.md`); this page
covers which links are current, `data-templstack-current`, and the author's
own `aria-current`.

```css
nav a[aria-current="page"] { font-weight: bold; }
```

## Which links are current

A link is current when it is an `a` or `area` with `href` of the page's origin
and scheme `http` or `https`, with no `#` in its URL, and its path, compared
segment by segment with each segment percent-decoded (`/café` is
`/caf%C3%A9`), is the path on screen. One final slash is left out:
`/posts/` and `/posts` mark each other, and in prefix mode `/posts/` covers
`/posts/1/`. Then the query decides:

- A link without a query is current by its path, whatever the address's
  query: a navigation bar's `/posts` stays current on `/posts?page=2`.
- A link with a query is current only when the address holds every
  `key=value` pair of it as well, compared decoded (`a+b` is `a%20b`), in any
  order, among other pairs; a repeated key needs each of the link's values.
  A pair of a URL-state key (`Query`, `docs/urlstate.md`) holds wherever the
  page reads the same value from the address as from the link: with
  `Query(ctx, "page", 1)`, `/posts?page=1` is current on `/posts`, where the
  runtime leaves a key at its default, and on `/posts?page=01` or
  `/posts?page=abc`, which the page reads as 1. A presence flag (`QueryFlag`)
  is compared as written. It counts for every link of the document, a
  layout's header links before the page too: links are marked once every key
  of the page is bound.

So a pager marks one link on every page, the first page's on the bare
address, as long as each link carries its query; a first page written as
`/posts` would stay current on every page:

```templ
{{ page := Query(ctx, "page", 1) }}
<nav>
	for n := 1; n <= pages; n++ {
		<a href={ templ.URL("/posts?page=" + strconv.Itoa(n)) }>{ strconv.Itoa(n) }</a>
	}
</nav>
```

Wizard steps (`/signup?step=2`) mark the step on the address alone, and a
filter link `/posts?tag=go&sort=new` is current on
`/posts?sort=new&tag=go&page=3`, not on `/posts?tag=go`.

## data-templstack-current

`data-templstack-current` on the link or an ancestor chooses how: `exact` (the
default), `prefix` for a section link that is current on the path and every
path below it by whole segments (`/posts` covers `/posts/7`, not `/postsx`;
`/` covers every path), `off` for no mark. The nearest attribute decides, but
`off` on the link or any ancestor wins, and any other value counts as `off`.
A section link with a query needs its pairs on the address too:
`/posts?tab=open` in prefix mode is current on `/posts/7?tab=open`, not on
`/posts/7`.

```templ
<nav data-templstack-current="prefix">
	<a href="/">Home</a>  <!-- "/" in prefix mode: current everywhere -->
	<a href="/posts">Posts</a>
</nav>
<a href="/" data-templstack-current="exact">Home</a>
<footer data-templstack-current="off">…</footer>  <!-- no mark inside -->
```

## When links are marked

Links are marked where the runtime binds: on the loaded page, on a page shown
in place, on a shard's new content, on a link whose `href` a reactive
attribute changed. The marks follow every change of the address the runtime
makes or sees: a change of URL state alone by a link, a GET form or `ui.Go`
(`docs/navigation.md`, "URL state"), back or forward between entries of the
page on screen, and a field or `Set` that writes a URL-state signal to the
address (once per write, after its debounce); a link that stops being
current loses the mark the runtime set. Links that code adds to the page are
marked at the next navigation or shard render, and so are links after the
application's own `history.pushState` or `replaceState`.

## The author's own aria-current

A link whose template writes `aria-current`, any value, `"false"` too, is the
author's: the runtime never sets, changes or removes it, on a page the server
rendered or the browser rendered, after a navigation in place and after a
shard or block renders again. A render that drops the attribute gives the link
back to the runtime; the runtime's own mark is never taken for the author's.
A mark the runtime set and the application changed is left too, and so is
`data-templstack-pending` on an element that had it before.

The server writes none of the runtime's marks, so the HTML and the head digest
do not change, and without JavaScript only the author's own marks show; a page
without its token (`docs/security.md`) gets no runtime mark either. Writing
the mark is the way to one that holds without script, or to another value
(`"step"`): the pager of `docs/migrationrecipes.md` (3.3) writes
`aria-current={ If(n == current, "page", "false") }`. Styles keyed on
`[aria-current]` match the runtime's marks too; `data-templstack-current="off"`
keeps a link or a whole container out of them.
