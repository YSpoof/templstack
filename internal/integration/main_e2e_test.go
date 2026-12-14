//go:build e2e

package integration

import "testing"

// TestMainInTheBrowser runs main.js with the Navigation API driver and with
// the History driver; each run starts from an empty todo list.
func TestMainInTheBrowser(t *testing.T) {
	bothDrivers(t, func(t *testing.T, d string) {
		emptyTasks(t)
		compareSeen(t, inBrowser(t, app(), d, "/", "main"), map[string]any{
			"visit /counter":           true,
			"firstInitial":             "3",
			"resetDisabledInitially":   true,
			"firstAfterTwoPlus":        "5",
			"parityAfterTwoPlus":       "odd",
			"resetDisabledAfterChange": false,
			"firstAfterDouble":         "10",
			"parityAfterDouble":        "even",
			"secondUntouched":          "-2",
			"secondNegativeShown":      true,
			"secondAfterThreePlus":     "1",
			"secondNegativeShownLater": false,
			"firstAfterReset":          "3",
			"resetDisabledAfterReset":  true,

			"visit /posts":   true,
			"postTitles":     []any{"Hello", "Signals", "Routes"},
			"visit /posts/2": true,
			"postHeading":    "Posts",
			"postTitle":      "Signals",
			"likes":          "2",

			"visit /search":    true,
			"searchInitial":    []any{"go", "gopher", "goroutine", "golang", "generate"},
			"searchGo":         []any{"go", "gopher", "goroutine", "golang"},
			"likesRaised":      "3",
			"likesOther":       "0",
			"searchGol":        []any{"golang"},
			"searchGolSecond":  []any{"golang"},
			"likesKept":        "3",
			"likesSecondKept":  "0",
			"likesAfterRender": "4",
			"searchFast":       []any{"server"},
			"searchFastSecond": []any{"server"},
			"likesAfterFast":   "4",

			"todosPreloaded":          true,
			"visit /todos":            true,
			"todosInitial":            "Nothing to do yet.",
			"addDisabledInitially":    true,
			"todosRefused":            "Write a title first.",
			"addDisabledWhilePending": true,
			"todosAdded":              []any{"open: Write the tests"},
			"titleAfterAdd":           "",
			"answerAfterAdd":          "",
			"todosToggled":            []any{"done: Write the tests"},
			"todosAnother":            []any{"done: Write the tests", "open: Ship it"},
			"firstStillChecked":       true,
			"todosStayed":             true,
			"todosFetches":            1.0,

			"likesBeforeBack":       "2",
			"backArrived":           true,
			"backHeading":           "Posts",
			"forwardArrived":        true,
			"likesAfterForward":     "0",
			"likesWorkAfterForward": "1",

			"forgedArrived":          true,
			"forgedShownAsText":      true,
			"forgedComments":         0.0,
			"forgedElements":         false,
			"forgedMarkerAttributes": 0.0,

			"visit /posts/missing":  true,
			"notFound":              "No such post",
			"notFoundHasNavigation": true,
		}, true)
	})
}
