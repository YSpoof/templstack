package top

import (
	"github.com/yspoof/templstack/internal/gosrc/testdata/provide/lib"
	"github.com/yspoof/templstack/internal/gosrc/testdata/provide/mid"
)

// X needs mid and lib to agree on lib.T.
var X lib.T = mid.M
