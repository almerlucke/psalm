package wavetable

import (
	"math"
	"testing"

	"github.com/almerlucke/psalm"
)

var runCycle = []int{1, 77, 13, 200, 5, 64, 128, 255, 1, 255, 77, 179, 13, 243, 5, 251, 128, 256, 153, 256} // of 2560 frames, short runs first

// a held note, its cutoff moved after a while, in runs of the lengths (nil: whole ones)
func renderGlide(lengths []int) []float32 {
	p := psalm.New(nil)
	defer p.SetFrames(1 << 20) // the next test finds whole buffers
	defer p.Close()
	cfg := DefaultConfig()
	cfg.Filter = LowPass
	cfg.Cutoff = 6000
	v := New(cfg)
	v.AddTo(p)
	p.Out(v)
	v.NoteOn(1, psalm.Message{"pitch": 48.0}, psalm.CtrlTick{}, v.Config())
	var out []float32
	moved := false
	for i := 0; len(out) < 6000; i++ {
		n := 256
		if lengths != nil {
			n = lengths[i%len(lengths)]
		}
		if !moved && len(out) >= 2560 { // whole runs and the cycle meet here
			v.ReceiveMessage(psalm.Message{"cutoff": 300.0})
			moved = true
		}
		p.SetFrames(n)
		p.ResetRun()
		p.Run()
		out = append(out, v.Output(0).Channels[0]...)
	}
	return out
}

// the filter glides a buffer to a new cutoff in runs of any length, as it does in whole ones
func TestFilterGlideDoesNotDependOnTheRuns(t *testing.T) {
	whole, short := renderGlide(nil), renderGlide(runCycle)
	peak, worst, at := 0.0, 0.0, 0
	for i := range min(len(whole), len(short)) {
		peak = max(peak, math.Abs(float64(whole[i])))
		if d := math.Abs(float64(whole[i] - short[i])); d > worst {
			worst, at = d, i
		}
	}
	if peak < 0.01 {
		t.Fatalf("silent: %v", peak)
	}
	if worst > 2e-4*max(1, peak) {
		t.Errorf("differs by %.2g (peak %.2g), first at sample %d", worst, peak, at)
	}
}
