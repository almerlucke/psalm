package wavetable

import (
	"math"
	"testing"
)

// a reader reads what Sample reads, at any phase, position and pitch
func TestReaderMatchesSample(t *testing.T) {
	tb := FromFunc(8, 2048, func(position, phase float64) float64 {
		return math.Sin(2*math.Pi*phase) + position*math.Sin(2*math.Pi*3*phase)
	})
	for _, pos := range []float64{0, 0.13, 0.5, 0.97, 1} {
		for _, inc := range []float64{0.001, 0.02, 0.2} {
			r := tb.Reader(pos, inc)
			for ph := 0.0; ph < 1; ph += 0.0137 {
				if got, want := r.Read(ph), tb.Sample(ph, pos, inc); got != want {
					t.Fatalf("position %v, inc %v, phase %v: %v, want %v", pos, inc, ph, got, want)
				}
			}
		}
	}
}
