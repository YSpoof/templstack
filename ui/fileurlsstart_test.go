package ui

import "testing"

// Generated code that names a file no package registered, the code of
// another program, stops the program at start-up, when a tree's Handler
// builds its assets (checkFiles in Assets), naming the view or the table
// and the file: no request meets the panic of the module's text
// (withFiles).
func TestUnregisteredFileStopsAtStart(t *testing.T) {
	const id = "f11e0000000000aa"
	const key = "uiFileTest.Stray"
	registerView(key, `[() => (b) => $.file("`+id+`"), []]`, "() => []", nil)
	forgetView(t, key)
	mustPanic(t, "a view", func() { Assets() }, "the view of page "+key, id, "templstack generate ./...")
	views.Lock()
	delete(views.byKey, key)
	views.Unlock()

	const table = "f11e00aa"
	forget := func() {
		registry.Lock()
		defer registry.Unlock()
		delete(registry.sources, table)
		delete(registry.files, table)
		registry.exprs = nil
	}
	t.Cleanup(forget)
	registerScript(table, `[[() => $.file("`+id+`"), []]]`)
	mustPanic(t, "a table", func() { Assets() }, table, id, "templstack generate ./...")
	forget()
	Assets() // the registered files of the other tests' code: no panic
}
