package ui

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"strings"

	"github.com/yspoof/templstack/internal/render"
)

// frameParts returns, for a development render, the parts of the frame of
// doc as frameDigest hashes it, for the runtime to name the first part that
// differs when a navigation in place replaces the body for another frame
// (browser/frameParts.js): a JSON list of [LABEL, DIGEST], DIGEST 8 hexadecimal
// digits of SHA-256 of the part without the render's token and nonce. The
// layouts' markup splits at each marker of the render (the token): its
// part is labelled by the marker's kind or attribute name and its first
// fields ("ts$ 51004be0.1", "/ts$", "data-ts-51004be0.2 e click"); then one part per
// entry of table, labelled "table" and its first member. "" when the page
// has no frame digest.
func frameParts(doc []byte, hs *headState, table string, cuts []render.Cut, token, nonce string) string {
	sections, ok := frameSections(doc, hs, cuts)
	if !ok || token == "" {
		return ""
	}
	var frame []byte
	for _, pieces := range sections {
		frame = append(bytes.Join(append([][]byte{frame}, pieces...), nil), '\n')
	}
	var parts [][2]string
	part := func(label, text string) {
		sum := sha256.Sum256([]byte(strings.ReplaceAll(strings.ReplaceAll(text, token, ""), nonce, "")))
		parts = append(parts, [2]string{label, hex.EncodeToString(sum[:4])})
	}
	marks := strings.Split(string(frame), token)
	part("start", marks[0])
	for i, text := range marks[1:] {
		before := strings.TrimRight(marks[i], " ")
		before = before[strings.LastIndexAny(before, " <")+1:]
		head, _, _ := strings.Cut(text, "-->")
		head, _, _ = strings.Cut(head, `"`)
		fields, n := strings.Fields(head), 1 // a comment's reference
		if strings.HasSuffix(before, `="`) {
			n = 2 // an attribute's kind and name
		}
		part(strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(before, "!--"), `="`)+" "+strings.Join(fields[:min(n, len(fields))], " ")), text)
	}
	for entry := range strings.Lines(table) {
		first, _, _ := strings.Cut(strings.TrimPrefix(entry, "["), ",")
		part("table "+first, entry)
	}
	out, err := json.Marshal(parts, jsontext.EscapeForHTML(true)) // no & < > for the attribute
	if err != nil {
		return ""
	}
	return string(out)
}
