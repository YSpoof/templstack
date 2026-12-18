// Package hostile has shapes the generator must end on: components that
// render each other, and a struct that holds itself.
package hostile

import "github.com/yspoof/templstack/ui"

// Node refers to itself.
type Node struct {
	Name     string
	Children []Node
	Parent   *Node
}

var node = ui.NewResource0("hostile.node", func(cx *ui.Cx) (Node, error) { return Node{}, nil })
