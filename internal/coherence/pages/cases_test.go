package pages_test

// paths are the case pages, with hostile and edge parameters.
var paths = []string{
	"/", "/state", "/blocks", "/components", "/resources", "/procedures",
	"/params/plain/0", "/params/a%26b%3Cc%3E/7/x/y%26z", "/params/%C3%A9%F0%9F%98%80/-3/one",
	"/params/javascript:alert(1)/9223372036854775807/a/b/c",
	// An optional string: absent, present, escaped, non-ASCII, a scheme
	// and dots (optional.templ).
	"/optional", "/optional/en", "/optional/a%3Cb%3E%26%22'%3F%23%25%2B%20", "/optional/caf%C3%A9%F0%9F%98%80",
	"/optional/javascript:alert(1)", "/optional/...",
	// The names an object has before any key is set, as a parameter and as
	// a key and a value of the query; a first line feed, U+2028 and
	// a carriage return in a parameter (a NUL in one is not found: 404).
	"/params/__proto__/1/constructor/toString", "/optional/__proto__", "/optional/constructor",
	"/query?__proto__=1&q=__proto__&constructor=2&n=3", "/optional/%0Alead", "/optional/a%E2%80%A8b%0D%0A",
	"/reads", "/readsbranch", "/readsrow", "/readshandler", "/readseffect", "/readsdependent", "/readsstate", "/others",
	"/statements", "/formats", "/head", "/headtitle",
	"/children", "/refs", "/spreads", "/streams",
	"/query", "/query?q=go+lang&n=7&f=-0.25&on=true&all", "/query?q=%C3%A9t%C3%A9&n=9223372036854775807&f=1e400&on=1&all=",
	"/query?q=a;b&n=1&n=2&f=NaN&on=TRUE", "/query?%EF%BB%BFq=x&q=%3Cb%3E%26%22&n=%ZZ&n=-3&all&all", "/storage", "/islands",
	// Page signals written where they are used: absent, present, escaped,
	// a default read from another key, a value not of the type
	// (inlinequery.templ).
	"/inlinequery", "/inlinequery?page=7&q=%3Cb%3E%26%22&all&base=5", "/inlinequery?page=x&from=9&base=4&all=",
	"/inlinequery?inner=3&chosen=-2&tab=2&rows=3", "/inlinequery?outer=8&inner=x&tab=1&rows=-1",
	// Islands of a shard another package of the module exports, its
	// name and option words read from that package, an argument a
	// signal's value and one the query's q: absent, present, escaped
	// (foreignislands.templ).
	"/foreignislands", "/foreignislands?q=go", "/foreignislands?q=%3Cb%3E%26%22%C3%A9",
	// A shard of a package behind guarded's middleware, placed from
	// behind it (guarded/inside.templ).
	"/guarded/inside",
	"/forms", "/raw",
	// Structured data: a data block a resource returns whole, with hostile
	// data (structureddata.templ).
	"/structureddata",
	// Failed submissions: the page shown again with the errors and the
	// texts sent, of the form, of an instance, and after ui.Again.
	"POST /forms?_form=pages.profile Name=&Age=x&Agree=true&Tags=a&Tags=b%26c&Role=boss&Secret=hunter2&Items.0.Title=%3Cb%3E&Items.1.Title=two",
	"POST /forms?q=1&_form=pages.profile&_key=x+y Name=&Role=user",
	"POST /forms?_form=pages.profile Name=&Role=gold",
	"POST /forms?_form=pages.again Count=7&Agree=true&Picks=1&Note=%22n%22",
	// Optional values: a form's choices that must be made, given back
	// after a failed submission as nil, false, true and numbers, a
	// resource's result holding them, a State of one (choices.templ).
	"/choices",
	"POST /choices?_form=pages.choices Title=a&News=&Seats=&Rate=&Pin=1234",
	"POST /choices?_form=pages.choices Title=b&News=false&Seats=0&Rate=1.5&Pin=",
	"POST /choices?_form=pages.choices Title=c&News=true&Seats=-1&Rate=0.5",
	// A form a component reads as a handle of its package, shown again.
	"POST /formhandles?_form=pages.profile Name=&Role=user",
	// Fields described by hints (ui.DescribedBy), without and with errors,
	// of the form and of an instance (formhints.templ).
	"/formhints",
	"POST /formhints?_form=pages.profile Name=&Role=boss&Items.0.Title=x&Items.1.Title=y",
	"POST /formhints?_form=pages.profile&_key=h+k Name=&Role=user",
	// What a failed submission gives back in blocks and in texts beside
	// state (failedvalues.templ, failedvalues_test.go).
	"/failedvalues", "/failedvalues?s=!&open=false", "/derivedvalues", "POST /derivedvalues?s=!&_form=pages.entry Name=ann",
	"POST /failedvalues?s=!&_form=pages.entry Name=ann&Seats=x&Secret=hunter2&Lines.0.Title=a&Lines.0.Pin=hunter2",
	// A page that decides from its read that it shows nothing: 404.
	"404 /notfound",
	// A state that only components' arguments read, then one a text shows
	// (argstate.templ).
	"/argstate",
	// A render key: the table lists the region's States, which the view's
	// list equals (keepsites.templ).
	"/keepsites?page=2",
	// Every form of control flow a view runs, each holding States
	// (keepforms.templ, keepsites_test.go keepForms).
	"/keepforms?page=2",
	// The reads of the components a page renders at page level, of its
	// package and another, nested (compreads.templ).
	"/compreads",
	// Files of sets: the addresses the view writes come from its module and
	// exprs.js, which the server writes them into (files.templ).
	"/files",
	// A component that reads another package's exported handle.
	"/foreignhandles",
	// Function values given to a component of another package, with and
	// without URL state.
	"/funcargs", "/funcargs?page=4",
	// A generic field helper over two form types, and the page shown again
	// after a failed submission of each.
	"/genericforms",
	"POST /genericforms?_form=pages.profile Name=&Role=boss",
	"POST /genericforms?_form=pages.plan Plan=x%26y&Seats=2&Code=hunter2",
	// Components that read handles of their packages, and attributes passed
	// on.
	"/formhandles", "/attrargs",
	// A procedure whose declaration reads a shard assigned by a later
	// file's init (latecapture.templ).
	"/latecapture",
	// Field bindings, the leave guard and the triggers on.Leave, on.Flash
	// and on.Failure (markers.templ).
	"/markers",
	// Rows of another package's components: a row inserted before the
	// others, one removed, the rows reordered (rowkeys.templ).
	"/rowkeys", "/rowkeys?n=x+a+b+c", "/rowkeys?n=a+c", "/rowkeys?n=c+a+b", "/rowkeys?n=",
	// Server events by their handles, at page level and in a block
	// (serverevents.templ).
	"/serverevents",
	// Shard handles a view holds; options structs holding components.
	"/shardhandles", "/structs",
	// Stateful siblings in a block, at each step of steps_test.go, and
	// with keys that hold the names of a state's scopes (siblings.templ).
	"/siblings", "/siblings?y=7", "/siblings?a=false&y=7", "/siblings?y=7&editing=5", "/siblings?y=7&editing=5&todo=6&done=5",
	"/siblings?y=7&n=77", "/siblings?a=false&y=7&n=77", "/siblings?todo=a+a%5D%230+ri0b0+i0b0+l0+c0+r&done=a+r+l0",
	// A tagless switch over a State and a followed resource read, at each
	// step of steps_test.go (switches.templ).
	"/switches", "/switches?x=7", "/switches?phase=matched&x=7", "/switches?phase=matched&x=7&y=9", "/switches?phase=idle&x=7&y=9",
	// Controls bound to URL state, the query absent, present, empty and
	// hostile; a search page's shape; storage signals and states from
	// expressions (bindquery.templ).
	"/bindquery", "/bindquery?q=test&t=x&n=7&f=-0.25&on=true&all&size=big", "/bindquery?q=&t=&n=&f=&on=&all=&size=",
	"/bindquery?q=%22%3E%3Cb%3E%26amp;%C3%A9t%C3%A9+a%20b%2B&t=%3C/textarea%3E&size=%22", "/bindquery?q=1&q=2&n=x&f=NaN&size=big&size=small",
	"/bindsearch", "/bindsearch?q=test", "/bindsearch?q=", "/bindsearch?q=%22%3E%3C/input%3E+%26",
	"/bindstorage",
	// Islands behind a hidden attribute that follows state, the tab docs,
	// files, neither and hostile (islandhidden.templ), and the step of
	// steps_test.go.
	"/islandhidden", "/islandhidden?tab=files", "/islandhidden?tab=other", "/islandhidden?tab=%22%3E%3Cb%3E%26+%C3%A9",
	// A derived value over a resource that only a block over state shows,
	// closed and open (derivedhidden.templ).
	"/derivedhidden", "/derivedhidden?shown=true",
	// Values derived from a form and from an instance of it, fresh and
	// after a failed submission of each (derivedforms.templ).
	"/derivedforms",
	"POST /derivedforms?_form=pages.profile Name=&Role=user",
	"POST /derivedforms?_form=pages.profile&_key=x+y Name=&Role=boss",
	// An Effect's value over a read with an argument from state, and a
	// leave guard's condition over a read (effectsreads.templ).
	"/effectsreads",
	// A Memory signal its layout declares too, with a derived label and
	// rows that mark the track that plays (player/tracks.templ).
	"/player/tracks",
	// A Broadcast signal its layout declares too, and a Leader signal
	// (player/tabs.templ).
	"/player/tabs",
	// A Memory signal through a handle of another package, which the layout uses
	// too, and a read whose argument is a handle's value
	// (stored/tracks.templ).
	"/stored/tracks",
}

// serverNavigation are the case pages whose views navigate through the
// server: their reads are null; every other page's reads list what the
// server's render read.
var serverNavigation = map[string]bool{
	"/readsbranch": true, "/readsrow": true, "/readsdependent": true, "/readsstate": true,
	"/switches": true, "/switches?x=7": true, "/switches?phase=matched&x=7": true, "/switches?phase=matched&x=7&y=9": true, "/switches?phase=idle&x=7&y=9": true,
}
