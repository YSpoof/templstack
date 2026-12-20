package render

import "testing"

// keepTables are tables with member k as the browser's reader takes them,
// or refuses them (browser/test/navigate.keepState.table.test.mjs holds the
// same cases).
var keepTables = []struct {
	table string
	ok    bool
}{
	{`{"k":[["0:0","i","a1b2c3d4:0",[]],["0:2","t","a1b2c3d4:1",["q"]],["0:3","b","",null]]}`, true},
	{`{"k":[]}`, true},
	{`{"k":[["0:0","i","",[]],["0:0","i","",[]]]}`, false}, // twice
	{`{"k":[[0,"i","",[]]]}`, false},                       // not of the region
	{`{"k":[["1:0","i","",[]]]}`, false},                   // a shard's
	{`{"k":[["0:0","","",[]]]}`, false},                    // no type
	{`{"k":[["0:0","i",3,[]]]}`, false},                    // a site not a string
	{`{"k":[["0:0","i","",[1]]]}`, false},                  // a key not a string
	{`{"k":[["0:0","i",[]]]}`, false},
	{`{"k":{}}`, false},
}

// Member k: each State of the page region once, [ID, TYPE, SITE, KEYS],
// KEYS null or an array of keys.
func TestKeepMemberRead(t *testing.T) {
	for _, c := range keepTables {
		if _, ok := parseTable(c.table); ok != c.ok {
			t.Errorf("%s: %v, want %v", c.table, ok, c.ok)
		}
	}
}
