//go:build race

package interp_test

// raceEnabled widens timing limits: the race detector slows the interpreter several times.
const raceEnabled = true
