package stopclasses

import "context"

func touch(n int) {}

func two() (int, int) { return 1, 2 }

func one(ctx context.Context) int { return 1 }
