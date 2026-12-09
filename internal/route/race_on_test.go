// raceEnabled reports that the race detector is on, so timing assertions are skipped (see race_test.go).

//go:build race

package route_test

const raceEnabled = true
