package blockstops

import "github.com/yspoof/templstack/ui"

// Answers is the input of a form whose controls stop a block.
type Answers struct {
	Agree bool
	Score float64
	Count int
	Picks []int
}

var answers = ui.NewForm("templgenTest.blockstopsAnswers", func(cx *ui.Cx, in Answers) error { return nil })

type holder struct{ Form ui.Form[Answers] }

var held = holder{Form: answers}
