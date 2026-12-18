package main

import (
	"context"
	"strconv"
	"time"

	"github.com/yspoof/templstack/ui"
)

// maxAge is how long the browser keeps the choices.
const maxAge = 365 * 24 * time.Hour

// texts holds the page's texts in each language it speaks.
var texts = map[string]map[string]string{
	"en": {
		"title":  "Your profile",
		"name":   "Name",
		"hello":  "Hello",
		"more":   "More options",
		"news":   "Send me the newsletter",
		"tasks":  "Tasks",
		"remove": "Remove the first task",
		"note":   "Note",
		"save":   "Save",
	},
	"pt": {
		"title":  "Seu perfil",
		"name":   "Nome",
		"hello":  "Olá",
		"more":   "Mais opções",
		"news":   "Quero receber a newsletter",
		"tasks":  "Tarefas",
		"remove": "Remover a primeira tarefa",
		"note":   "Nota",
		"save":   "Salvar",
	},
}

// langOf returns the language the request's cookie names. The cookie comes
// from the browser, so anything but a known language reads as English.
func langOf(ctx context.Context) string {
	if lang := ui.Cookie(ctx, "lang"); texts[lang] != nil {
		return lang
	}
	return "en"
}

// tr returns the text key in the language of the request.
func tr(ctx context.Context, key string) string { return texts[langOf(ctx)][key] }

// ProfileView is what the page shows, in the visitor's language: its texts,
// the tasks they have not removed and the note they saved.
type ProfileView struct {
	Title, Name, Hello, More, News, TasksTitle, Remove, Note, Save string
	SavedNote                                                      string
	Tasks                                                          []Task
}

// profile reads the cookies of the request: the language, the removed tasks
// and the note. A refresh of the page reads it again.
var profile = ui.NewResource0("language.profile", func(cx *ui.Cx) (ProfileView, error) {
	t := texts[langOf(cx)]
	return ProfileView{
		Title: t["title"], Name: t["name"], Hello: t["hello"], More: t["more"], News: t["news"],
		TasksTitle: t["tasks"], Remove: t["remove"], Note: t["note"], Save: t["save"],
		SavedNote: ui.Cookie(cx, "note"),
		Tasks:     tasksOf(cx),
	}, nil
})

// setLanguage keeps the visitor's choice in a cookie and refreshes the page:
// the browser fetches it again, renders it in the new language and keeps
// what the visitor entered. A language the page does not speak changes
// nothing.
var setLanguage = ui.NewProc1("language.set", func(cx *ui.Cx, lang string) struct{} {
	if texts[lang] != nil {
		ui.SetCookie(cx, "lang", lang, maxAge)
		cx.RefreshPage()
	}
	return struct{}{}
})

// Task is a row of the task list; its Done box is bound by Key.
type Task struct {
	Key  int
	Name string
	Done bool
}

// allTasks is the list before the visitor removes any.
var allTasks = []Task{{Key: 1, Name: "Milk"}, {Key: 2, Name: "Bread"}, {Key: 3, Name: "Eggs"}}

// tasksOf returns the tasks the visitor has not removed: the cookie counts
// the removed ones, from the first.
func tasksOf(ctx context.Context) []Task {
	n, err := strconv.Atoi(ui.Cookie(ctx, "removed"))
	if err != nil || n < 0 {
		n = 0
	}
	return allTasks[min(n, len(allTasks)):]
}

// removeFirst removes the first task on the server and refreshes the page:
// the boxes the visitor ticked stay on their own rows, by their ids.
var removeFirst = ui.NewProc0("language.removeFirst", func(cx *ui.Cx) struct{} {
	removed := len(allTasks) - len(tasksOf(cx))
	ui.SetCookie(cx, "removed", strconv.Itoa(min(removed+1, len(allTasks))), maxAge)
	cx.RefreshPage()
	return struct{}{}
})

// maxNote is the longest note kept, in bytes. The note comes from the
// visitor and a cookie has a size limit, which ui.SetCookie enforces by
// panicking: the bound is checked here, before it.
const maxNote = 200

// saveNote keeps the note in a cookie and refreshes the page; the handler
// that calls it closes the dialog. A note longer than maxNote changes
// nothing.
var saveNote = ui.NewProc1("language.saveNote", func(cx *ui.Cx, note string) struct{} {
	if len(note) > maxNote {
		return struct{}{}
	}
	ui.SetCookie(cx, "note", note, maxAge)
	cx.RefreshPage()
	return struct{}{}
})
