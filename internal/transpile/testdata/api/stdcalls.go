package api

import (
	"net/url"
	"strconv"
	str "strings"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/format"
	fm "github.com/yspoof/templstack/format"
	"github.com/yspoof/templstack/rx"
)

// StdCalls calls the mapped functions of strings, under another name, and
// strconv, rx.ParseInt and rx.ParseDecimal, the case and escape calls,
// templ.URL and the functions of package format, also under another name.
var StdCalls = map[string]any{
	"stdStrings":    str.HasPrefix(s, "a") && str.HasSuffix(s, t) && str.Contains(s, "") && str.Index(s, ",") >= 0,
	"stdReplace":    str.Join(str.Split(str.ReplaceAll(str.TrimSpace(s), ".", ""), ","), "|"),
	"stdItoa":       strconv.Itoa(n),
	"stdFormatBool": strconv.FormatBool(flag.Get()),
	"parseValue":    rx.ParseInt(label.Get()).Value,
	"parseOK":       rx.ParseInt(s).OK,
	"parseDecimal":  rx.ParseDecimal(label.Get(), 2).Value,
	"decimalValue":  rx.ParseDecimal(s, 2).Value,
	"decimalOK":     rx.ParseDecimal(s, n).OK,
	"stdCase":       str.ToUpper(s) + str.ToLower(label.Get()),
	"stdEscape":     "/q/" + url.PathEscape(s) + "?q=" + url.QueryEscape(t),
	"stdURL":        templ.URL(s),
	"safeURL":       templ.SafeURL(s),
	"formatDate":    format.Date(n, format.DMY, -180),
	"formatLayout":  format.Date(n, format.Layout(s), 0),
	"formatNumbers": format.Decimal(n, 2, format.PT) + format.Money(n, format.BRL) + format.Fixed(x, 2, format.EN),
	"formatWords":   format.Number(n, format.Plain) + format.Plural(n, "item", "itens") + format.UpperFirst(s),
	"formatAlias":   fm.Number(n, fm.PT),
}
