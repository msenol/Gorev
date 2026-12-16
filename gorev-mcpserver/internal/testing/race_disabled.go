//go:build !race

package testing

// RaceDetectorEnabled reports whether the test binary was built with the race
// detector (-race), which slows the instrumented code down many times over.
const RaceDetectorEnabled = false
