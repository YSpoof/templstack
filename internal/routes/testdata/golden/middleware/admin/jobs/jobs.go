// Package jobs has no marked function. Its code may create procedures and
// shards, so the handler registers its chain and imports it.
package jobs

// Queue stands in for what a procedure would hold.
var Queue []string
