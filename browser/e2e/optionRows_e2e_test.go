//go:build e2e

package e2e_test

import (
	"encoding/json/v2"
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/gen"
)

// rowsKey is the script key of this test's expression table: 0 counts the
// version up, 1 is its text, 2 the text of a string, and from rowsFirst on
// stands the block of each case, then the one around each case.
const (
	rowsKey   = "e2e0b0e5"
	rowsFirst = 3
)

// rowsToken is the page's token.
const rowsToken = "ROWSTOKENROWSTOKENROWSTOK2"

// rowsCase is one select whose options a block renders, the renders written
// as optionCase has them, with the words between "[" and "]" the rows of a
// for loop. The block stands inside the select, or around it with whole.
type rowsCase struct {
	optionCase
	whole bool

	// around has the select and its block stand in another block, which reads
	// the signal alone: it renders again, and binds the select anew, when the
	// signal changes, and the block inside alone when the version does.
	around bool

	// signal is what the signal of a bound select holds with each render, the
	// last one from there on; "" for no binding. The binding is two-way or,
	// with oneWay, a reactive value attribute.
	signal string
	oneWay bool

	later   string // the values chosen after the first update, one after the other
	key     string // the key of the option shown, where its value does not tell
	reset   bool   // each update also resets the form of the select
	differs string // why the select does not show the signal's value
}

// rowsUpdates is how often the page's blocks render again.
const rowsUpdates = 4

const oneWayChoice = "a one-way binding writes no signal: the visitor's choice stays"

// value is what the signal of c holds with render version.
func (c rowsCase) value(version int) string {
	values := strings.Fields(c.signal)
	return values[min(version, len(values)-1)]
}

// entry is the entry of c's signal, the i-th case, as the page declares it.
func (c rowsCase) entry(i int) string {
	return fmt.Sprintf(`[%d,"t",%q]`, i+1, c.value(0))
}

