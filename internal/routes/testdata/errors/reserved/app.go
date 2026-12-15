package reserved

import "net/http"

// Handler would collide with the generated one.
func Handler() http.Handler { return nil }

var strconv = 1

type templstackState struct{}

func (templstackState) Handler() {}

func strings() {}

type path int

var url = 1

// ServiceWorker would collide with the generated one.
func ServiceWorker() {}

// Serves would collide with the generated one.
func Serves() {}

var sync = 1
