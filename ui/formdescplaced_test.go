package ui

import (
	"strings"
	"testing"
)

// A page's table lists the descriptor of a form its view reaches (member
// d) only when the form is placed for the render's request: a form behind
// middleware the page's request did not run is not described on the first
// load either, as the server refuses to write it and a view navigation and
// an ssr=false document refuse it. Its sensitive field names, upload limit
// and what it refreshes stay behind its middleware.
func TestPageCarriesNoDescriptorOfAnUnplacedForm(t *testing.T) {
	vh := viewNavHandler(t, nil)
	withViewForms(t, viewIndex, formRenderSecret, formRenderPlain)
	withFormChain(t, "uiFormRender.secret")
	body := getPage(vh, "/posts/3", nil).Body.String()
	if strings.Contains(body, `["uiFormRender.secret",`) {
		t.Errorf("the table describes a form behind middleware that did not run for the request:\n%s", body[strings.Index(body, `"d":`):])
	}
	if !strings.Contains(body, `["uiFormRender.plain",`) {
		t.Errorf("the placed form's descriptor is missing:\n%s", body)
	}
}