var rowsCases = []rowsCase{
	// The visitor's choice stays, wherever the rows around it go.
	{optionCase: optionCase{id: "prepend", renders: []string{"[ a dory ]", "[ qwen a dory ]"}, chosen: "dory", want: "dory"}},
	{optionCase: optionCase{id: "append", renders: []string{"[ a dory ]", "[ a dory qwen ]"}, chosen: "dory", want: "dory"}},
	{optionCase: optionCase{id: "reverse", renders: []string{"[ a b dory ]", "[ dory b a ]"}, chosen: "dory", want: "dory"}},
	{optionCase: optionCase{id: "reverseFirst", renders: []string{"[ dory b a ]", "[ a b dory ]"}, chosen: "dory", want: "dory"}},
	{optionCase: optionCase{id: "otherRemoved", renders: []string{"[ a b dory ]", "[ b dory ]"}, chosen: "dory", want: "dory"}},
	{optionCase: optionCase{id: "disabledChoice", renders: []string{"[ a dory ]", "[ a dory# ]"}, chosen: "dory", want: "dory"}},
	{optionCase: optionCase{id: "listbox", attributes: ` size="4"`, renders: []string{"[ a dory ]", "[ qwen a dory ]"}, chosen: "dory", want: "dory"}},
	{optionCase: optionCase{id: "inGroup", renders: []string{"(g [ a dory ] )", "(g [ qwen a dory ] )"}, chosen: "dory", want: "dory"}},
	{whole: true, optionCase: optionCase{id: "whole", renders: []string{"[ a dory ]", "[ qwen a dory ]"}, chosen: "dory", want: "dory"}},

	// Nothing chosen: what a page loaded now shows.
	{optionCase: optionCase{id: "untouchedPrepend", renders: []string{"[ a dory ]", "[ qwen a dory ]"}, want: "qwen"}},
	{optionCase: optionCase{id: "untouchedAppend", renders: []string{"[ a dory ]", "[ a dory qwen ]"}, want: "a"}},
	{optionCase: optionCase{id: "untouchedReverse", renders: []string{"[ a b dory ]", "[ dory b a ]"}, want: "dory"}},
	{optionCase: optionCase{id: "untouchedRemoved", renders: []string{"[ a dory ]", "[ qwen dory ]"}, want: "qwen"}},
	{optionCase: optionCase{id: "untouchedEmptied", renders: []string{"[ a dory ]", "[ ]", "[ x a ]"}, want: "x"}},
	{optionCase: optionCase{id: "untouchedPlaceholder", renders: []string{"p!# [ a ]", "p!# [ qwen a ]"}, want: "p"}},
	{optionCase: optionCase{id: "untouchedMark", renders: []string{"[ a b! ]", "[ qwen a b! ]"}, want: "b"}},
	{optionCase: optionCase{id: "untouchedMarkMoved", renders: []string{"[ a b! c ]", "[ a! b c ]"}, want: "a"}},
	{optionCase: optionCase{id: "untouchedMarkGone", renders: []string{"[ a b! ]", "[ qwen a b ]"}, want: "qwen"}},
	{optionCase: optionCase{id: "untouchedMarkAbove", renders: []string{"[ a b! ]", "[ a! b! ]"}, want: "b"}},
	{optionCase: optionCase{id: "untouchedNewMarkAbove", renders: []string{"[ a b! ]", "[ qwen! a b! ]"}, want: "b"}},
	{optionCase: optionCase{id: "untouchedGroup", renders: []string{"(g [ a dory ] )", "(g [ qwen a dory ] )"}, want: "qwen"}},
	{optionCase: optionCase{id: "untouchedGroupRows", renders: []string{"[ (g a ) (h dory ) ]", "[ (h dory ) (g a ) ]"}, want: "dory"}},
	{optionCase: optionCase{id: "untouchedTwoLists", renders: []string{"[ a ] [ b ]", "[ ] [ c b ]"}, want: "c"}},
	{optionCase: optionCase{id: "untouchedListbox", attributes: ` size="4"`, renders: []string{"[ a dory ]", "[ qwen a dory ]"}, want: ""}},
	{optionCase: optionCase{id: "untouchedMultiple", attributes: " multiple", renders: []string{"[ a b ]", "[ qwen a b ]"}, want: ""}},
	{optionCase: optionCase{id: "untouchedUnkeyed", unkeyed: true, renders: []string{"[ a dory ]", "[ qwen a dory ]"}, want: "qwen"}},
	{whole: true, optionCase: optionCase{id: "untouchedWhole", renders: []string{"[ a dory ]", "[ qwen a dory ]"}, want: "qwen"}},
	{whole: true, optionCase: optionCase{id: "untouchedOutside", renders: []string{"x [ a dory ]", "[ qwen a dory ]"}, want: "qwen"}},

	// The chosen row left: what a page loaded now shows.
	{optionCase: optionCase{id: "removed", renders: []string{"[ a dory ]", "[ a qwen ]"}, chosen: "dory", want: "a"}},
	{optionCase: optionCase{id: "removedNewFirst", renders: []string{"[ a dory ]", "[ qwen a ]"}, chosen: "dory", want: "qwen"}},
	{optionCase: optionCase{id: "removedAll", renders: []string{"[ a dory ]", "[ x y ]"}, chosen: "dory", want: "x"}},
	{optionCase: optionCase{id: "removedReordered", renders: []string{"[ a b dory ]", "[ b a ]"}, chosen: "dory", want: "b"}},
	{optionCase: optionCase{id: "removedDefault", renders: []string{"[ a b! dory ]", "[ a b! ]"}, chosen: "dory", want: "b"}},
	{optionCase: optionCase{id: "removedDefaultChosenBefore", renders: []string{"[ a b! dory ]", "[ a b! ]"}, chosen: "dory b dory", want: "b"}},
	{optionCase: optionCase{id: "removedFirstChosenBefore", renders: []string{"[ a dory ]", "[ qwen a ]"}, chosen: "dory a dory", want: "qwen"}},
	{optionCase: optionCase{id: "removedChangedChosenBefore", renders: []string{"[ a b dory ]", "[ b a# c ]"}, chosen: "a dory", want: "b"}},
	{optionCase: optionCase{id: "removedTwice", renders: []string{"[ a dory ]", "[ a b ]", "[ qwen a b ]"}, chosen: "dory", want: "qwen"}},
	{optionCase: optionCase{id: "removedListbox", attributes: ` size="4"`, renders: []string{"[ a dory ]", "[ qwen a ]"}, chosen: "dory", want: ""}},
	{optionCase: optionCase{id: "removedInGroup", renders: []string{"(g [ a dory ] )", "(g [ qwen a ] )"}, chosen: "dory", want: "qwen"}},
	{optionCase: optionCase{id: "removedGroupRow", renders: []string{"[ (g a ) (h dory ) ]", "[ (f x ) (g a ) ]"}, chosen: "dory", want: "x"}},
	{optionCase: optionCase{id: "removedMarkInLaterList", renders: []string{"[ a dory ] [ b! ]", "[ a ] [ c b! ]"}, chosen: "dory", want: "b"}},
	{optionCase: optionCase{id: "removedMarkGoneInLaterList", renders: []string{"[ a dory ] [ b! ]", "[ a ] [ b ]"}, chosen: "b dory", want: "a"}},
	{optionCase: optionCase{id: "removedNewFirstInLaterList", renders: []string{"[ dory ] [ b ]", "[ ] [ c b ]"}, chosen: "b dory", want: "c"}},
	// The chosen option left from outside the rows, an option the visitor had
	// chosen before among them.
	{optionCase: optionCase{id: "removedOutside", renders: []string{"x [ a dory ]", "[ qwen a dory ]"}, chosen: "a x", want: "qwen"}},
	{whole: true, optionCase: optionCase{id: "removedOutsideWhole", renders: []string{"x [ a dory ]", "[ qwen a dory ]"}, chosen: "a x", want: "qwen"}},
	{optionCase: optionCase{id: "removedOutsideMarkGone", renders: []string{"x [ a b! ]", "[ a b ]"}, chosen: "b x", want: "a"}},
	{optionCase: optionCase{id: "removedOutsideMarked", renders: []string{"x [ a b! ]", "[ qwen a b! ]"}, chosen: "a b x", want: "b"}},

	// A row the render marks selected, new or already there, leaves the
	// choice alone; one the visitor chose again, after the choice before it
	// left, too.
	{optionCase: optionCase{id: "newSelected", renders: []string{"[ a dory ]", "[ qwen! a dory ]"}, chosen: "dory", want: "dory"}},
	{optionCase: optionCase{id: "oldSelected", renders: []string{"[ a b dory ]", "[ a b! dory ]"}, chosen: "dory", want: "dory"}},
	{optionCase: optionCase{id: "oldSelectedChosenBefore", renders: []string{"[ a b dory ]", "[ a b! dory ]"}, chosen: "b dory", want: "dory"}},
	{later: "a b", optionCase: optionCase{id: "chosenAfterRemoved", renders: []string{"[ a b dory ]", "[ a b! ]", "[ a! b ]"}, chosen: "b dory", want: "b"}},
	{optionCase: optionCase{id: "sameSelected", renders: []string{"[ a! dory ]", "[ a! qwen dory ]"}, chosen: "dory", want: "dory"}},
	{optionCase: optionCase{id: "twoSelected", renders: []string{"[ a b dory ]", "[ b! a q! dory ]"}, chosen: "dory", want: "dory"}},

	{optionCase: optionCase{id: "multiple", attributes: " multiple", renders: []string{"[ a b dory ]", "[ qwen dory b a ]"}, chosen: "a dory", want: "dory a"}},
	{optionCase: optionCase{id: "multipleRemoved", attributes: " multiple", renders: []string{"[ a! b dory ]", "[ qwen a! b ]"}, chosen: "b dory", want: "b"}},

	// Rows without a key match by position.
	{optionCase: optionCase{id: "unkeyed", unkeyed: true, renders: []string{"[ a dory ]", "[ qwen a dory ]"}, chosen: "dory", want: "a"}},

	// A select a signal writes stays on the signal's option.
	{signal: "a", optionCase: optionCase{id: "boundFirst", renders: []string{"[ a b ]", "[ qwen a b ]"}, want: "a"}},
	{signal: "b", optionCase: optionCase{id: "boundSecond", renders: []string{"[ a b ]", "[ qwen b a ]"}, want: "b"}},
	{signal: "b", optionCase: optionCase{id: "boundMarkGone", renders: []string{"[ a b! ]", "[ a b ]"}, want: "b"}},
	{signal: "b", optionCase: optionCase{id: "boundOtherMarked", renders: []string{"[ a b! ]", "[ a! b ]"}, want: "b"}},
	{signal: "b", optionCase: optionCase{id: "boundNewMarked", renders: []string{"[ a b ]", "[ q! a b ]"}, want: "b"}},
	{signal: "b", optionCase: optionCase{id: "boundUnkeyed", unkeyed: true, renders: []string{"[ a b ]", "[ qwen a b ]"}, want: "b"}},

	// The signal's option arrives, marked by the author or not.
	{signal: "b", optionCase: optionCase{id: "boundArrives", renders: []string{"[ a ]", "[ a b ]"}, want: "b"}},
	{signal: "b", optionCase: optionCase{id: "boundArrivesMarked", renders: []string{"[ a ]", "[ b! a ]"}, want: "b"}},
	{signal: "b", optionCase: optionCase{id: "boundArrivesOtherMarked", renders: []string{"[ a ]", "[ b a! ]"}, want: "b"}},
	{signal: "b", optionCase: optionCase{id: "boundFilled", renders: []string{"[ ]", "[ a b ]"}, want: "b"}},
	{signal: "b", optionCase: optionCase{id: "boundBack", renders: []string{"[ a b ]", "[ a ]", "[ a b ]"}, want: "b"}},
	{signal: "b", whole: true, optionCase: optionCase{id: "boundArrivesWhole", renders: []string{"x [ a ]", "[ a b ]"}, want: "b"}},
	{signal: "b", oneWay: true, optionCase: optionCase{id: "oneWayArrives", renders: []string{"[ a ]", "[ a b ]"}, want: "b"}},
	// A visitor's choice writes no signal through a one-way binding: it stays.
	{signal: "b", oneWay: true, differs: oneWayChoice, optionCase: optionCase{id: "oneWayChosen", renders: []string{"[ a b c ]", "[ qwen a b c ]"}, chosen: "c", want: "c"}},
	{signal: "b", oneWay: true, optionCase: optionCase{id: "oneWayChosenGone", renders: []string{"[ a b c ]", "[ a b ]"}, chosen: "c", want: "b"}},

	// The signal's option left: what a page loaded now shows.
	{signal: "b", differs: "no option holds b", optionCase: optionCase{id: "boundGone", renders: []string{"[ a b ]", "[ qwen a ]"}, want: "qwen"}},

	// The signal's option in a group, in two lists, and among rows of a block
	// around the select, whose bindings stay.
	{signal: "b", optionCase: optionCase{id: "boundGroup", renders: []string{"(g [ a b ] )", "(g [ qwen a b ] )"}, want: "b"}},
	{signal: "b", optionCase: optionCase{id: "boundGroupArrives", renders: []string{"[ (g a ) ]", "[ (h b ) (g a ) ]"}, want: "b"}},
	{signal: "b", optionCase: optionCase{id: "boundOtherList", renders: []string{"[ a ] [ b ]", "[ b ] [ a ]"}, want: "b"}},
	{signal: "b", optionCase: optionCase{id: "boundLaterList", renders: []string{"[ a ] [ ]", "[ a ] [ c b ]"}, want: "b"}},
	{signal: "b", whole: true, optionCase: optionCase{id: "boundRowsAround", renders: []string{"[ a b ]", "[ qwen a b ]"}, want: "b"}},
	{signal: "b", whole: true, optionCase: optionCase{id: "boundRowsAroundArrives", renders: []string{"[ a ]", "[ a b ]"}, want: "b"}},

	// Two options of the value: the shown one stays, else the first shows.
	{signal: "b", key: "b", optionCase: optionCase{id: "twinShown", renders: []string{"[ a b ]", "[ a k:b b ]"}, want: "b"}},
	{signal: "b", key: "k", optionCase: optionCase{id: "twinArrives", renders: []string{"[ a ]", "[ a k:b b ]"}, want: "b"}},

	// An option takes another value in the render.
	{signal: "b", key: "x", optionCase: optionCase{id: "valueMoves", renders: []string{"[ x:a k:b ]", "[ x:b k:c ]"}, want: "b"}},
	{signal: "b c", optionCase: optionCase{id: "valueFollowed", renders: []string{"[ a k:b ]", "[ a k:c ]"}, want: "c"}},
	{signal: "b", differs: "no option holds b", optionCase: optionCase{id: "valueLeft", renders: []string{"[ a k:b ]", "[ a k:c ]"}, want: "a"}},
	{signal: "b", differs: "no option holds b", optionCase: optionCase{id: "boundNoOption", renders: []string{"[ a ]", "[ qwen a ]"}, want: "qwen"}},

	// The signal changes in the update that changes the rows.
	{signal: "b c", optionCase: optionCase{id: "changedArrives", renders: []string{"[ a b ]", "[ a b c ]"}, want: "c"}},
	{signal: "b a", optionCase: optionCase{id: "changedLeft", renders: []string{"[ a b ]", "[ c a ]"}, want: "a"}},
	{signal: "b c", oneWay: true, optionCase: optionCase{id: "changedOneWay", renders: []string{"[ a b ]", "[ a b c ]"}, want: "c"}},
	{signal: "c c a", whole: true, optionCase: optionCase{id: "changedRowsAround", renders: []string{"x [ a c ]", "[ a c ]", "[ a c q ]"}, want: "a"}},
	// The first render binds the select anew, after its block: in the second
	// the block renders first.
	{signal: "c c a", whole: true, optionCase: optionCase{id: "changedAround", renders: []string{"x [ a c ]", "[ a c ]", "y [ a c q ]"}, want: "a"}},
	{signal: "b b a", whole: true, optionCase: optionCase{id: "changedAroundChosen", renders: []string{"x [ a b c ]", "[ a b c ]", "y [ a b c q ]"}, chosen: "c", want: "a"}},
	{signal: "b b a", whole: true, oneWay: true, optionCase: optionCase{id: "changedAroundOneWay", renders: []string{"x [ a b c ]", "[ a b c ]", "y [ a b c q ]"}, chosen: "c", want: "a"}},

	// A script resets the form in the update: the signal follows the field a task
	// later, so the rows leave the field as the reset set it.
	{signal: "b", reset: true, optionCase: optionCase{id: "scriptReset", renders: []string{"[ a b c ]", "[ a b c q ]"}, chosen: "c", want: "a"}},

	// A visitor's choice stays in a select bound one way, also when the
	// signal's option arrives, or leaves and comes back.
	{signal: "b", oneWay: true, differs: oneWayChoice, optionCase: optionCase{id: "oneWayChosenArrives", renders: []string{"[ a c ]", "[ a b c ]"}, chosen: "c", want: "c"}},
	{signal: "b", oneWay: true, differs: oneWayChoice, optionCase: optionCase{id: "oneWayChosenArrivesMarked", renders: []string{"[ a c ]", "[ a b! c ]"}, chosen: "c", want: "c"}},
	{signal: "b", oneWay: true, differs: oneWayChoice, optionCase: optionCase{id: "oneWayChosenBack", renders: []string{"[ a b c ]", "[ a c ]", "[ a b c ]"}, chosen: "c", want: "c"}},
	{signal: "b", oneWay: true, optionCase: optionCase{id: "oneWayBack", renders: []string{"[ a b c ]", "[ a c ]", "[ a b c ]"}, want: "b"}},

	// The option the select shows when the signal's is gone, a loaded page's, is
	// no choice of the visitor's, though the binding had written it: the signal's
	// option shows as it arrives. The visitor's stays, also the same option
	// chosen again.
	{signal: "b", oneWay: true, optionCase: optionCase{id: "oneWayLeftByPosition", unkeyed: true, renders: []string{"[ a b ]", "[ a c ]", "[ a c b ]"}, want: "b"}},
	{signal: "b a b", oneWay: true, optionCase: optionCase{id: "oneWayLeftWritten", renders: []string{"[ a b ]", "[ a b ]", "[ a b ]", "[ a ]", "[ a b ]"}, want: "b"}},
	{signal: "b", oneWay: true, optionCase: optionCase{id: "oneWayLeftTwice", unkeyed: true, renders: []string{"[ a b ]", "[ a c ]", "[ a c d ]", "[ a c d b ]"}, want: "b"}},
	{signal: "b", oneWay: true, optionCase: optionCase{id: "oneWayLeftTwoLists", unkeyed: true, renders: []string{"[ a b ] [ ]", "[ a c ] [ ]", "[ a c ] [ b ]"}, want: "b"}},
	{signal: "b", oneWay: true, later: "a", differs: oneWayChoice, optionCase: optionCase{id: "oneWayLeftThenChosen", unkeyed: true, renders: []string{"[ a b ]", "[ a c ]", "[ a c b ]"}, want: "a"}},
	{signal: "b", oneWay: true, later: "c", differs: oneWayChoice, optionCase: optionCase{id: "oneWayGoneThenChosen", renders: []string{"[ a b c ]", "[ a c ]", "[ a c q ]", "[ a b c q ]"}, want: "c"}},
	{signal: "b", oneWay: true, later: "c a", differs: oneWayChoice, optionCase: optionCase{id: "oneWayLeftAndBack", unkeyed: true, renders: []string{"[ a b ]", "[ a c ]", "[ a c b ]"}, want: "a"}},

	// No option ever held the signal's value: an untouched select shows what a
	// page loaded now does, as an unbound one.
	{signal: "b", oneWay: true, differs: "no option holds b", optionCase: optionCase{id: "oneWayNoOption", renders: []string{"[ a ]", "[ qwen a ]"}, want: "qwen"}},
	{signal: "zz", oneWay: true, differs: "no option holds zz", optionCase: optionCase{id: "oneWayNoOptionMarked", renders: []string{"[ a b ]", "[ a b! ]"}, want: "b"}},

	// A block around the select binds it anew: for a new value no option holds
	// the server's option shows, and its option as it arrives; with the value
	// the select was bound with before it is left alone, as at the start.
	{signal: "a b zz", whole: true, oneWay: true, differs: "no option holds zz", optionCase: optionCase{id: "oneWayBoundAnew", renders: []string{"a b", "a b", "a b"}, want: "a"}},
	{signal: "a b zz", around: true, oneWay: true, differs: "no option holds zz", optionCase: optionCase{id: "oneWayBoundAnewAround", renders: []string{"[ a b ]"}, want: "a"}},
	{signal: "a b zz", around: true, oneWay: true, optionCase: optionCase{id: "oneWayBoundAnewArrives", renders: []string{"[ a b ]", "[ a b ]", "[ a b ]", "[ a b zz ]"}, want: "zz"}},
	{signal: "zz", whole: true, oneWay: true, differs: "no option holds zz", optionCase: optionCase{id: "oneWayBoundAnewSame", renders: []string{"x a b", "a b"}, chosen: "b", want: "b"}},

	// So in a select bound two-way, bound anew before its rows change.
	{signal: "a b zz", whole: true, differs: "no option holds zz", optionCase: optionCase{id: "boundAnew", renders: []string{"x [ a b ]", "[ a b ]", "y [ a b ]"}, want: "y"}},
	{signal: "a b zz", whole: true, differs: "no option holds zz", optionCase: optionCase{id: "boundAnewRow", renders: []string{"x [ a b ]", "[ a b ]", "y# [ q a b ]"}, want: "q"}},
	{signal: "a b zz", whole: true, optionCase: optionCase{id: "boundAnewArrives", renders: []string{"x [ a b ]", "[ a b ]", "y [ a b ]", "y [ a b zz ]"}, want: "zz"}},
	{signal: "zz", whole: true, differs: "no option holds zz", optionCase: optionCase{id: "boundAnewSame", renders: []string{"x [ a b ]", "y x [ a b ]"}, want: "y"}},

	// The signal's option takes another value in place, in a block around the
	// select: the option the binding wrote, there or as the rows arrived, or the
	// visitor chose two-way, is the signal's and no choice apart from it, as with
	// the block inside.
	{signal: "a b", whole: true, differs: "no option holds b", optionCase: optionCase{id: "boundRenamed", renders: []string{"a k:b", "a k:b", "a k:c"}, want: "a"}},
	{signal: "a b", whole: true, oneWay: true, differs: "no option holds b", optionCase: optionCase{id: "oneWayRenamed", renders: []string{"a k:b", "a k:b", "a k:c"}, want: "a"}},
	{signal: "b", whole: true, differs: "no option holds b", optionCase: optionCase{id: "boundRenamedArrived", renders: []string{"[ a ]", "[ a k:b ]", "a k:c"}, want: "a"}},
	{signal: "b", whole: true, oneWay: true, differs: "no option holds b", optionCase: optionCase{id: "oneWayRenamedArrived", renders: []string{"[ a ]", "[ a k:b ]", "a k:c"}, want: "a"}},
	{signal: "a", whole: true, differs: "no option holds b", optionCase: optionCase{id: "boundRenamedChosen", renders: []string{"a k:b", "a k:c"}, chosen: "b", want: "a"}},
	{signal: "a", differs: "no option holds b", optionCase: optionCase{id: "boundRenamedChosenInside", renders: []string{"a k:b", "a k:c"}, chosen: "b", want: "a"}},
	// So is a one-way choice once the signal takes its value, or the rows give it
	// the signal's.
	{signal: "a b", whole: true, oneWay: true, differs: "no option holds b", optionCase: optionCase{id: "oneWayRenamedCaughtUp", renders: []string{"a k:b", "a k:b", "a k:c"}, chosen: "b", want: "a"}},
	{signal: "b", whole: true, oneWay: true, differs: "no option holds b", optionCase: optionCase{id: "oneWayRenamedTwice", renders: []string{"[ a k:c ]", "[ a k:c ]", "[ a k:b ]", "a k:c"}, chosen: "c", want: "a"}},
	// So is the signal's own option chosen again, or chosen once it arrived.
	{signal: "b", whole: true, oneWay: true, differs: "no option holds b", optionCase: optionCase{id: "oneWayRenamedChosenAgain", renders: []string{"a k:b", "a k:c"}, chosen: "a b", want: "a"}},
	{signal: "b", whole: true, oneWay: true, later: "b", differs: "no option holds b", optionCase: optionCase{id: "oneWayRenamedArrivedChosen", renders: []string{"[ a c ]", "[ a k:b c ]", "a k:q c"}, chosen: "c", want: "a"}},
	{signal: "zz", whole: true, oneWay: true, differs: oneWayChoice, optionCase: optionCase{id: "oneWayRenamedChosen", renders: []string{"a k:b", "a k:c"}, chosen: "b", want: "c"}},

	// HTML ignores a value attribute on a select: without its binding it is no
	// signal's.
	{optionCase: optionCase{id: "strayArrives", attributes: ` value="b"`, renders: []string{"[ a ]", "[ a b ]"}, want: "a"}},
	{optionCase: optionCase{id: "strayPrepend", attributes: ` value="b"`, renders: []string{"[ a b ]", "[ qwen a b ]"}, want: "qwen"}},
	{optionCase: optionCase{id: "strayMarked", attributes: ` value="b"`, renders: []string{"[ a b ]", "[ a b c! ]"}, want: "c"}},
	{optionCase: optionCase{id: "strayChosen", attributes: ` value="b"`, renders: []string{"[ a c ]", "[ a b c ]"}, chosen: "c", want: "c"}},
}

