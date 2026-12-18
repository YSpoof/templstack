package blocks_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"html"
	"regexp"
)

// markerPayload matches the payload of each reactive text and data-ts
// marker attribute in a server's block body, in order: the markers whose
// browser payload @N the driver resolves (driver.js markerSignals).
var markerPayload = regexp.MustCompile(`<!--ts\$ \S+ \S+ ([^>]*)-->|data-ts-[0-9a-f]+\.[0-9]+="\S+ \S+ \S+ ([^"]*)"|data-ts-model="\S+ ([^"]*?)(?: lazy| debounce:[0-9]+)?"`)

// identity matches a signal's identity: a number in a page, "S:N" in a
// region.
var identity = regexp.MustCompile(`^(?:[0-9]+|"[0-9]+:[0-9]+")$`)

// serverSignals returns, for each marker of body in order, the [identity,
// type] of each signal among its captures: a capture [ID, TYPE, VALUE]
// whose type is not "=", a derived value's.
func serverSignals(body string) ([][]jsontext.Value, error) {
	out := [][]jsontext.Value{}
	for _, m := range markerPayload.FindAllStringSubmatch(body, -1) {
		payload := m[1]
		if payload == "" {
			payload = html.UnescapeString(m[2] + m[3])
		}
		var captures []jsontext.Value
		if err := json.Unmarshal([]byte(payload), &captures); err != nil {
			return nil, err
		}
		list := []jsontext.Value{}
		for _, c := range captures {
			var triple []jsontext.Value
			var kind string
			if json.Unmarshal(c, &triple) != nil || len(triple) != 3 || !identity.Match(triple[0]) || json.Unmarshal(triple[1], &kind) != nil || kind == "=" {
				continue // a value, a ref, a derived value
			}
			pair, _ := json.Marshal([]jsontext.Value{triple[0], triple[1]})
			list = append(list, pair)
		}
		out = append(out, list)
	}
	return out, nil
}

// signalsEqual reports whether the browser's signals, from the driver, are
// the server's.
func signalsEqual(browser jsontext.Value, server [][]jsontext.Value) bool {
	var got [][]jsontext.Value
	if json.Unmarshal(browser, &got) != nil || len(got) != len(server) {
		return false
	}
	for i := range got {
		if len(got[i]) != len(server[i]) {
			return false
		}
		for j := range got[i] {
			a, b := got[i][j].Clone(), server[i][j].Clone()
			if a.Compact() != nil || b.Compact() != nil || string(a) != string(b) {
				return false
			}
		}
	}
	return true
}

// signalsMatch reports whether the signals of the markers of the browser's
// render are those of the server's body: the identities each State took.
func signalsMatch(body string, browser jsontext.Value) bool {
	server, err := serverSignals(body)
	return err == nil && signalsEqual(browser, server)
}

// serverSignalsText is serverSignals of body as JSON, for a message.
func serverSignalsText(body string) string {
	server, err := serverSignals(body)
	if err != nil {
		return err.Error()
	}
	text, _ := json.Marshal(server)
	return string(text)
}
