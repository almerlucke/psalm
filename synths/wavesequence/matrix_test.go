package wavesequence

import (
	"math"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/modmatrix"
	"github.com/almerlucke/psalm/synths/wavetable"
)

func rms(x []float64) float64 {
	s := 0.0
	for _, v := range x {
		s += v * v
	}
	return math.Sqrt(s / float64(max(1, len(x))))
}

// playMsg is play with more in the message of the note
func playMsg(cfg Config, msg psalm.Message, seconds float64) (l, r []float64) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: testRate, BufferSize: 256})
	defer psalm.PopConfig()
	psalm.Seed(1)
	v := New(cfg)
	v.NoteOn(1, msg, psalm.CtrlTick{}, v.Config())
	for len(l) < int(seconds*testRate) {
		v.Synthesize()
		ch := v.Output(0).Channels
		for i := range ch[0] {
			l = append(l, float64(ch[0][i]))
			if len(ch) > 1 {
				r = append(r, float64(ch[1][i]))
			}
		}
	}
	return
}

// a unison of detuned oscillators keeps the level of one, and in stereo the two sides differ
func TestUnison(t *testing.T) {
	one := plain(S(0, 0, 0, 16, 0))
	l1, _ := playMsg(one, psalm.Message{"pitch": 57.0}, 1)
	five := one
	five.Unison, five.Detune = 5, 30
	l5, _ := playMsg(five, psalm.Message{"pitch": 57.0}, 1)
	ratio := rms(l5[2000:]) / rms(l1[2000:])
	if ratio < 0.6 || ratio > 1.5 {
		t.Errorf("five unison oscillators are %.2f times the level of one", ratio)
	}
	// detuned oscillators beat: the level moves up and down, a single sine is level
	var lo, hi = math.Inf(1), 0.0
	for i := 4000; i+441 < len(l5); i += 441 {
		r := rms(l5[i : i+441])
		lo, hi = min(lo, r), max(hi, r)
	}
	if hi/lo < 1.3 {
		t.Errorf("the unison does not beat: the level runs from %.3f to %.3f", lo, hi)
	}
	st := five
	st.NumChannels = psalm.Stereo
	st.Spread = 1
	l, r := playMsg(st, psalm.Message{"pitch": 57.0}, 0.5)
	diff := 0.0
	for i := range l {
		diff += math.Abs(l[i] - r[i])
	}
	if diff/float64(len(l)) < 0.01 {
		t.Errorf("the two sides of a spread unison are alike (%.4f)", diff/float64(len(l)))
	}
	// one oscillator: both sides alike
	one.NumChannels = psalm.Stereo
	l, r = playMsg(one, psalm.Message{"pitch": 57.0}, 0.2)
	for i := range l {
		if l[i] != r[i] {
			t.Fatalf("one oscillator differs between the sides at %d", i)
		}
	}
}

// the message of a unison and of the matrix
func TestMessages(t *testing.T) {
	v := New(plain(S(0, 0, 0, 1, 0)))
	v.ReceiveMessage(psalm.Message{"unison": 99, "detune": 12.0, "mod3Src": int(modmatrix.StepNum), "mod3Dest": 7, "mod3Amount": -0.5})
	if v.cfg.Unison != MaxUnison || v.cfg.Detune != 12 {
		t.Errorf("unison %d detune %v", v.cfg.Unison, v.cfg.Detune)
	}
	if s := v.cfg.Mods[2]; s.Src != modmatrix.StepNum || s.Dest != "level" || s.Amount != -0.5 {
		t.Errorf("slot %+v", s)
	}
	v.Receive(0.4, InExt1+2)
	if v.cfg.Ext[2] != 0.4 {
		t.Errorf("ext 3 at %v", v.cfg.Ext[2])
	}
}

// a source moves a setting: the velocity opens the filter
func TestMatrixMovesCutoff(t *testing.T) {
	base := plain(S(0, 0, 0, 16, 0))
	base.Tables[0] = wavetableSaw()
	base.Filter, base.Cutoff, base.KeyTrack = true, 60, 0
	l0, _ := playMsg(base, psalm.Message{"pitch": 48.0}, 0.5)
	base.Mods[0] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "cutoff", Amount: 1}
	l1, _ := playMsg(base, psalm.Message{"pitch": 48.0}, 0.5)
	if rms(l1) < rms(l0)*3 {
		t.Errorf("cutoff mod: rms %g, without %g", rms(l1), rms(l0))
	}
}

