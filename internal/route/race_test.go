// raceEnabled is false in normal builds; race_on_test.go flips it under -race, where the detector makes code several
// times slower and timing objectives are not meaningful.

//go:build !race

package route_test

const raceEnabled = false