// part is a piece of a block's markup: markup outside rows, or, with rows
// not nil, the rows of one loop, each its key and its markup.
type part struct {
	markup string
	rows   [][2]string
}

// parts splits render version of c, the i-th case, at its lists. A row is an
// option, or an optgroup with its options.
func (c rowsCase) parts(i, version int) []part {
	var out []part
	if c.whole {
		out = append(out, part{markup: c.open(i, version)})
	}
	var row []string
	depth, inList := 0, false
	for word := range strings.FieldsSeq(c.renders[min(version, len(c.renders)-1)]) {
		switch word {
		case "[":
			inList, out = true, append(out, part{rows: [][2]string{}})
			depth = 0
			continue
		case "]":
			inList = false
			continue
		}
		if !inList {
			out = append(out, part{markup: c.optionList(word)})
			continue
		}
		row = append(row, word)
		switch {
		case word == ")":
			depth--
		case word[0] == '(':
			depth++
		}
		if depth > 0 {
			continue
		}
		list := &out[len(out)-1]
		key, _, _ := strings.Cut(strings.Trim(row[0], "(!#"), ":")
		if c.unkeyed {
			key = strconv.Itoa(len(list.rows))
		}
		list.rows = append(list.rows, [2]string{key, c.optionList(strings.Join(row, " "))})
		row = nil
	}
	if c.whole {
		out = append(out, part{markup: `</select>`})
	}
	return out
}

