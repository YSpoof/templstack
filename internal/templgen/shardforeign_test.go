package templgen

import "testing"

// TestShardForeign generates the route tree testdata/shardforeign: Home's
// view places kit's exported shards, reading their names and option words
// from kit's declarations (Cards with options, Panel assigned in kit's
// init); Built's shard, made by a function, stops its view with a message
// that names kit as the place of the declaration. The shard of
// admin/secret, behind admin's middleware, stops the views of the pages
// outside it that place it, alone (GuardAlone) or with a fallback
// (GuardWait), as the server refuses to place it there, and not the view
// of GuardRead, which only reads its handle, nor that of admin's Inside.
func TestShardForeign(t *testing.T) {
	viewsGoldenWith(t, "testdata/shardforeign", []string{"kit", "admin/secret"}, []string{"admin"},
		"app_templ.go", "built_templ.go", "guardalone_templ.go", "guardwait_templ.go", "guardread_templ.go")
}
