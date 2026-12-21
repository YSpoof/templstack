// Package seedrules is a page of States, one for each rule of how a seed is
// classified (docs/urlstate.md, "The page's State across a render key").
package seedrules

import "context"

// start is a constant.
const start = 3

// current is a package-level variable.
var current = "current"

// point is a struct of constants' type.
type point struct{ X, Y int }

// origin is a package variable with a field and a method.
var origin = point{1, 2}

// Sum is a method of a package variable.
func (p point) Sum() int { return p.X + p.Y }

// draftFor is a package-level function.
func draftFor(id int) string { return "draft" }

// clamp is a package-level function with constant other arguments.
func clamp(n, low, high int) int { return min(max(n, low), high) }

// pair joins two values.
func pair(id int, q string) string { return q }

// load is a helper that is given ctx.
func load(ctx context.Context, id int) string { return "" }
