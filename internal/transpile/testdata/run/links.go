package run

import (
	"net/url"
	"strconv"
	"strings"

	templstackc "github.com/a-h/templ"
)

// Typed links as the route generator writes them: the link functions and
// helpers below are copies of internal/routes' goldens, which
// TestLinkCopiesCurrent keeps equal, and the programs after them call the
// links as a template does.

// UsersUserLikes returns the URL of page Likes in users/user/likes.go: /users/{user}/likes.
// It panics when user is empty, . or .., holds /, \ or a NUL byte,
// or is not valid UTF-8, which the page refuses.
func UsersUserLikes(user string) templstackc.SafeURL {
	return templstackURL("/users/" + templstackString("UsersUserLikes", "user", user) + "/likes")
}

// ApiItemsItem returns the URL of endpoint Item in api/items/item.go: /api/items/{item} or /api/items/{item}/{rest...}.
// It panics when item or a value of rest is empty, . or .., holds /, \ or a NUL byte,
// or is not valid UTF-8, which the page refuses.
func ApiItemsItem(item string, rest ...string) templstackc.SafeURL {
	return templstackURL("/api/items/" + templstackString("ApiItemsItem", "item", item) + templstackRest("ApiItemsItem", "rest", rest))
}

// PostsPost returns the URL of page Post in posts/post.go: /posts/{id}.
func PostsPost(id int) templstackc.SafeURL {
	return templstackURL("/posts/" + templstackInt("PostsPost", "id", id))
}

// Files returns the URL of page Files in files.go: /files or /files/{path...}.
// It panics when a value of path is empty, . or .., holds /, \ or a NUL byte,
// or is not valid UTF-8, which the page refuses.
// It panics when it gives a URL that a more specific route serves: /files/new.
func Files(path ...string) templstackc.SafeURL {
	return templstackURL(templstackShadow("Files", "/files"+templstackRest("Files", "path", path), "path", "/files/new"))
}

// Home returns the URL of page home in app.go: / or /{path...}.
// It panics when a value of path is empty, . or .., holds /, \ or a NUL byte,
// or is not valid UTF-8, which the page refuses.
// It panics when path makes the first segment _templstack, which the browser files serve.
func Home(path ...string) templstackc.SafeURL {
	return templstackURL(templstackAssets("Home", "path", templstackRest("Home", "path", path)))
}

// ApiFiles returns the URL of endpoint Files in api/files.go: /api/files/ or /api/files/{path...}/.
// It panics when a value of path is empty, . or .., holds /, \ or a NUL byte,
// or is not valid UTF-8, which the page refuses.
func ApiFiles(path ...string) templstackc.SafeURL {
	return templstackURL("/api/files" + templstackRest("ApiFiles", "path", path) + "/")
}

// Docs returns the URL of page Docs in docs.go: /docs or /docs/{lang}.
// It panics when lang is empty, . or .., holds /, \ or a NUL byte,
// or is not valid UTF-8, which the page refuses.
// It panics when it gives a URL that a more specific route serves: /docs/intro.
func Docs(lang *string) templstackc.SafeURL {
	return templstackURL(templstackShadow("Docs", "/docs"+templstackOptionalString("Docs", "lang", lang), "lang", "/docs/intro"))
}

// templstackURL returns the path s, or / for an empty one.
func templstackURL(s string) templstackc.SafeURL {
	if s == "" {
		return "/"
	}
	return templstackc.SafeURL(s)
}

// templstackAssets returns the path p, escaped. It panics when p starts
// with the segment _templstack: the handler gives such a path to the
// framework's browser files. p is escaped: quoted, it holds no character
// Go would escape.
func templstackAssets(link, param, p string) string {
	if p == "/_templstack" || strings.HasPrefix(p, "/_templstack/") {
		panic(link + ": parameter " + param + " gives the URL \"" + p + "\", which the framework's browser files serve: a first segment may not be _templstack")
	}
	return p
}

