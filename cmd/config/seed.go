package config

import "math/rand/v2"

// RandomSeed chooses a nonzero seed in the same range as the CLI. If except
// is in that range, it is skipped with a single random draw.
func RandomSeed(except int64) int64 {
	const maxSeed = 1_000_000
	if except < 1 || except > maxSeed {
		return rand.Int64N(maxSeed) + 1
	}
	seed := rand.Int64N(maxSeed-1) + 1
	if seed >= except {
		seed++
	}
	return seed
}
