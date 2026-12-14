package ui

import (
	"strings"
	"testing"
)

// TestHeadTemplate: a template's content is skipped as a whole, as raw text
// is: nothing in it moves to the head region, and it counts toward the
// digest. ui.Head refuses a template.
func TestHeadTemplate(t *testing.T) {
	for _, tpl := range []string{
		`<template><title>In</title><meta name="description" content="in"></template>`,
		`<template><template></template><title>In</title></template>`,
		`<template><!-- </template> --><title>In</title></template>`,
		`<template><script>"</template>"</script><title>In</title></template>`,
	} {
		rec := servePageHead(headLayout("<title>Out</title>"+tpl, nil, text("")))
		body := rec.Body.String()
		if got := regionOf(t, body); got != "<title>Out</title>" || !strings.Contains(body, tpl) {
			t.Errorf("%s: region %q, body %q", tpl, got, body)
		}
	}
	if digestOf(t, doc(base+`<template><p>a</p></template>`)) == digestOf(t, doc(base+`<template><p>b</p></template>`)) {
		t.Error("the template's content does not count")
	}
	if _, err := readBlock([]byte(`<template><title>x</title></template>`), "TOKENTOKENTOKENTOKENTOKEN2"); err == nil || !strings.Contains(err.Error(), "ui.Head holds <template>, which counts toward the head digest") {
		t.Errorf("template in ui.Head: %v", err)
	}
}
