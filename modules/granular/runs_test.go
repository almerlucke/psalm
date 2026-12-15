package granular_test

import (
	"math"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/modules/granular"
)

type param struct{ onset int64 }

func (p param) Onset() int64       { return p.onset }
func (p param) Duration() float64  { return 700 / 44100.0 }
func (p param) Amplitude() float64 { return 0.5 }

// a source of a rising saw per grain, and an envelope of the same, both the same in any run
type source struct{ n float32 }

func (s *source) New(_ any) *source                         { return &source{} }
func (s *source) Activate(_ int64, _ param, _ psalm.Config) { s.n = 0 }
func (s *source) Synthesize(bufs [][]float32, n int) {
	for i := range n {
		s.n++
		for _, b := range bufs {
			b[i] = float32(math.Sin(float64(s.n) * 0.05))
		}
	}
}

type envelope struct{ n, total float32 }

func (e *envelope) New(_ any) *envelope { return &envelope{} }
func (e *envelope) Activate(_ float64, d int64, _ param, _ psalm.Config) {
	e.n, e.total = 0, float32(d)
}
func (e *envelope) Synthesize(bufs [][]float32, n int) {
	for i := range n {
		e.n++
		for _, b := range bufs {
			b[i] *= 1 - e.n/e.total
		}
	}
}

// onsets every 300 samples, or a grain at the middle of every buffer
type gen struct {
	perFrame bool
}

func (g *gen) Receive(any, int)                    {}
func (g *gen) ReceiveMessage(psalm.Message)        {}
func (g *gen) NextOnset(int64, psalm.Config) param { return param{onset: 300} }
func (g *gen) NextFrame(_ int64, cfg psalm.Config, ps []param) []param {
	return append(ps[:0], param{onset: int64(cfg.BufferSize / 2)})
}
func (g *gen) Type() granular.ParameterGeneratorType {
	if g.perFrame {
		return granular.PerFrame
	}
	return granular.Onset
}

var cycle = []int{256, 1, 77, 13, 200, 5, 64, 128, 255, 1, 255, 77, 179, 13, 243, 5, 251, 128, 256, 153}

func render(t *testing.T, perFrame bool, lengths []int) []float32 {
	p := psalm.New(nil)
	defer p.SetFrames(1 << 20) // the next test finds whole buffers
	defer p.Close()
	gl := granular.New(1, &source{}, &envelope{}, 16, &gen{perFrame: perFrame})
	gl.AddTo(p)
	p.Out(gl)
	var out []float32
	for i := 0; len(out) < 5120; i++ {
		n := 256
		if lengths != nil {
			n = lengths[i%len(lengths)]
		}
		p.SetFrames(n)
		p.ResetRun()
		p.Run()
		ch := gl.Output(0).Channels[0]
		for _, v := range ch[len(ch):cap(ch)] {
			if v != 0 {
				t.Fatalf("a run of %d has sound past its end", n)
			}
		}
		out = append(out, ch...)
	}
	return out
}

// grains at onsets sound the same in runs of any length
func TestGranularDoesNotDependOnTheRuns(t *testing.T) {
	whole, short := render(t, false, nil), render(t, false, cycle)
	peak := 0.0
	for i := range whole {
		peak = max(peak, math.Abs(float64(whole[i])))
		if d := math.Abs(float64(whole[i] - short[i])); d > 1e-5 {
			t.Fatalf("sample %d: %v against %v", i, short[i], whole[i])
		}
	}
	if peak < 0.1 {
		t.Fatalf("silent: %v", peak)
	}
}

// a grain of every run is laid out in that run, however short
func TestGranularPerFrameInShortRuns(t *testing.T) {
	if peak := peakOf(render(t, true, cycle)); peak < 0.1 {
		t.Fatalf("silent: %v", peak)
	}
}

func peakOf(x []float32) float64 {
	p := 0.0
	for _, v := range x {
		p = max(p, math.Abs(float64(v)))
	}
	return p
}