// open writes the start tag of the select of c, the i-th case, in render
// version.
func (c rowsCase) open(i, version int) string {
	var model string
	switch {
	case c.oneWay:
		model = ` value="` + c.value(version) + `" data-ts-` + rowsKey + `.2="` + html.EscapeString(rowsToken+` b value [`+c.entry(i)+`]`) + `"`
	case c.signal != "":
		model = ` data-ts-model="` + html.EscapeString(rowsToken+` [`+c.entry(i)+`]`) + `"`
	}
	return `<select id="` + c.id + `"` + c.attributes + model + `>`
}

// function is the block of c, the i-th case, in the browser: for each part of
// the render of the version, its markup, or a list of its rows, in the
// generator's form.
func (c rowsCase) function(i int) string {
	var renders []any
	for version := range c.renders {
		var pieces []any
		for _, p := range c.parts(i, version) {
			if p.rows == nil {
				pieces = append(pieces, p.markup)
			} else {
				pieces = append(pieces, p.rows)
			}
		}
		renders = append(renders, pieces)
	}
	data, err := json.Marshal(renders)
	if err != nil {
		panic(err)
	}
	return `[(n) => (b) => {
const renders = ` + string(data) + `;
let o = "";
for (const part of renders[Math.min(Number(n.get()), renders.length - 1)]) {
if (typeof part === "string") { o += part; continue; }
o += b.list();
for (const [key, markup] of part) { b.row(o.length, key); o += markup; b.rowEnd(o.length); }
o += b.listEnd();
}
return o;
}, ["si"]]`
}

