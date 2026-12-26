package differ

import "regexp"

// known is a page whose server navigation and browser navigation differ
// today: why, and how much of the page the entry excuses. Everything else
// of the page is compared as any other page's.
type known struct {
	why string
	// reads are what differs from one render to the next for the entry's
	// reason: the two runs are compared again with each match in a
	// region's markup replaced, and must then be equal. None excuses no
	// markup.
	reads []reading
	// render excuses the browser run's being rendered by the server, and
	// nothing else.
	render bool
	// sometimes says the difference is driven by time (a clock, a ticker,
	// the second a render falls in): how long each run took decides it, so
	// the two runs may coincide, and a run in which the page is equal
	// passes. Without it a page that is equal fails, for the entry is then
	// stale. A page that differs is excused by reads and render as for any
	// entry.
	sometimes bool
}

// reading replaces what re matches by as ($1 and so on its groups).
type reading struct {
	re *regexp.Regexp
	as string
}

// knownDifferences lists the pages whose server navigation and browser
// navigation differ today, by "TREE PATTERN" (the pattern as Page holds
// it), with the reading of the cause: a product defect, or a page whose
// output changes from one render to the next (the time, a count of
// renders), which two runs cannot make equal. A page listed here passes
// while it differs in what its entry reads alone: it fails once it is
// equal, so the fix removes its entry, and it fails when it differs in
// anything else, or a run of it fails. The exception is an entry marked
// sometimes, whose difference is driven by time: how long each run took
// decides it, so the runs may coincide and an equal page passes (the
// report lists it as equal and keeps the entry's reason). An entry is
// strict, without sometimes, when its difference is by design: the same
// in every run, whatever the time.
var knownDifferences = map[string]known{
	// The page counts the seconds it has been shown (examples/triggers,
	// on.Interval): a run captures its region 250 ms after the page last
	// changed, in real time, before the first tick (0) unless the machine
	// stalled for most of a second, so the two runs may capture another
	// count (sometimes). With the count read as N, the regions are equal;
	// the size and the line of the end of the page (seen) are the same in
	// every run and stay compared.
	"triggers /{$}": {why: "the page counts the seconds it is shown: a run that settles after the first tick captures another count", reads: []reading{{regexp.MustCompile(`(<span class="ticks">(?:<!--[^>]*-->)?)[0-9]+`), "${1}N"}}, sometimes: true},
	// The page shows the server's time from the clock stream
	// (examples/streams/clock.go): the two runs render seconds apart, or in
	// the same second when they ran quickly (sometimes). With the time read
	// as HH:MM:SS, the regions are equal.
	"streams /{$}": {why: "the page writes the time of its render: the two runs render seconds apart", reads: []reading{{regexp.MustCompile(`(<span class="now">(?:<!--[^>]*-->)?)[0-9]{2}:[0-9]{2}:[0-9]{2}`), "${1}HH:MM:SS"}}, sometimes: true},
	// Loader counts its renders in a package variable (examples/refs
	// shards.go) and writes the count as its button's key and text. The
	// browser run renders it once more on the server: the development
	// check's GET after the first view navigation to a route
	// (navigateCheck.js), which the run waits for (run.go). With the count
	// read as N, the regions are equal.
	"refs /{$}": {why: "the loader shard writes the count of its renders, and the browser run's development check renders the page once more on the server", reads: []reading{renders, {regexp.MustCompile(`(<button[^>]*? data-templstack-key=")[0-9]+("[^>]*>Load</button>)`), "${1}N${2}"}}},
	// The page places an island whose content the server renders and which
	// counts its server renders (the stamp and the ticker of
	// examples/runtime_events; examples/keep, whose kept element is the same
	// node in both runs; the clock of examples/shard_options, which also
	// renders again every second): the browser-rendered navigation loads the
	// island with one more shard request, by design, so the count differs
	// from run to run. The ticker of runtime_events and the clock of
	// shard_options count with the time too, so their two runs may coincide
	// (sometimes); keep's count differs by design.
	"runtime_events /{$}": {why: "its island counts its server renders: a browser-rendered navigation loads the island with one more request", reads: []reading{{regexp.MustCompile(`( title="set up at )[^"]*(")`), "${1}TIME${2}"}, {regexp.MustCompile(`>render [0-9]+</p>`), ">render N</p>"}, {regexp.MustCompile(`>tick [0-9]+, pressed`), ">tick N, pressed"}}, sometimes: true},
	"keep /{$}":           {why: "its island counts its server renders: a browser-rendered navigation loads the island with one more request", reads: []reading{renders, {regexp.MustCompile(`Badge of render [0-9]+\.`), "Badge of render N."}}},
	"shard_options /{$}":  {why: "its island counts its server renders: a browser-rendered navigation loads the island with one more request; and a time-driven island", reads: []reading{renders}, sometimes: true},
	// The plain layout declares State(ctx, player.At()): its initial value
	// changes with time, so does the frame digest, and every navigation
	// between its pages replaces the body (examples/live_layout/README.md).
	// The view navigation's POST is answered with the full page; -explain
	// calls the pages navigable.
	"live_layout /plain":      {why: "the layout's frame digest changes with every render (State of player.At()): the server answers the view navigation with the full page, a body swap in both modes", render: true},
	"live_layout /plain/more": {why: "the layout's frame digest changes with every render (State of player.At()): the server answers the view navigation with the full page, a body swap in both modes", render: true},
}

// renders reads the count of renders the examples' islands write.
var renders = reading{regexp.MustCompile(`Rendered [0-9]+ times\.`), "Rendered N times."}

// read returns o with what k reads replaced in the markup of its regions.
func (k known) read(o outcome) outcome {
	replace := func(s *snap) *snap {
		if s == nil {
			return nil
		}
		c := *s
		for _, r := range k.reads {
			c.Raw = r.re.ReplaceAllString(c.Raw, r.as)
			if c.Markup != nil {
				c.Markup = new(r.re.ReplaceAllString(*c.Markup, r.as))
			}
		}
		return &c
	}
	o.before, o.after = replace(o.before), replace(o.after)
	return o
}
