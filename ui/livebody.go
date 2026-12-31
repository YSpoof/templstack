package ui

import (
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
)

// The forms of a connection's body and of an update's, for messages.
const (
	liveBodyForm  = `the body is {"shards": {NAME: GEN}, "resources": {NAME: GEN}, "events": [NAME]}, resources and events optional`
	namesBodyForm = `the body is {"conn": CONN, "token": TOKEN, "shards": {NAME: GEN}, "resources": {NAME: GEN}, "events": [NAME]}, resources and events optional`
)

// liveIDForm is the form of a connection's id and of an update's token:
// 16 bytes in base64url.
var liveIDForm = regexp.MustCompile(`^[A-Za-z0-9_-]{22}$`)

// liveRequestBody is the body of a connection or of an update of its
// names: the connection's id and the update's token, an update's only, the
// live shards and the live resources with the generation the page saw of
// each, nil resources for a body without them, and the server events; and
// the session the request carried.
type liveRequestBody struct {
	conn      string
	token     string
	shards    map[string]uint64
	resources map[string]uint64
	events    []string
	session   string
}

// readLiveBody reads {"shards": {NAME: GEN, ...}, "resources": {NAME: GEN,
// ...}, "events": [NAME, ...]}, with "conn": CONN and "token": TOKEN for an
// update, strictly, the resources and the events optional, the keys in any
// order, to its end, so the server's background read runs without a read
// deadline afterwards: at most liveMaxNames names of the three kinds
// together, each once in its kind, GEN a whole number from 0 to
// liveGenMax.
func readLiveBody(r io.Reader, update bool) (body liveRequestBody, err error) {
	form := liveBodyForm
	if update {
		form = namesBodyForm
	}
	dec := jsontext.NewDecoder(r) // refuses repeated names and invalid UTF-8
	if err := expect(dec, '{', "an object"); err != nil {
		return body, err
	}
	names := 0
	count := func() error {
		if names++; names > liveMaxNames {
			return fmt.Errorf("more than %d names", liveMaxNames)
		}
		return nil
	}
	for dec.PeekKind() != '}' {
		tok, err := dec.ReadToken()
		if err != nil {
			return body, err
		}
		switch tok.String() {
		case "shards":
			body.shards, err = readLiveGens(dec, count, "an object of shards")
		case "resources":
			body.resources, err = readLiveGens(dec, count, "an object of resources")
		case "events":
			body.events, err = readLiveEvents(dec, count)
		case "conn":
			body.conn, err = readLiveID(dec, update, form)
		case "token":
			body.token, err = readLiveID(dec, update, form)
		default:
			err = errors.New(form)
		}
		if err != nil {
			return body, err
		}
	}
	if body.shards == nil || update && (body.conn == "" || body.token == "") {
		return body, errors.New(form)
	}
	if _, err := dec.ReadToken(); err != nil { // the closing brace
		return body, err
	}
	return body, bodyEnd(dec, "the object")
}

// readLiveID reads a connection's id or an update's token, which only an
// update's body has; form is the body's form, for the error.
func readLiveID(dec *jsontext.Decoder, update bool, form string) (string, error) {
	tok, err := dec.ReadToken()
	if err == nil && (!update || tok.Kind() != '"' || !liveIDForm.MatchString(tok.String())) {
		err = errors.New(form)
	}
	return tok.String(), err
}

// readLiveGens reads the object of shards or of resources of a
// connection's body, what for its error, calling count for each name.
func readLiveGens(dec *jsontext.Decoder, count func() error, what string) (map[string]uint64, error) {
	if err := expect(dec, '{', what); err != nil {
		return nil, err
	}
	sent := map[string]uint64{}
	for dec.PeekKind() != '}' {
		if err := count(); err != nil {
			return nil, err
		}
		tok, err := dec.ReadToken()
		if err != nil {
			return nil, err
		}
		name := tok.String()
		raw, err := dec.ReadValue()
		if err != nil {
			return nil, err
		}
		if !exactNumber(raw) {
			return nil, fmt.Errorf("generation %.40s of %.40q is not a whole number from 0 to 2^53-1", raw, name)
		}
		sent[name], _ = strconv.ParseUint(string(raw), 10, 64)
	}
	_, err := dec.ReadToken() // the closing brace
	return sent, err
}

// readLiveEvents reads the array of server events of a connection's body,
// each a string once, calling count for each.
func readLiveEvents(dec *jsontext.Decoder, count func() error) ([]string, error) {
	if err := expect(dec, '[', "an array of events"); err != nil {
		return nil, err
	}
	events := []string{}
	for dec.PeekKind() != ']' {
		if err := count(); err != nil {
			return nil, err
		}
		tok, err := dec.ReadToken()
		if err != nil {
			return nil, err
		}
		if tok.Kind() != '"' || slices.Contains(events, tok.String()) {
			return nil, errors.New("the events are names, each once")
		}
		events = append(events, tok.String())
	}
	_, err := dec.ReadToken() // the closing bracket
	return events, err
}