// templstackInt writes an int path value in its canonical form.
func templstackInt(link, param string, v int) string { return strconv.Itoa(v) }

// templstackOptionalString writes an optional string path value after a
// slash, or nothing for nil: not generic, as templstackOptional is, so
// that the browser, which runs the links too, translates it.
func templstackOptionalString(link, param string, v *string) string {
	if v == nil {
		return ""
	}
	return "/" + templstackString(link, param, *v)
}

// templstackRest writes the values of a rest parameter, each after a slash.
// They are escaped joined, in time linear in them: none holds a slash, so
// each escaped one stands between two values.
func templstackRest(link, param string, v []string) string {
	if len(v) == 0 {
		return ""
	}
	for _, s := range v {
		templstackString(link, param, s) // panics for one the page refuses
	}
	return "/" + strings.ReplaceAll(url.PathEscape(strings.Join(v, "/")), "%2F", "/")
}

// templstackShadow returns the path p. It panics when a more specific route
// serves p: shadows are pairs of a parameter's name and that route's URL,
// {} standing for one segment and {...} for one or more, or none at the
// root. p is escaped: quoted, it holds no character Go would escape.
func templstackShadow(link, p string, shadows ...string) string {
	segments := func(p string) []string {
		if p = strings.TrimPrefix(p, "/"); p == "" {
			return nil
		}
		return strings.Split(p, "/")
	}
	for i := 0; i < len(shadows); i += 2 {
		ps, qs := segments(p), segments(shadows[i+1])
		match := len(ps) == len(qs)
		for j, q := range qs {
			if q == "{...}" {
				match = j < len(ps) || j == 0
				break
			}
			if j == len(ps) || q != "{}" && q != ps[j] {
				match = false
				break
			}
		}
		if match {
			panic(link + ": parameter " + shadows[i] + " gives the URL \"" + p + "\", which the more specific route " +
				shadows[i+1] + " serves")
		}
	}
	return p
}

// templstackString escapes a string path value. It panics for a value the
// page refuses: empty, . or .., holding a slash, a backslash or a NUL byte,
// or not valid UTF-8. The message shows the value escaped, as the browser,
// which runs the links too, writes it alike.
func templstackString(link, param, v string) string {
	marks := 1 // a range reads U+FFFD for what is not valid UTF-8 too, Split finds the real ones
	for _, r := range v {
		if r == '\uFFFD' {
			marks++
		}
	}
	if v == "" || v == "." || v == ".." || strings.ContainsAny(v, "/\\\x00") || marks != len(strings.Split(v, "\uFFFD")) {
		panic(link + ": parameter " + param + " is \"" + url.PathEscape(v) +
			"\" (escaped), which names no page: a value may not be empty, . or .., hold /, \\ or a NUL byte, or be text that is not valid UTF-8")
	}
	return url.PathEscape(v)
}

// LinkUser links to a page of a string parameter, or panics.
func LinkUser(user string) string { return string(UsersUserLikes(user)) }

// LinkItem links with a string and a rest: none, the given values, and two
// more.
func LinkItem(item string, rest []string) []string {
	return []string{string(ApiItemsItem(item)), string(ApiItemsItem(item, rest...)), string(ApiItemsItem(item, "x", "y z"))}
}

// LinkPost links to a page of an int parameter.
func LinkPost(id int) string { return string(PostsPost(id)) }

// LinkFiles links with a rest beside a more specific route, /files/new.
func LinkFiles(path []string) string { return string(Files(path...)) }

// LinkHome links with a rest at the root, where _templstack is refused.
func LinkHome(path []string) string { return string(Home(path...)) }

// LinkSlash links with a rest in a tree with trailing slashes.
func LinkSlash(path []string) string { return string(ApiFiles(path...)) }

// LinkDocs links with an optional string beside a more specific route,
// /docs/intro: nil leaves the segment out.
func LinkDocs(lang *string) string { return string(Docs(lang)) }
