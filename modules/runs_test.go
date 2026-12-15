package modules_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/filters/biquad"
	"github.com/almerlucke/psalm/blocks/filters/ladder"
	"github.com/almerlucke/psalm/blocks/filters/svf"
	"github.com/almerlucke/psalm/modules/effects/convolver"
	"github.com/almerlucke/psalm/modules/effects/freeverb"
	"github.com/almerlucke/psalm/modules/effects/gain"
	"github.com/almerlucke/psalm/modules/effects/latency"
	"github.com/almerlucke/psalm/modules/effects/looper"
	"github.com/almerlucke/psalm/modules/effects/pan"
	"github.com/almerlucke/psalm/modules/filters"
	"github.com/almerlucke/psalm/modules/oscillators/blosc"
	"github.com/almerlucke/psalm/modules/oscillators/lfo"
	"github.com/almerlucke/psalm/modules/player"
	"github.com/almerlucke/sndfile"
)

// noise is a source of the same samples whatever the lengths of the runs
type noise struct {
	*psalm.Module
	n uint32
}

func newNoise() *noise {
	m := &noise{Module: psalm.NewModule(nil, []int{psalm.Stereo})}
	m.SetSelf(m)
	return m
}

func (m *noise) Synthesize() {
	for c, ch := range m.Output(0).Channels {
		for i := range ch {
			x := (m.n+uint32(i))*2654435761 + uint32(c)*40503
			x ^= x >> 15
			x *= 2246822519
			x ^= x >> 13
			ch[i] = 0.3 * (float32(x)/float32(1<<32)*2 - 1)
		}
	}
	m.n += uint32(len(m.Output(0).Channels[0]))
}

// cycle is a cycle of runs of all lengths up to the buffer size, of 2560 frames
var cycle = []int{256, 1, 77, 13, 200, 5, 64, 128, 255, 1, 255, 77, 179, 13, 243, 5, 251, 128, 256, 153}

// render renders 12 cycles of a module in runs of the lengths (nil: whole ones); change is called at
// the start of every cycle, where a run of whole buffers starts too
func render(k kind, lengths []int) (out [][]float32, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	psalm.Seed(1)
	p := psalm.New(nil)
	defer p.SetFrames(1 << 20) // the next test finds whole buffers
	defer p.Close()
	var m psalm.Modular
	p.Within(func() { m = k.make() })
	m.AddTo(p)
	if k.input {
		src := newNoise()
		src.AddTo(p)
		src.Connect(0, m, 0)
	}
	p.Out(m)
	out = make([][]float32, 2)
	for done, i := 0, 0; done < 12*2560; i++ {
		n := 256
		if lengths != nil {
			n = lengths[i%len(lengths)]
		}
		if done%2560 == 0 && k.change != nil {
			k.change(m, done/2560)
		}
		p.SetFrames(n)
		p.ResetRun()
		p.Run()
		for c := range out {
			ch := p.Output(0).Channels
			out[c] = append(out[c], ch[min(c, len(ch)-1)]...)
		}
		done += n
	}
	return out, nil
}

type kind struct {
	name   string
	input  bool
	make   func() psalm.Modular
	change func(m psalm.Modular, cycle int)
	tol    float64
}