// content writes c, the i-th case, as the server renders version, in the
// markers of its block, function rowsFirst+i of the table.
func (c rowsCase) content(i, version int) string {
	var b strings.Builder
	if !c.whole {
		b.WriteString(c.open(i, version))
	}
	fmt.Fprintf(&b, `<!--ts%% %s %s.%d [[0,"i","%d"]]-->`, rowsToken, rowsKey, rowsFirst+i, version)
	for _, p := range c.parts(i, version) {
		b.WriteString(p.markup)
		if p.rows == nil {
			continue
		}
		b.WriteString(`<!--ts%r ` + rowsToken + ` -->`)
		for _, row := range p.rows {
			b.WriteString(row[1])
		}
		b.WriteString(`<!--/ts%r ` + rowsToken + `-->`)
	}
	b.WriteString(`<!--/ts% ` + rowsToken + `-->`)
	if !c.whole {
		b.WriteString(`</select>`)
	}
	return b.String()
}

// aroundFunction is the block around c, the i-th case, in the browser: the
// content of the version that gave the signal its value.
func (c rowsCase) aroundFunction(i int) string {
	contents := map[string]string{}
	for version, value := range strings.Fields(c.signal) {
		contents[value] = c.content(i, version)
	}
	data, err := json.Marshal(contents)
	if err != nil {
		panic(err)
	}
	return `[(s) => () => (` + string(data) + `)[s.get()], ["st"]]`
}

