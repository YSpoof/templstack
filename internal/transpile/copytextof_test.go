package transpile_test

import "testing"

// ui.CopyTextOf(ref) is ui.CopyText given the ref: the browser reads the
// element's text when the handler runs (browser/device.js), so the call is
// awaited with the run, as ui.CopyText is. Where it is refused is in
// testdata/rejected/copytextof.go.
func TestCopyTextOf(t *testing.T) {
	for key, want := range map[string]string{
		"copyOfRef":    `(field, flag) => async (e$, run$) => { (await $.copyText(run$, field)); flag.set(true); }`,
		"copyOfID":     `() => async (e$, run$) => { (await $.copyText(run$, $.byID("invite"))); }`,
		"copyOfIf":     `(field, flag) => async (e$, run$) => { if ((await $.copyText(run$, field))) { flag.set(true); } }`,
		"copyOfEffect": `(opener) => async (v, run$) => { (await $.copyText(run$, opener)); }`,
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Source != want {
			t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want)
		}
	}
}
