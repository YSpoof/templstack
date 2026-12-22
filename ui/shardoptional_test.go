package ui

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
)

// shardPick is a shard argument with optional values beside plain ones.
type shardPick struct {
	Title string
	Tags  []string
	News  *bool
	Seats []*int
}

// shardOptional takes the struct and a signal of an optional int.
var shardOptional = NewShard2("uiShardTest.optional", func(p shardPick, n rx.Signal[*int]) templ.Component {
	seats := 0
	for _, s := range p.Seats {
		if s != nil {
			seats += *s
		}
	}
	return counted(text(fmt.Sprintf("%s %v %d %v", p.Title, p.News != nil && *p.News, seats, n.Get() == nil)))
})

// A shard request carries optional values as null or their scalar, in an
// argument, a signal argument and a scope's signal; null where no optional
// value is, and a value of another type where one is, are 400 and the
// shard does not run.
func TestShardOptionalValues(t *testing.T) {
	body := func(arg, signal, scoped string) string {
		return `{"instance":"1","args":[` + arg + `,[0,"?i",` + signal + `]],"signals":` + scoped + `}`
	}
	good := `{"Title":"a","Tags":["x"],"News":true,"Seats":[null,"2"]}`
	for _, b := range []string{
		body(good, `null`, `{}`),
		body(`{"Title":"","Tags":[],"News":null,"Seats":[]}`, `"3"`, `{"1:1":["?b",null]}`),
	} {
		if rw := postShard("uiShardTest.optional", b, nil); rw.Code != http.StatusOK {
			t.Errorf("%s: %d %s", b, rw.Code, rw.Body)
		}
	}
	for _, c := range []struct{ name, body string }{
		{"null for a string field", body(`{"Title":null,"Tags":[],"News":null,"Seats":[]}`, `null`, `{}`)},
		{"null for a string element", body(`{"Title":"","Tags":[null],"News":null,"Seats":[]}`, `null`, `{}`)},
		{"null for the struct", body(`null`, `null`, `{}`)},
		{"text for an optional bool", body(`{"Title":"","Tags":[],"News":"true","Seats":[]}`, `null`, `{}`)},
		{"float for an optional int element", body(`{"Title":"","Tags":[],"News":null,"Seats":["1.5"]}`, `null`, `{}`)},
		{"bool for an optional int signal", body(good, `true`, `{}`)},
		{"another type for the signal", `{"instance":"1","args":[` + good + `,[0,"i",null]],"signals":{}}`},
		{"null for a scoped int", body(good, `null`, `{"1:1":["i",null]}`)},
		{"text for a scoped optional bool", body(good, `null`, `{"1:1":["?b","x"]}`)},
	} {
		before := shardRuns.Load()
		if rw := postShard("uiShardTest.optional", c.body, nil); rw.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400 (%s)", c.name, rw.Code, rw.Body)
		}
		if shardRuns.Load() != before {
			t.Errorf("%s: the shard ran", c.name)
		}
	}
}
