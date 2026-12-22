package render

import (
	"context"
	"crypto/rand"
	"strings"
)

// MarkerTokens selects the form of the markers. With tokens every marker
// carries the render's Token, announced once in the page by TokenAttribute
// on the framework's script element; the browser ignores markers without
// it. A spread attribute, a name computed at run time or sanitized user
// HTML can carry any data-ts- attribute or marker comment, but not the
// token, which is random per render.
//
//	without tokens                          with tokens
//	data-ts-REF="KIND NAME PAYLOAD"          data-ts-REF="TOKEN KIND NAME PAYLOAD"
//	data-ts-model="PAYLOAD"                  data-ts-model="TOKEN PAYLOAD"
//	<!--ts$ REF PAYLOAD-->text<!--/ts$-->     <!--ts$ TOKEN REF PAYLOAD-->text<!--/ts$ TOKEN-->
//	<!--ts! COMPUTE APPLY PAYLOAD-->         <!--ts! TOKEN COMPUTE APPLY PAYLOAD-->
//	<!--ts# NAME INSTANCE PAYLOAD-->         <!--ts# TOKEN NAME INSTANCE PAYLOAD-->
//	<!--/ts#-->                              <!--/ts# TOKEN-->
//	<!--ts= TABLE-->                         <!--ts= TOKEN TABLE-->
//	<!--ts% REF PAYLOAD-->                   <!--ts% TOKEN REF PAYLOAD-->
//	<!--/ts%[ STATES]-->                     <!--/ts% TOKEN[ STATES]-->
//	<!--ts%r -->rows<!--/ts%r-->             <!--ts%r TOKEN -->rows<!--/ts%r TOKEN-->
//
// The other markers follow the same two forms: the attributes data-ts-form,
// data-ts-field, data-ts-ref, data-ts-debug and data-templstack-keep, and
// package ui's comments around the head region (ts^) and the page region
// (ts&); markerKinds lists the kinds of the comments.
//
// It is on. The browser reads no marker without a token; this is a variable
// only so that tests can switch to the form without one. Tests that switch
// it must not run in parallel, and restore it.
var MarkerTokens = true

// Token returns the render's token: 26 random characters of base32
// (A to Z and 2 to 7), made on first use, so a template cannot know it in
// advance. Base32 needs no escaping in an attribute value or a comment.
// A render runs on one goroutine; the token is still made under a
// sync.Once, so a component that renders parts concurrently cannot see two.
// HTML that is cached and served to many visitors shares one token: the
// token keeps out markers that data carries, not markers of another copy of
// the page.
func (rc *Context) Token() string {
	rc.tokenOnce.Do(func() { rc.token = rand.Text() })
	return rc.token
}

// IsToken reports whether s has the shape of a render's token (Token): 26
// characters of base32, A to Z and 2 to 7.
func IsToken(s string) bool {
	return len(s) == 26 && strings.Trim(s, "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567") == ""
}

// Marker returns the value of a marker attribute with the given fields, in
// the form MarkerTokens selects. With tokens it needs the render context in
// ctx.
func Marker(ctx context.Context, fields string) string {
	if !MarkerTokens {
		return fields // no render context needed
	}
	return Must(ctx, "rx").Marker(fields)
}

// Marker returns the value of a marker attribute of the render with the
// given fields, as the package function Marker does.
func (rc *Context) Marker(fields string) string {
	if !MarkerTokens {
		return fields
	}
	return rc.Token() + " " + fields
}

// CommentStart returns the comment that opens a marker of kind (ts$, ts!,
// ts#, ts%, ts%r, ts&) with fields, <!--KIND [TOKEN ]FIELDS-->. The caller
// escapes the fields with CommentEscaper.
func CommentStart(ctx context.Context, kind, fields string) string {
	return "<!--" + kind + " " + Marker(ctx, fields) + "-->"
}

// CommentEnd returns the comment that closes a marker of kind,
// <!--/KIND[ TOKEN]-->.
func CommentEnd(ctx context.Context, kind string) string {
	if !MarkerTokens {
		return "<!--/" + kind + "-->"
	}
	return "<!--/" + kind + " " + Must(ctx, "rx").Token() + "-->"
}

// ShardComments returns the comments around the content of a shard: the
// opening one with the shard's name, its instance, its words (such as defer;
// none for a shard placed with Component and no options) and its payload,
// which is escaped here, and the closing one. The forms are those of
// browser/testdata/shards.json.
func ShardComments(ctx context.Context, name, instance string, words []string, payload string) (start, end string) {
	fields := name + " " + instance
	for _, w := range words {
		fields += " " + w
	}
	return CommentStart(ctx, "ts#", fields+" "+CommentEscaper.Replace(payload)), CommentEnd(ctx, "ts#")
}

// TokenAttribute returns the attribute that announces the token of the
// render in ctx, ` data-templstack-token="TOKEN"`, for the script element that
// loads the browser runtime; "" when ctx carries no render context, and
// while MarkerTokens is off, so the page changes only when markers carry
// the token.
func TokenAttribute(ctx context.Context) string {
	rc := From(ctx)
	if rc == nil || !MarkerTokens {
		return ""
	}
	return ` data-templstack-token="` + rc.Token() + `"`
}
