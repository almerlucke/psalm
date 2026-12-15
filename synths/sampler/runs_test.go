package sampler

import (
	"math"
	"testing"

	"github.com/almerlucke/psalm"
)

var cycle = []int{256, 1, 77, 13, 200, 5, 64, 128, 255, 1, 255, 77, 179, 13, 243, 5, 251, 128, 256, 153}

func renderRuns(lengths []int, frames int) []float32 {
	p := psalm.New(nil)
	defer p.SetFrames(1 << 20) // the next test finds whole buffers
	defer p.Close()
	r := NewRegion(NewSound(sr, sine(220, 2))).Keys(0, 127, 57)
	r.Loop = LoopContinuous
	v := New(Config{Instrument: MustInstrument(r)})
	v.AddTo(p)
	p.Out(v)
	v.NoteOn(1, psalm.Message{"pitch": 64.0}, psalm.CtrlTick{}, v.Config())
	var out []float32
	for i := 0; len(out) < frames; i++ {
		n := 256
		if lengths != nil {
			n = lengths[i%len(lengths)]
		}
		p.SetFrames(n)
		p.ResetRun()
		p.Run()
		out = append(out, v.Output(0).Channels[0]...)
	}
	return out
}

// a sample plays the same in runs of all lengths as in whole buffers
func TestVoiceDoesNotDependOnTheRuns(t *testing.T) {
	whole, short := renderRuns(nil, 25600), renderRuns(cycle, 25600)
	peak := 0.0
	for i := range whole {
		peak = max(peak, math.Abs(float64(whole[i])))
		if d := math.Abs(float64(whole[i] - short[i])); d > 1e-4 {
			t.Fatalf("sample %d: %v against %v", i, short[i], whole[i])
		}
	}
	if peak < 0.1 {
		t.Fatalf("silent: %v", peak)
	}
}
