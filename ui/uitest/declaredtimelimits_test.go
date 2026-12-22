package uitest

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
	"github.com/yspoof/templstack/ui"
)

// Declarations of every kind that has a time limit, with ui.NoLimit, and
// without a limit, under names of their own (the process registers more).
var (
	declaredProc       = ui.NewProc0("declaredLimits.proc", func(*ui.Cx) int { return 0 }, ui.TimeLimit(3*time.Minute))
	declaredProcFree   = ui.NewProc0("declaredLimits.procFree", func(*ui.Cx) int { return 0 }, ui.Drop, ui.TimeLimit(ui.NoLimit))
	declaredProcNone   = ui.NewProc0("declaredLimits.procNone", func(*ui.Cx) int { return 0 })
	declaredForm       = ui.NewForm("declaredLimits.form", func(*ui.Cx, struct{ A string }) error { return nil }, ui.TimeLimit(5*time.Minute))
	declaredFormFree   = ui.NewForm("declaredLimits.formFree", func(*ui.Cx, struct{ A string }) error { return nil }, ui.TimeLimit(ui.NoLimit))
	declaredFormNone   = ui.NewForm("declaredLimits.formNone", func(*ui.Cx, struct{ A string }) error { return nil })
	declaredResource   = ui.NewResource0("declaredLimits.resource", func(*ui.Cx) (string, error) { return "", nil }, ui.Debounce(300*time.Millisecond), ui.TimeLimit(10*time.Second))
	declaredResFree    = ui.NewResource0("declaredLimits.resourceFree", func(*ui.Cx) (string, error) { return "", nil }, ui.TimeLimit(ui.NoLimit))
	declaredResNone    = ui.NewResource0("declaredLimits.resourceNone", func(*ui.Cx) (string, error) { return "", nil })
	declaredShard      = ui.NewShard0("declaredLimits.shard", func() templ.Component { return nil }, ui.TimeLimit(2*time.Minute+1500*time.Microsecond))
	declaredShardFree  = ui.NewShard0("declaredLimits.shardFree", func() templ.Component { return nil }, ui.Every(time.Minute), ui.TimeLimit(ui.NoLimit))
	declaredShardNone  = ui.NewShard0("declaredLimits.shardNone", func() templ.Component { return nil })
	declaredUpload     = ui.NewForm("declaredLimits.upload", saveCover, ui.Direct(coverHooks(3*time.Minute)), ui.TimeLimit(time.Minute))
	declaredUploadFree = ui.NewForm("declaredLimits.uploadFree", saveCover, ui.Direct(coverHooks(ui.NoLimit)))
	declaredUploadNone = ui.NewForm("declaredLimits.uploadNone", saveCover, ui.Direct(coverHooks(0)))
	declaredAnythingIn = []any{declaredProc, declaredProcFree, declaredProcNone, declaredForm, declaredFormFree, declaredFormNone, declaredResource, declaredResFree, declaredResNone, declaredShard, declaredShardFree, declaredShardNone, declaredUpload, declaredUploadFree, declaredUploadNone}
)

// saveCover is the function of the direct forms of the list.
func saveCover(*ui.Cx, struct{ Cover ui.StoredFile }) error { return nil }

// coverHooks are direct-upload hooks that wait limit for their answers.
func coverHooks(limit time.Duration) ui.DirectUpload {
	return ui.DirectUpload{
		Begin:     func(*ui.Cx, ui.FileInfo) (ui.Parts, error) { return ui.Parts{}, nil },
		Complete:  func(*ui.Cx, string, []string) error { return nil },
		Abort:     func(*ui.Cx, string) {},
		HookLimit: limit,
	}
}

// DeclaredTimeLimits lists the declarations that name a time limit, of
// every kind, sorted by kind then name; ui.NoLimit as itself, a declaration
// without a limit not at all. A form's hook limit (ui.DirectUpload's
// HookLimit) is of the kind "upload", beside its own as a "form".
func TestDeclaredTimeLimits(t *testing.T) {
	_ = declaredAnythingIn
	var got []TimeLimit
	for _, l := range DeclaredTimeLimits() {
		if strings.HasPrefix(l.Name, "declaredLimits.") {
			got = append(got, l)
		}
	}
	want := []TimeLimit{
		{"form", "declaredLimits.form", 5 * time.Minute},
		{"form", "declaredLimits.formFree", ui.NoLimit},
		{"form", "declaredLimits.upload", time.Minute},
		{"procedure", "declaredLimits.proc", 3 * time.Minute},
		{"procedure", "declaredLimits.procFree", ui.NoLimit},
		{"resource", "declaredLimits.resource", 10 * time.Second},
		{"resource", "declaredLimits.resourceFree", ui.NoLimit},
		{"shard", "declaredLimits.shard", 2*time.Minute + time.Millisecond},
		{"shard", "declaredLimits.shardFree", ui.NoLimit},
		{"upload", "declaredLimits.upload", 3 * time.Minute},
		{"upload", "declaredLimits.uploadFree", ui.NoLimit},
	}
	if !slices.Equal(got, want) {
		t.Errorf("got\n%v\nwant\n%v", got, want)
	}
}

// The whole list is sorted by kind then name, whatever the process holds.
func TestDeclaredTimeLimitsAreSorted(t *testing.T) {
	list := DeclaredTimeLimits()
	if !slices.IsSortedFunc(list, func(a, b TimeLimit) int {
		return strings.Compare(a.Kind+" "+a.Name, b.Kind+" "+b.Name)
	}) {
		t.Errorf("not sorted by kind, then name: %v", list)
	}
}