// rowsContent writes every case as the server renders version.
func rowsContent(version int) string {
	var b strings.Builder
	for i, c := range rowsCases {
		if c.reset {
			b.WriteString(`<form id="resetForm">`)
		} else {
			b.WriteString(`<div>`)
		}
		if c.around {
			fmt.Fprintf(&b, `<!--ts%% %s %s.%d [%s]-->%s<!--/ts%% %[1]s-->`, rowsToken, rowsKey, rowsFirst+len(rowsCases)+i, c.entry(i), c.content(i, version))
		} else {
			b.WriteString(c.content(i, version))
		}
		if c.reset {
			b.WriteString(`</form>`)
		} else {
			b.WriteString(`</div>`)
		}
	}
	return b.String()
}

// rowsUpdate is the handler that counts the version up, sets each signal to
// what it holds with that version and resets the form; captures are its
// signals, the version first.
func rowsUpdate() (function, captures string) {
	types, entries := []string{`"si"`}, []string{`[0,"i","0"]`}
	var values [][]string
	for i, c := range rowsCases {
		if c.signal != "" {
			types, entries, values = append(types, `"st"`), append(entries, c.entry(i)), append(values, strings.Fields(c.signal))
		}
	}
	data, err := json.Marshal(values)
	if err != nil {
		panic(err)
	}
	return `[(v, ...signals) => () => {
const next = Number(v.get()) + 1;
v.set(BigInt(next));
` + string(data) + `.forEach((values, i) => { if (next < values.length && values[next] !== values[next - 1]) signals[i].set(values[next]); });
document.getElementById("resetForm").reset();
}, [` + strings.Join(types, ",") + `]]`, `[` + strings.Join(entries, ",") + `]`
}

