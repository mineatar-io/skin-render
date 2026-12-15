//go:build !race

package skin_test

const (
	// raceEnabled is whether the tests run with the race detector, which makes sync.Pool drop pooled objects at random
	raceEnabled bool = false
)
