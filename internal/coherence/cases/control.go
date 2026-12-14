package cases

import "github.com/yspoof/templstack/rx"

// Control covers if, the three forms of for, break, continue, return and
// nested blocks.
var Control = map[string]any{
	// Ends after a few iterations even for the largest n, so it stays fast.
	"controlLoopEarlyExit": func(n int) int {
		sum := 0
		for i := 0; i < n; i++ {
			if i%2 == 1 {
				continue
			}
			if sum > 100 {
				break
			}
			sum += i
		}
		return sum
	},
	// A closure made inside the loop is returned from it and called by the
	// harness after the function has returned.
	"controlLoopVariable": func(out rx.Signal[int]) func() {
		for i := 0; i < 3; i++ {
			if i == 2 {
				return func() { out.Set(i) }
			}
		}
		return func() {}
	},
	// Initializer and post statement assign an existing variable, so the loop
	// shares i with the code after it.
	"controlForAssignClauses": func(n int) int {
		i := -1
		total := 0
		for i = 0; i < n && i < 5; i = i + 2 {
			read := func() int { return i * 10 }
			total += read()
		}
		return total + i
	},
	"controlIfElseChain": func(a int) string {
		if r := a % 3; r == 0 {
			return "zero"
		} else if r == 1 {
			return "one"
		} else {
			return "other"
		}
	},
	"controlForCondition": func(n int) int {
		i := 0
		for i < n && i < 10 {
			i++
		}
		return i
	},
	"controlForEver": func(n int) int {
		i := 0
		for {
			i++
			if i >= n || i > 5 {
				break
			}
		}
		return i
	},
	"controlNestedLoops": func(n int) int {
		count := 0
		for i := 0; i < 4; i++ {
			for j := 0; j < 4; j++ {
				if j > i {
					break
				}
				if j == n {
					continue
				}
				count++
			}
		}
		return count
	},
	"controlReturnInLoop": func(n int) int {
		for i := 0; i < 10; i++ {
			if i*i >= n {
				return i
			}
		}
		return -1
	},
	"controlEarlyReturn": func(s rx.Signal[int]) {
		if s.Get() > 0 {
			return
		}
		s.Set(1)
	},
	"controlNestedBlocks": func(a int) int {
		x := a
		{
			y := x * 2
			{
				x = y + 1
			}
		}
		return x
	},
}