// rowsPage is the page of version 0 for the driver optionMorphE2e.js. The
// version's text stands after the blocks: it changes when they have rendered.
func rowsPage() string {
	chosen, later := map[string][]string{}, map[string][]string{}
	for _, c := range rowsCases {
		if c.chosen != "" {
			chosen[c.id] = strings.Fields(c.chosen)
		}
		if c.later != "" {
			later[c.id] = strings.Fields(c.later)
		}
	}
	choices, err := json.Marshal([]map[string][]string{chosen, later})
	if err != nil {
		panic(err)
	}
	_, captures := rowsUpdate()
	var signals strings.Builder
	for i, c := range rowsCases {
		if c.signal != "" {
			signals.WriteString(`<output id="signal-` + c.id + `"><!--ts$ ` + rowsToken + ` ` + rowsKey + `.2 [` + c.entry(i) + `]-->` + c.value(0) + `<!--/ts$ ` + rowsToken + `--></output>`)
		}
	}
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8"><title>Option rows</title><script src="/e2e/recorder.js"></script>` +
		`<script type="module" src="` + ui.AssetsPath + `runtime.js" data-templstack-token="` + rowsToken + `" data-templstack-build="rows1"></script></head><body>` +
		`<button id="again" data-ts-` + rowsKey + `.0="` + html.EscapeString(rowsToken+` e click `+captures) + `">again</button>` +
		`<div id="shard">` + rowsContent(0) + `</div>` +
		`<p id="version"><!--ts$ ` + rowsToken + ` ` + rowsKey + `.1 [[0,"i","0"]]-->0<!--/ts$ ` + rowsToken + `--></p>` +
		signals.String() +
		`<script type="application/json" id="choices" data-updates="` + strconv.Itoa(rowsUpdates) + `">` + string(choices) + `</script>` +
		`<script type="module" src="/e2e/optionMorph.js"></script></body></html>`
}

