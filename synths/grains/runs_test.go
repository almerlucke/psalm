package grains

import (
	"math"
	"testing"

	"github.com/almerlucke/psalm"
)

var runCycle = []int{256, 1, 77, 13, 200, 5, 64, 128, 255, 1, 255, 77, 179, 13, 243, 5, 251, 128, 256, 153}

// renders frames of a held note in runs of the lengths (nil: whole ones)
func renderRuns(preset string, lengths []int, frames int) [][]float32 {
	psalm.Seed(1)
	p := psalm.New(nil)
	defer p.SetFrames(1 << 20) // the next test finds whole buffers
	defer p.Close()
	v := New(Presets[preset](sine(440, 3.0), 69))
	v.AddTo(p)
	p.Out(v)
	v.Note(1.0, 0.5, psalm.Message{"pitch": 69.0, "velocity": 0.8}, psalm.CtrlTick{}, v.Config())
	out := make([][]float32, 2)
	for i := 0; len(out[0]) < frames; i++ {
		n := 256
		if lengths != nil {
			n = lengths[i%len(lengths)]
		}
		p.SetFrames(n)
		p.ResetRun()
		p.Run()
		for c := range out {
			out[c] = append(out[c], v.Output(0).Channels[c]...)
		}
	}
	return out
}

// the grains sound the same in runs of all lengths as in whole buffers
func TestPresetsDoNotDependOnTheRuns(t *testing.T) {
	for name := range Presets {
		t.Run(name, func(t *testing.T) {
			whole, short := renderRuns(name, nil, 25600), renderRuns(name, runCycle, 25600)
			peak, worst, at := 0.0, 0.0, -1
			for c := range whole {
				for i := range whole[c] {
					peak = max(peak, math.Abs(float64(whole[c][i])))
					if d := math.Abs(float64(whole[c][i] - short[c][i])); d > worst {
						worst, at = d, i
					}
				}
			}
			if peak < 1e-3 {
				t.Fatalf("silent: %v", peak)
			}
			if worst > 1e-4*max(1, peak) {
				t.Errorf("differs by %.2g (peak %.2g), first at sample %d", worst, peak, at)
			}
		})
	}
}
