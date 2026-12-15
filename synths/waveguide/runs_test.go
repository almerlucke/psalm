package waveguide

import (
	"math"
	"testing"

	"github.com/almerlucke/psalm"
)

var cycle = []int{256, 1, 77, 13, 200, 5, 64, 128, 255, 1, 255, 77, 179, 13, 243, 5, 251, 128, 256, 153}

func renderBody(lengths []int, frames int) []float32 {
	p := psalm.New(nil)
	defer p.SetFrames(1 << 20) // the next test finds whole buffers
	defer p.Close()
	e := NewBodyEffect(GuitarBody, 0.8, OwnGuitarBody())
	e.AddTo(p)
	p.PatchInput(0).Connect(0, e, 0)
	p.Out(e)
	var out []float32
	for i := 0; len(out) < frames; i++ {
		n := 256
		if lengths != nil {
			n = lengths[i%len(lengths)]
		}
		p.SetFrames(n)
		for c, ch := range p.PatchInput(0).Output(0).Channels {
			for j := range ch {
				ch[j] = float32(math.Sin(float64(len(out)+j)*0.05+float64(c))) * 0.3
			}
		}
		p.ResetRun()
		p.Run()
		out = append(out, e.Output(0).Channels[0]...)
	}
	return out
}

// the body of a guitar sounds the same in runs of all lengths as in whole buffers
func TestBodyEffectDoesNotDependOnTheRuns(t *testing.T) {
	whole, short := renderBody(nil, 25600), renderBody(cycle, 25600)
	peak := 0.0
	for i := range whole {
		peak = max(peak, math.Abs(float64(whole[i])))
		if d := math.Abs(float64(whole[i] - short[i])); d > 1e-4 {
			t.Fatalf("sample %d: %v against %v", i, short[i], whole[i])
		}
	}
	if peak < 0.05 {
		t.Fatalf("silent: %v", peak)
	}
}
