package api

import (
	"math"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"syscall"
	"time"

	"github.com/yspoof/templstack/internal/transpile/testdata/target"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui"
)

// ownSeparator and sepLength are derived from a constant of the target,
// sepLength in two steps; grid has a length that is.
const (
	ownSeparator = string(os.PathSeparator)
	sepLength    = len(ownSeparator) + 1
	pageSize     = 20
)

// The second constant repeats the expression of the first.
const (
	firstMark = iota + os.PathSeparator
	secondMark
)

type weekday int

const (
	sunday weekday = iota
	monday
	tuesday
)

type cells [sepLength]int

var (
	grid  cells
	week  [7]int
	today weekday
	keyed = [...]int{os.PathSeparator: 1}
)

// TargetConst reads constants whose value depends on the build target.
var TargetConst = map[string]any{
	"targetOS":        runtime.GOOS == "linux",
	"targetText":      "on " + runtime.GOOS + "/" + runtime.GOARCH,
	"targetArch":      runtime.GOARCH,
	"targetSeparator": name + string(os.PathSeparator),
	"targetList":      string(os.PathListSeparator),
	"targetFilepath":  string(filepath.Separator),
	"targetPathList":  string(filepath.ListSeparator),
	"targetDevNull":   os.DevNull,
	"targetFlag":      os.O_CREATE,
	"targetSyscall":   syscall.O_CREAT,
	"targetOwn":       name + ownSeparator,
	"targetTwice":     sepLength,
	"targetRepeated":  int(secondMark),
	"targetLen":       len(ownSeparator),
	"targetArray":     len([sepLength]int{}),
	"targetDeclared":  len(grid),
	"targetKeyedLen":  len([...]int{os.PathSeparator: 1}),
	"targetKeyedVar":  len(keyed),
	"everyKeyedLen":   len([2]string{runtime.GOOS, "x"}),
	"targetConverted": float64(int64(sepLength)),
	"targetBuilt":     target.Built,
	"targetLocal":     func() string { const here = "on " + runtime.GOOS; return here },
	"targetSwitch": func() int {
		switch runtime.GOOS {
		case "linux":
			return 1
		}
		return 2
	},
	"targetCase": func() bool {
		switch name {
		case runtime.GOOS:
			return true
		}
		return false
	},
	"targetDelay":     func() { ui.After(time.Duration(sepLength)*time.Second, func() { open = true }) },
	"targetFile":      static.URL(runtime.GOOS + ".png"),
	"targetElement":   func() { rx.ElementByID(runtime.GOOS).Focus() },
	"everyDuration":   int64(time.Second * 2),
	"everyStatus":     http.StatusOK,
	"everyPi":         math.Pi,
	"everyLen":        len("abc"),
	"everyArray":      len(week),
	"everyOwn":        n * pageSize,
	"everyEnum":       today == tuesday,
	"everyOther":      n * target.Size,
	"everyOtherEnum":  target.High,
	"everyReadOnly":   os.O_RDONLY,
	"everyMaxInt":     n == math.MaxInt,
	"everyWordSize":   strconv.IntSize,
	"everyUnfollowed": target.Separator,
}
