package render

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
)

// tableMembersFile pins the table of a page that reads a live resource and
// has a view with a form, on a 422 page: browser/test/signalTable.members.test.mjs
// reads it back with the browser's reader. UPDATE_GOLDEN=1 rewrites it.
const tableMembersFile = "../../browser/testdata/tablemembers.json"

// A page that carries a live resource's read and a view with a form, shown
// for a failed submission while the browser renders views, writes members
// l, d and o in one table, which the table's reader reads back whole.
func TestTableLiveViewFormMembers(t *testing.T) {
	withOutcomeSpec[outcomeInput](t, "Password")
	withFormsInBrowser(t, true, map[string][]string{"view": {"f"}})
	rc := tableRender(t)
	rc.RouteView = "view"
	in := outcomeInput{Title: "t", Password: "hunter2", Count: 3}
	o := &FormOutcome{Name: "f", Input: reflect.ValueOf(in), Errors: map[string]string{"Title": "bad"}, Texts: map[string][]string{"Title": {"t"}, "Password": {"hunter2"}}}
	r := httptest.NewRequest("POST", "/p", nil)
	rc.Request = r.WithContext(WithFormOutcome(r.Context(), o))
	rc.KeepLiveGen("posts.list", 7)
	readRows(rc)
	consumeRows(rc)
	got := rc.SignalTable()
	for _, member := range []string{`"r":[`, `"l":[["posts.list",7]]`, `"d":[["f",`, `"o":[["f","",`} {
		if !strings.Contains(got, member) {
			t.Errorf("no %s in %s", member, got)
		}
	}
	if strings.Contains(got, "hunter2") {
		t.Errorf("the sensitive field in %s", got)
	}
	body := strings.TrimSuffix(strings.TrimPrefix(got, "<!--ts= "), "-->")
	tbl, ok := parseTable(body)
	if !ok {
		t.Fatalf("the reader refuses %s", body)
	}
	if gen, ok := TableLive(got, "", "posts.list"); !ok || gen != 7 || tbl.live["posts.list"] != 7 {
		t.Errorf("member l read back: %d %v", gen, ok)
	}

	want, err := json.Marshal(map[string]string{"table": body}, json.Deterministic(true), jsontext.WithIndent("  "))
	if err != nil {
		t.Fatal(err)
	}
	want = append(want, '\n')
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(tableMembersFile, want, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if old, err := os.ReadFile(tableMembersFile); err != nil || string(old) != string(want) {
		t.Errorf("%s is not this table (UPDATE_GOLDEN=1 rewrites it): %v\n%s", tableMembersFile, err, want)
	}
}