// the number of the step as a source: the last step of two is silent when the number takes the level away
func TestStepNumberSource(t *testing.T) {
	cfg := plain(S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0)) // a beat each at 120 bpm
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.StepNum, Dest: "level", Amount: -1}
	x, _ := playMsg(cfg, psalm.Message{"pitch": 57.0}, 1)
	first, second := rms(x[int(0.1*testRate):int(0.4*testRate)]), rms(x[int(0.6*testRate):int(0.9*testRate)])
	if first < 0.5 || second > first*0.1 {
		t.Errorf("the first step at %.3f, the last at %.3f", first, second)
	}
}

// the place in the step as a source: the level falls over each step, so the end of a step is quieter than its start
func TestStepPositionSource(t *testing.T) {
	cfg := plain(S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0))
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.StepPos, Dest: "level", Amount: -1}
	x, _ := playMsg(cfg, psalm.Message{"pitch": 57.0}, 0.5)
	start, end := rms(x[int(0.02*testRate):int(0.1*testRate)]), rms(x[int(0.38*testRate):int(0.46*testRate)])
	if start < 0.5 || end > start*0.4 {
		t.Errorf("the start of the step at %.3f, the end at %.3f", start, end)
	}
}

// the rate as a destination: a value cabled in speeds the steps up (two octaves of speed: four times)
func TestRateDestination(t *testing.T) {
	steps := []Step{S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0)} // 0.5 s each at 120 bpm
	idx := func(ext float64) int {
		psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: testRate, BufferSize: 256})
		defer psalm.PopConfig()
		cfg := plain(steps...)
		cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Ext1, Dest: "rate", Amount: 1}
		v := New(cfg)
		v.Receive(ext, InExt1)
		v.NoteOn(1, psalm.Message{"pitch": 57.0}, psalm.CtrlTick{}, v.Config())
		for range 52 { // 0.3 s
			v.Synthesize()
		}
		return v.a.idx
	}
	if a, b := idx(0), idx(1); a != 0 || b != 2 {
		t.Errorf("after 0.3 s the sequence is at step %d, and at step %d with the rate cabled up (want 0 and 2)", a, b)
	}
}

// the bend moves every step: two semitones up at the full bend of the default range
func TestBend(t *testing.T) {
	cfg := plain(S(0, 0, 0, 16, 0))
	x, _ := playMsg(cfg, psalm.Message{"pitch": 57.0}, 1)
	y, _ := playMsg(cfg, psalm.Message{"pitch": 57.0, "pitchBend": 1.0}, 1)
	a, b := hz(x[2000:]), hz(y[8000:])
	if r := b / a; math.Abs(r-math.Exp2(2.0/12)) > 0.01 {
		t.Errorf("a full bend moved the pitch by %.4f, want %.4f", r, math.Exp2(2.0/12))
	}
}

// every source to every setting, with the unison and two LFOs: nothing breaks
func TestMatrixEverything(t *testing.T) {
	for src := modmatrix.FilterEnv; src < modmatrix.NumSources; src++ {
		for _, d := range Dests {
			cfg := DefaultConfig()
			cfg.Tables = []*wavetable.Table{sineTable(), cosineTable()}
			cfg.Steps = []Step{S(0, 0, 0, 1, 0.5), S(1, 0.5, 7, 1, 1), {Level: 0, Length: 1}}
			cfg.Unison, cfg.LFO1Rate, cfg.LFO2Rate = 3, 3, 4
			cfg.Mods[0] = modmatrix.Slot{Src: src, Dest: d.Key, Amount: 1}
			cfg.Mods[1] = modmatrix.Slot{Src: src, Dest: d.Key, Amount: -1}
			v := New(cfg)
			v.NoteOn(1, psalm.Message{"pitch": 36.0}, psalm.CtrlTick{}, v.Config())
			for range 80 {
				v.Synthesize()
				for _, ch := range v.Output(0).Channels {
					for _, s := range ch {
						if math.IsNaN(float64(s)) || math.IsInf(float64(s), 0) || math.Abs(float64(s)) > 20 {
							t.Fatalf("%s to %s: sample %v", modmatrix.SourceNames[src], d.Key, s)
						}
					}
				}
			}
		}
	}
}

