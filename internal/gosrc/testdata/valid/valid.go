package valid

import "github.com/yspoof/templstack/rx"

func read(count rx.Signal[int]) int {
	return count.Get()
}