func kinds() []kind {
	tone := func(f float64) psalm.Message { return psalm.Message{"cutoff": f} }
	ir := make([][]float64, 2)
	for c := range ir {
		ir[c] = make([]float64, 3000)
		for i := range ir[c] {
			ir[c][i] = math.Exp(-float64(i)/500) * math.Sin(float64(i*(c+3))*0.37) * 0.05
		}
	}
	return []kind{
		{name: "gain", input: true, make: func() psalm.Modular { return gain.New(0.5) },
			change: func(m psalm.Modular, c int) { m.ReceiveMessage(psalm.Message{"volume": 0.2 + 0.1*float64(c)}) }},
		{name: "pan", input: true, make: func() psalm.Modular { return pan.New(0) },
			change: func(m psalm.Modular, c int) { m.ReceiveMessage(psalm.Message{"pan": math.Sin(float64(c))}) }},
		{name: "latency", input: true, make: func() psalm.Modular { return latency.New(2, 700) }},
		{name: "freeverb", input: true, make: func() psalm.Modular { return freeverb.New(0.7, 0.5, 1, 0.3, 0.7) }},
		{name: "convolver", input: true, make: func() psalm.Modular { return convolver.New(ir, convolver.DefaultConfig()) }},
		{name: "looper", input: true, make: func() psalm.Modular { return looper.New(looper.DefaultConfig()) }},
		{name: "svf", input: true, make: func() psalm.Modular { return filters.NewSVF(svf.LowPass, 800, 0.4) },
			change: func(m psalm.Modular, c int) { m.ReceiveMessage(tone(300 + 400*float64(c))) }},
		{name: "ladder", input: true, make: func() psalm.Modular { return filters.NewLadder(ladder.LowPass24, 800, 0.4, 1) },
			change: func(m psalm.Modular, c int) { m.ReceiveMessage(tone(300 + 400*float64(c))) }},
		{name: "biquad", input: true, make: func() psalm.Modular { return filters.NewBiquad(biquad.LowPass, 800, 0.7, 0) },
			change: func(m psalm.Modular, c int) { m.ReceiveMessage(tone(300 + 400*float64(c))) }},
		{name: "formant", input: true, make: func() psalm.Modular { return filters.NewFormant(0.2, 5, 0) },
			change: func(m psalm.Modular, c int) { m.ReceiveMessage(psalm.Message{"vowel": math.Mod(0.15*float64(c), 1)}) }},
		{name: "blosc", make: func() psalm.Modular { return blosc.New(220, 0, 0.5, 0.5, 0) }},
		{name: "lfo (audio rate)", make: func() psalm.Modular { return lfo.New(false, 7, -1, 1, lfo.Sine) }},
		{name: "player", make: func() psalm.Modular {
			sf := sndfile.MustSoundFile[float32]("../assets/sounds/drums/hihat/Cymatics - Humble Crash 1.wav")
			p := player.New(player.Config{SndFile: sf, EndOffset: 1, Amp: 1, Speed: 1})
			p.NoteOn(1, psalm.Message{}, psalm.CtrlTick{}, p.Config())
			return p
		}},
	}
}

// every module sounds the same in runs of all lengths as in whole buffers
func TestModulesDoNotDependOnTheRuns(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: 44100, BufferSize: 256})
	defer psalm.PopConfig()
	for _, k := range kinds() {
		t.Run(k.name, func(t *testing.T) {
			whole, err := render(k, nil)
			if err != nil {
				t.Fatalf("whole buffers: %v", err)
			}
			short, err := render(k, cycle)
			if err != nil {
				t.Fatal(err)
			}
			worst, at, peak := 0.0, -1, 0.0
			for c := range whole {
				if len(short[c]) != len(whole[c]) {
					t.Fatalf("%d samples, not %d", len(short[c]), len(whole[c]))
				}
				for i := range whole[c] {
					peak = max(peak, math.Abs(float64(whole[c][i])))
					if d := math.Abs(float64(whole[c][i] - short[c][i])); d > worst {
						worst, at = d, i
					}
				}
			}
			if peak < 1e-3 {
				t.Errorf("silent (peak %g): the test hears nothing", peak)
			}
			tol := k.tol
			if tol == 0 {
				tol = 1e-4
			}
			if worst > tol*max(1, peak) {
				t.Errorf("differs by %.2g (of a peak of %.2g), first at sample %d", worst, peak, at)
			}
		})
	}
}

// the glide of the pan takes a buffer, in runs of any length: the same ramp as in whole buffers
func TestPanGlidesOverABuffer(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: 44100, BufferSize: 256})
	defer psalm.PopConfig()
	render := func(runs []int) [][]float32 {
		p := psalm.New(nil)
		defer p.SetFrames(1 << 20)
		defer p.Close()
		pn := pan.New(-1)
		pn.AddTo(p)
		src := newNoise()
		src.AddTo(p)
		src.Connect(0, pn, 0)
		p.Out(pn)
		pn.ReceiveMessage(psalm.Message{"pan": 1.0})
		out := make([][]float32, 2)
		for i := 0; len(out[0]) < 1024; i++ {
			p.SetFrames(runs[i%len(runs)])
			p.ResetRun()
			p.Run()
			for c := range out {
				out[c] = append(out[c], pn.Output(0).Channels[c]...)
			}
		}
		return out
	}
	want := render([]int{256})
	if math.Abs(float64(want[0][10])) < 1e-3 || want[0][300] != 0 && math.Abs(float64(want[0][300])) > 1e-6 {
		t.Fatalf("the reference does not glide and arrive: %v %v", want[0][10], want[0][300])
	}
	for _, runs := range [][]int{{64}, {1}, {77, 13, 200}, cycle} {
		got := render(runs)
		tol := 1e-5
		for c := range want {
			for i := range 1024 {
				if math.Abs(float64(got[c][i]-want[c][i])) > tol {
					t.Fatalf("runs %v: channel %d sample %d: %v against %v", runs, c, i, got[c][i], want[c][i])
				}
			}
		}
	}
}