var rowsComments = regexp.MustCompile(`<!--.*?-->`)

// TestOptionRowsKeepTheChoiceInTheBrowser proves in Chrome what a select
// shows after a block rendered the rows of its options again one by one
// (blockRows.js): what it shows after a shard's answer, whose driver this
// test shares (TestOptionsKeepTheChoiceInTheBrowser).
func TestOptionRowsKeepTheChoiceInTheBrowser(t *testing.T) {
	update, _ := rowsUpdate()
	table := []string{
		update,
		`[(v) => String(v.get()), ["si"]]`,
		`[(s) => s.get(), ["st"]]`,
	}
	for i, c := range rowsCases {
		table = append(table, c.function(i))
	}
	for i, c := range rowsCases {
		table = append(table, c.aroundFunction(i))
	}
	gen.RegisterScript(rowsKey, `[`+strings.Join(table, ",")+`]`)
	mux := http.NewServeMux()
	serve := func(kind, body string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", kind+"; charset=utf-8")
			w.Write([]byte(body))
		}
	}
	mux.Handle(ui.AssetsPath, ui.Assets())
	mux.Handle("/e2e/recorder.js", serve("text/javascript", recorder))
	mux.Handle("/e2e/optionMorph.js", serve("text/javascript", optionMorphDriver))
	mux.HandleFunc("/e2e/last", serve("text/html", rowsContent(rowsUpdates)))
	mux.HandleFunc("/{$}", serve("text/html", rowsPage()))
	srv := httptest.NewServer(mux)
	defer srv.Close()

	seen := reactiveDump(t, srv.URL+"/")
	if seen["failure"] != nil {
		t.Fatal(seen["failure"])
	}
	for key, want := range map[string]any{"ready": true, "consoleErrors": []any{}} {
		if fmt.Sprint(seen[key]) != fmt.Sprint(want) {
			t.Errorf("%s: saw %v, want %v", key, seen[key], want)
		}
	}
	shown, _ := seen["shown"].(map[string]any)
	loaded, _ := seen["loaded"].(map[string]any)
	marked, _ := seen["marks"].(map[string]any)
	keys, _ := seen["keys"].(map[string]any)
	signals, _ := seen["signals"].(map[string]any)
	for _, c := range rowsCases {
		if shown[c.id] != c.want {
			t.Errorf("%s: options %q, %q chosen: shows %#v, want %q", c.id, c.renders, c.chosen, shown[c.id], c.want)
		}
		last := strings.NewReplacer("[", "", "]", "").Replace(c.renders[len(c.renders)-1])
		got, _ := marked[c.id].(string)
		if want := normalOptions(c.optionList(last)); rowsComments.ReplaceAllString(got, "") != want {
			t.Errorf("%s: options are %v, want %s", c.id, got, want)
		}
		if c.key != "" && keys[c.id] != c.key {
			t.Errorf("%s: shows the option of key %#v, want %q", c.id, keys[c.id], c.key)
		}
		if c.signal != "" {
			if held := signals["signal-"+c.id]; held == nil || (held == shown[c.id]) != (c.differs == "") {
				t.Errorf("%s: shows %#v while its signal holds %#v (differs: %q)", c.id, shown[c.id], held, c.differs)
			}
		}
		if c.signal == "" && (c.chosen == "" || strings.HasPrefix(c.id, "removed")) && loaded[c.id] != c.want {
			t.Errorf("%s: a page loaded now shows %#v, want %q", c.id, loaded[c.id], c.want)
		}
	}
}
