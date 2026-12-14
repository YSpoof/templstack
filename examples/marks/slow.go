package main

import (
	"time"

	"github.com/a-h/templ"
)

// slowRender is how long /slow takes to answer.
const slowRender = time.Second

// Slow is the page for /slow, which takes slowRender to render, as a page
// waiting for a slow service would.
//
//templstack:page
func Slow() templ.Component {
	time.Sleep(slowRender)
	return slowPage()
}