// the place in the step is a part of the step as long as it really is (the rate cabled up shortens the step: the position still runs 0 to 1)
func TestStepPositionWithRate(t *testing.T) {
	cfg := plain(S(0, 0, 0, 8, 0), S(0, 0, 0, 8, 0)) // a second each at 120 bpm; four times the speed: a quarter
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Ext1, Dest: "rate", Amount: 1}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.StepPos, Dest: "level", Amount: -1}
	cfg.Ext[0] = 1
	x, _ := playMsg(cfg, psalm.Message{"pitch": 57.0}, 0.5) // 0.25 s a step
	// the level falls over a step: the end of the step (just before 0.25 s) is quiet, though the step is a quarter as long as written
	start, end := rms(x[int(0.03*testRate):int(0.07*testRate)]), rms(x[int(0.2*testRate):int(0.24*testRate)])
	if start < 0.4 || end > start*0.3 {
		t.Errorf("the start of the step at %.3f, the end at %.3f", start, end)
	}
}

// a rate that an LFO moves quickly does not tick: the end of a step comes sooner than the crossfade had been going to start (the rate rose in the
// step), and it is still a crossfade. At several pitches: how big a cut from the sine to the cosine is depends on where in the cycle it falls
func TestFastRateDoesNotTick(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: testRate, BufferSize: 64})
	defer psalm.PopConfig()
	for _, pitch := range []float64{45, 47, 49, 51, 53, 55, 57} {
		cfg := plain(S(0, 0, 0, 4, 0), S(1, 0, 0, 4, 0)) // sine, then cosine; 0.5 s each at the speed written, so a step ends where the end of it is moving
		cfg.Unison, cfg.LFO1Rate = 1, 400                // fast: the end of a step moves more than the crossfade is long from one sample to the next
		cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "rate", Amount: 1}
		v := New(cfg)
		v.NoteOn(1, psalm.Message{"pitch": pitch}, psalm.CtrlTick{}, v.Config())
		var x []float64
		ends := 0
		idx := 0
		for range 2000 { // 2.9 s
			v.Synthesize()
			if v.a.idx != idx {
				idx, ends = v.a.idx, ends+1
			}
			for _, s := range v.Output(0).Channels[0] {
				x = append(x, float64(s))
			}
		}
		if ends == 0 {
			t.Fatalf("pitch %v: no step ended", pitch)
		}
		biggest := 0.0
		for i := 1; i < len(x); i++ {
			biggest = max(biggest, math.Abs(x[i]-x[i-1]))
		}
		// a crossfade of a millisecond from the sine to the cosine moves up to 0.067 a sample (at 220 Hz); the same step with the crossfade cut short, 0.10 to 0.12
		if biggest > 0.085 {
			t.Errorf("pitch %v: the largest step is %.3f", pitch, biggest)
		}
	}
}

// spread and detune from a message are kept to what they mean
func TestUnisonMessagesAreKept(t *testing.T) {
	v := New(plain(S(0, 0, 0, 1, 0)))
	v.ReceiveMessage(psalm.Message{"spread": 2.0, "detune": -50.0})
	if v.cfg.Spread != 1 || v.cfg.Detune != 0 {
		t.Errorf("spread %v, detune %v", v.cfg.Spread, v.cfg.Detune)
	}
}

// a slot of the random source that comes in while a note sounds has a value at once
func TestRandomFromAMessageMidNote(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: testRate, BufferSize: 256})
	defer psalm.PopConfig()
	psalm.Seed(3)
	v := New(plain(S(0, 0, 0, 16, 0)))
	v.NoteOn(1, psalm.Message{"pitch": 57.0}, psalm.CtrlTick{}, v.Config())
	v.ReceiveMessage(psalm.Message{"mod1Src": int(modmatrix.Random), "mod1Dest": 7, "mod1Amount": 1})
	if v.random == 0 {
		t.Errorf("the random value of the note is still 0")
	}
}
