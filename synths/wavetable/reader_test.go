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

// the samples of a table, made into a table again, are the same table: it reads the same at every place (what a saved preset relies on)
func TestSamplesMakeTheSameTable(t *testing.T) {
	tb := FromFunc(5, 2048, func(pos, phase float64) float64 {
		return math.Sin(2*math.Pi*phase) + pos*math.Sin(6*math.Pi*phase)*0.5 + (1-pos)*0.3*math.Sin(2*math.Pi*phase*5)
	})
	s := tb.Samples()
	if len(s) != 5*2048 {
		t.Fatalf("%d samples, want %d", len(s), 5*2048)
	}
	back, err := NewTable(s, tb.FrameSize())
	if err != nil {
		t.Fatal(err)
	}
	worst := 0.0
	for _, pos := range []float64{0, 0.2, 0.5, 0.77, 1} {
		for _, inc := range []float64{0.001, 0.01, 0.1} {
			for k := range 64 {
				ph := float64(k) / 64
				worst = math.Max(worst, math.Abs(tb.Sample(ph, pos, inc)-back.Sample(ph, pos, inc)))
			}
		}
	}
	if worst > 1e-4 {
		t.Errorf("the table made from its samples reads %g apart", worst)
	}
}
