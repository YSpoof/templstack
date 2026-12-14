package api

import (
	"strconv"
	str "strings"

	"github.com/yspoof/templstack/rx"
)

// StdCalls calls the mapped functions of strings, under another name, and
// strconv, rx.ParseInt and rx.ParseDecimal.
var StdCalls = map[string]any{
	"stdStrings":   str.HasPrefix(s, "a") && str.HasSuffix(s, t) && str.Contains(s, "") && str.Index(s, ",") >= 0,
	"stdReplace":   str.Join(str.Split(str.ReplaceAll(str.TrimSpace(s), ".", ""), ","), "|"),
	"stdItoa":      strconv.Itoa(n),
	"parseValue":   rx.ParseInt(label.Get()).Value,
	"parseOK":      rx.ParseInt(s).OK,
	"parseDecimal": rx.ParseDecimal(label.Get(), 2).Value,
	"decimalValue": rx.ParseDecimal(s, 2).Value,
	"decimalOK":    rx.ParseDecimal(s, n).OK,
}
