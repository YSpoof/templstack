package ui

import (
	"slices"

	"github.com/yspoof/templstack/ui/internal/link"
)

func init() { link.Resources = resourcesOf }

// resourcesOf returns the resources the handler of tree t serves, sorted by
// name: those the tree owns (treeSet.served), which is what
// uitest.Client.Resources lists.
func resourcesOf(t *link.Tree) []link.ResourceInfo {
	var names []string
	trees.mu.RLock()
	for it, m := range trees.items {
		if it.kind == resourceEndpoint.key && m.tree == t && trees.registered(t) {
			names = append(names, it.name)
		}
	}
	trees.mu.RUnlock()
	slices.Sort(names)
	infos := make([]link.ResourceInfo, 0, len(names))
	for _, name := range names {
		p := lookupResource(name)
		infos = append(infos, link.ResourceInfo{
			Name:   name,
			Params: p.params,
			Live:   p.live,
			Result: p.fn.Type().Out(0),
			Encode: func(args []any) (string, []byte, error) {
				values, err := convertArgs("resource "+name, p.params, args)
				if err != nil {
					return "", nil, err
				}
				set, err := encodeArgs(values)
				return resourcePath + name, append(append([]byte{'['}, set...), ']'), err
			},
		})
	}
	return infos
}
