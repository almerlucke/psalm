package wavesequence

import (
	"math"
	"testing"

	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/synths/wavetable"
)

const testRate = 44100.0

func sineTable() *wavetable.Table {
	return wavetable.FromFunc(1, 2048, func(_, phase float64) float64 { return math.Sin(2 * math.Pi * phase) })
}

// the same sine a quarter of a cycle on: at one pitch, a hard cut from one to the other steps
func cosineTable() *wavetable.Table {
	return wavetable.FromFunc(1, 2048, func(_, phase float64) float64 { return math.Cos(2 * math.Pi * phase) })
}

// a voice with no filter and a flat envelope, so what is heard is the sequence
func plain(steps ...Step) Config {
	cfg := DefaultConfig()
	cfg.NumChannels = psalm.Mono
	cfg.Tables = []*wavetable.Table{sineTable(), cosineTable()}
	cfg.Steps = steps
	cfg.Filter = false
	cfg.Level = 1
	cfg.AmpEnv = *adsr.NewSetting(1.0, 1.0, 1.0, 10.0, 1.0, 50.0)
	return cfg
}

// play renders a note of the pitch for a number of seconds at a tempo and returns what it sounded
func play(cfg Config, bpm, pitch, seconds float64) []float64 {
	psalm.PushConfig(psalm.Config{BPM: bpm, PPQ: 240, SampleRate: testRate, BufferSize: 256})
	defer psalm.PopConfig()
	psalm.Seed(1)
	v := New(cfg)
	v.NoteOn(1, psalm.Message{"pitch": pitch}, psalm.CtrlTick{}, v.Config())
	var out []float64
	for len(out) < int(seconds*testRate) {
		v.Synthesize()
		for _, s := range v.Output(0).Channels[0] {
			out = append(out, float64(s))
		}
	}
	return out
}

// hz is the pitch of a stretch, from its rising zero crossings
func hz(x []float64) float64 {
	n, first, last := 0, -1, -1
	for i := 1; i < len(x); i++ {
		if x[i-1] < 0 && x[i] >= 0 {
			if first < 0 {
				first = i
			}
			last = i
			n++
		}
	}
	if n < 3 {
		return 0
	}
	return float64(n-1) * testRate / float64(last-first)
}

// at 120 bpm a sixteenth is 0.125 s: the steps go at the pitch of their own, each as long as it is written, and the length follows the tempo
func TestStepsFollowTheTempo(t *testing.T) {
	cfg := plain(S(0, 0, 0, 4, 0), S(0, 0, 12, 4, 0)) // a beat at the note, a beat an octave up
	for _, tc := range []struct{ bpm, beat float64 }{{120, 0.5}, {60, 1}} {
		x := play(cfg, tc.bpm, 57, 4*tc.beat)
		w := func(from, to float64) float64 { return hz(x[int(from*testRate):int(to*testRate)]) }
		b := tc.beat
		for _, c := range []struct {
			from, to, want float64
		}{{0.1 * b, 0.9 * b, 220}, {1.1 * b, 1.9 * b, 440}, {2.1 * b, 2.9 * b, 220}, {3.1 * b, 3.9 * b, 440}} {
			if got := w(c.from, c.to); math.Abs(got-c.want) > 4 {
				t.Errorf("%g bpm, %.2f to %.2f s: %.1f Hz, want %.0f", tc.bpm, c.from, c.to, got, c.want)
			}
		}
	}
}

// the modes: a one shot holds its last step, ping pong goes there and back with the ends played once
func TestModes(t *testing.T) {
	steps := []Step{S(0, 0, 0, 4, 0), S(0, 0, 12, 4, 0), S(0, 0, 24, 4, 0)} // 220, 440, 880 Hz at the note 57
	for _, tc := range []struct {
		mode Mode
		want []float64
	}{
		{Loop, []float64{220, 440, 880, 220, 440, 880}},
		{OneShot, []float64{220, 440, 880, 880, 880, 880}},
		{PingPong, []float64{220, 440, 880, 440, 220, 440}},
	} {
		cfg := plain(steps...)
		cfg.Mode = tc.mode
		x := play(cfg, 120, 57, 3.2) // a beat is 0.5 s
		for i, want := range tc.want {
			from := (float64(i) + 0.15) * 0.5
			if got := hz(x[int(from*testRate):int((from+0.3)*testRate)]); math.Abs(got-want) > want*0.03 {
				t.Errorf("%s, step %d: %.1f Hz, want %.0f", Modes[tc.mode], i, got, want)
			}
		}
	}
}

// a level of 0 is a rest
func TestRest(t *testing.T) {
	rest := S(0, 0, 0, 4, 0)
	rest.Level = 0
	x := play(plain(S(0, 0, 0, 4, 0), rest), 120, 57, 1) // the beat of the note, then a beat of silence
	peak := func(a, b float64) (p float64) {
		for _, s := range x[int(a*testRate):int(b*testRate)] {
			p = max(p, math.Abs(s))
		}
		return
	}
	if peak(0.1, 0.4) < 0.3 || peak(0.6, 0.95) > 1e-6 {
		t.Errorf("the note: %.3g, the rest: %.3g", peak(0.1, 0.4), peak(0.6, 0.95))
	}
}

// the crossfade: two waves at one pitch, a sine and a cosine, with a hard cut the output steps at the boundary, with a fade it does not
func TestFadeRemovesTheStep(t *testing.T) {
	step := func(fade float64) float64 {
		a, b := S(0, 0, 0, 4, fade), S(1, 0, 0, 4, 0)
		x := play(plain(a, b), 120, 57, 0.9)
		worst := 0.0
		for i := int(0.3 * testRate); i < int(0.7*testRate); i++ { // around the boundary at 0.5 s
			worst = max(worst, math.Abs(x[i]-x[i-1]))
		}
		return worst
	}
	hard, soft := step(0), step(0.5)
	natural := 2 * math.Pi * 220 / testRate // the largest step of a sine of 220 Hz by itself
	// a cut is a crossfade of a millisecond: it is still a step, and a fade (half a beat here) is nothing but the wave
	if hard < natural*1.5 || soft > natural*1.1 {
		t.Errorf("the largest step between samples: %.4f with a hard cut, %.4f with a fade (the wave alone: %.4f)", hard, soft, natural)
	}
}

// a wave that crosses over to another at the same pitch keeps its phase: no jump from a restart of the phase at the boundary
func TestSamePitchKeepsThePhase(t *testing.T) {
	x := play(plain(S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0)), 120, 57, 1.2) // the same sine twice
	worst := 0.0
	for i := int(0.3 * testRate); i < int(0.8*testRate); i++ {
		worst = max(worst, math.Abs(x[i]-x[i-1]))
	}
	if worst > 2*math.Pi*220/testRate*1.05 { // a sine of 220 Hz steps by at most this
		t.Errorf("a step of %.4f across the boundary", worst)
	}
}

// the voice is stable: no NaN, no more than the level, from the first sample, and it goes quiet after the note
func TestStableAndEnds(t *testing.T) {
	cfg := plain(S(0, 0, 0, 1, 0.5), S(1, 0, 7, 1, 0.5), S(0, 0, -5, 2, 1), S(1, 0, 12, 1, 0))
	cfg.Filter, cfg.FilterEnvAmount, cfg.Cutoff, cfg.Resonance = true, 2, 3000, 0.7
	psalm.PushConfig(psalm.Config{BPM: 140, PPQ: 240, SampleRate: testRate, BufferSize: 256})
	defer psalm.PopConfig()
	v := New(cfg)
	v.Note(0.4, 1, psalm.Message{"pitch": 50.0}, psalm.CtrlTick{}, v.Config())
	peak := 0.0
	for range 400 {
		v.Synthesize()
		for _, s := range v.Output(0).Channels[0] {
			if math.IsNaN(float64(s)) || math.IsInf(float64(s), 0) {
				t.Fatalf("not a number")
			}
			peak = max(peak, math.Abs(float64(s)))
		}
	}
	if peak < 0.1 || peak > 2 {
		t.Errorf("peak %v", peak)
	}
	if v.IsActive() {
		t.Errorf("still sounding after the note")
	}
}

// a note starts the sequence again at its first step
func TestNoteRestartsTheSequence(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: testRate, BufferSize: 256})
	defer psalm.PopConfig()
	v := New(plain(S(0, 0, 0, 4, 0), S(0, 0, 12, 4, 0)))
	v.NoteOn(1, psalm.Message{"pitch": 57.0}, psalm.CtrlTick{}, v.Config())
	for range 130 { // 0.75 s: in the second step
		v.Synthesize()
	}
	if v.a.idx != 1 {
		t.Fatalf("step %d, want 1", v.a.idx)
	}
	v.NoteOn(1, psalm.Message{"pitch": 57.0}, psalm.CtrlTick{}, v.Config())
	v.Synthesize() // a voice that sounds crosses to the first step in a millisecond
	if v.a.idx != 0 || v.a.pos > 300 {
		t.Errorf("a new note is at step %d, %.0f samples in", v.a.idx, v.a.pos)
	}
}

// a note that comes to a voice that still sounds does not click: the sequence goes to its first step through a crossfade, from the wave it is on
// (at several pitches: how big a cut from the sine to the cosine is depends on where in the cycle it falls)
func TestRetriggerDoesNotClick(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: testRate, BufferSize: 64})
	defer psalm.PopConfig()
	for _, pitch := range []float64{45, 47, 49, 51, 53, 55, 57} {
		// the sine, then a rest of a second: the note comes in the rest (silence), and the first step is the sine again
		cfg := plain(S(0, 0, 0, 4, 0), Step{Length: 8})
		cfg.AmpEnv = *adsr.NewSetting(1.0, 0.01, 1.0, 10.0, 1.0, 50.0) // no attack to speak of: nothing but the sequence softens the entry
		v := New(cfg)
		v.NoteOn(1, psalm.Message{"pitch": pitch}, psalm.CtrlTick{}, v.Config())
		var x []float64
		for i := range 500 {
			if i == 400 { // 0.58 s in: the rest sounds (it started at 0.5 s)
				v.NoteOn(1, psalm.Message{"pitch": pitch}, psalm.CtrlTick{}, v.Config())
			}
			v.Synthesize()
			for _, s := range v.Output(0).Channels[0] {
				x = append(x, float64(s))
			}
		}
		if v.a.idx != 0 { // 0.14 s after the note, in a step of 0.5 s
			t.Fatalf("pitch %v: the sequence is at step %d, not the first", pitch, v.a.idx)
		}
		biggest := 0.0
		for i := 25600; i < len(x); i++ { // from the sample of the note on (the jump from the one before is the one that counts)
			biggest = max(biggest, math.Abs(x[i]-x[i-1]))
		}
		// the sine comes in over a millisecond (a crossfade out of the rest): at 220 Hz it moves 0.031 a sample at most, and the fade adds a little; a cut
		// into it is the whole value of the wave there, up to 1
		if biggest > 0.085 {
			t.Errorf("pitch %v: the largest step is %.3f", pitch, biggest)
		}
	}
}

// a step with no length lasts a sixteenth (at 120 bpm 0.125 s), not a sample
func TestNoLengthIsASixteenth(t *testing.T) {
	a := S(0, 0, 0, 0, 0)
	b := S(0, 0, 12, 0, 0)
	x := play(plain(a, b), 120, 57, 0.5)
	for _, c := range []struct{ from, to, want float64 }{{0.02, 0.12, 220}, {0.145, 0.245, 440}, {0.27, 0.37, 220}} {
		if got := hz(x[int(c.from*testRate):int(c.to*testRate)]); math.Abs(got-c.want) > 6 {
			t.Errorf("%.3f to %.3f s: %.1f Hz, want %.0f", c.from, c.to, got, c.want)
		}
	}
}

// the sequence follows a tempo that changes while it plays (the tempo of the patch, not of when the voice was made)
func TestFollowsTheTempoNow(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: testRate, BufferSize: 256})
	defer psalm.PopConfig()
	v := New(plain(S(0, 0, 0, 4, 0), S(0, 0, 12, 4, 0)))
	v.NoteOn(1, psalm.Message{"pitch": 57.0}, psalm.CtrlTick{}, v.Config())
	v.Env().SetBPM(60) // a beat is a second now
	var x []float64
	for len(x) < int(1.8*testRate) {
		v.Synthesize()
		for _, s := range v.Output(0).Channels[0] {
			x = append(x, float64(s))
		}
	}
	if a, b := hz(x[int(0.1*testRate):int(0.9*testRate)]), hz(x[int(1.1*testRate):int(1.7*testRate)]); math.Abs(a-220) > 4 || math.Abs(b-440) > 6 {
		t.Errorf("a beat at 60 bpm: %.1f Hz then %.1f Hz, want 220 then 440", a, b)
	}
}

// two positions of one wave at one pitch fade without a swell of the level (a table of two frames that are the same sine, so the two waves are
// alike: an equal power fade of them would swell by 3 dB, a linear one keeps the level)
func TestFadeOfOneWaveKeepsTheLevel(t *testing.T) {
	cfg := plain(S(0, 0, 0, 4, 1), S(0, 1, 0, 4, 0))
	cfg.Tables = []*wavetable.Table{wavetable.FromFunc(2, 2048, func(_, phase float64) float64 { return math.Sin(2 * math.Pi * phase) })}
	x := play(cfg, 120, 57, 0.5)
	peak := 0.0
	for _, s := range x[int(0.2*testRate):int(0.45*testRate)] {
		peak = max(peak, math.Abs(s))
	}
	if peak < 0.9 || peak > 1.05 {
		t.Errorf("a peak of %.3f in the fade of one wave (a sine of 1 should stay at 1; equal power would be 1.41)", peak)
	}
}

// a config made by hand has its own copy of the steps, and no more than MaxSteps
func TestConfigStepsAreCopiedAndLimited(t *testing.T) {
	cfg := plain()
	for range MaxSteps + 8 {
		cfg.Steps = append(cfg.Steps, S(0, 0, 0, 1, 0))
	}
	v := New(cfg)
	if len(v.cfg.Steps) != MaxSteps {
		t.Errorf("%d steps, want %d", len(v.cfg.Steps), MaxSteps)
	}
	cfg.Steps[0].Semitones = 7
	if v.cfg.Steps[0].Semitones != 0 {
		t.Errorf("the voice shares the steps of the caller")
	}
}

// the tempo rises a lot in the middle of a long step: one step goes by, the rest are not eaten a sample each
func TestTempoRiseDoesNotSkipSteps(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 40, PPQ: 240, SampleRate: testRate, BufferSize: 256})
	defer psalm.PopConfig()
	v := New(plain(S(0, 0, 0, 16, 0), S(0, 0, 0, 16, 0), S(0, 0, 0, 16, 0), S(0, 0, 0, 16, 0)))
	v.NoteOn(1, psalm.Message{"pitch": 57.0}, psalm.CtrlTick{}, v.Config())
	for range 400 { // 2.3 s in a step of 6 s
		v.Synthesize()
	}
	if v.a.idx != 0 {
		t.Fatalf("step %d before the rise", v.a.idx)
	}
	v.Env().SetBPM(400) // a step is 0.6 s now, and the voice is 2.3 s into the first
	v.Synthesize()
	if v.a.idx != 1 {
		t.Errorf("step %d after a buffer at the new tempo, want 1", v.a.idx)
	}
}

func wavetableSaw() *wavetable.Table {
	return wavetable.FromFunc(1, 2048, func(_, phase float64) float64 { return 2*phase - 1 })
}

// a note that comes to a voice in the middle of a crossfade (steps that always fade) does not click either
func TestRetriggerInACrossfade(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: testRate, BufferSize: 64})
	defer psalm.PopConfig()
	for _, pitch := range []float64{45, 49, 53, 57} {
		a, b, c := S(0, 0, 0, 4, 1), S(1, 0, 0, 4, 1), S(0, 0, 0, 4, 1)
		cfg := plain(a, b, c)
		cfg.AmpEnv = *adsr.NewSetting(1.0, 0.01, 1.0, 10.0, 1.0, 50.0)
		v := New(cfg)
		v.NoteOn(1, psalm.Message{"pitch": pitch}, psalm.CtrlTick{}, v.Config())
		var x []float64
		for i := range 400 {
			if i == 300 {
				v.NoteOn(1, psalm.Message{"pitch": pitch}, psalm.CtrlTick{}, v.Config())
			}
			v.Synthesize()
			for _, s := range v.Output(0).Channels[0] {
				x = append(x, float64(s))
			}
		}
		biggest := 0.0
		for i := 19200; i < len(x); i++ {
			biggest = max(biggest, math.Abs(x[i]-x[i-1]))
		}
		if biggest > 0.085 {
			t.Errorf("pitch %v: the largest step is %.3f", pitch, biggest)
		}
	}
}

// fewer steps that play than the sequence is at: it goes back to the first step
func TestCountBelowTheStep(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: testRate, BufferSize: 64})
	defer psalm.PopConfig()
	st := make([]Step, 8)
	for i := range st {
		st[i] = S(0, 0, 0, 4, 0)
	}
	v := New(plain(st...))
	v.NoteOn(1, psalm.Message{"pitch": 57.0}, psalm.CtrlTick{}, v.Config())
	for range 1300 { // 1.9 s, in steps of 0.5 s
		v.Synthesize()
	}
	if v.a.idx < 3 {
		t.Fatalf("at step %d", v.a.idx)
	}
	v.ReceiveMessage(psalm.Message{"stepCount": 2})
	if v.a.idx > 1 {
		t.Errorf("step %d with two that play", v.a.idx)
	}
	for range 4 { // a millisecond's crossfade, and the sequence is at the first step
		v.Synthesize()
	}
	if v.a.idx != 0 {
		t.Errorf("step %d, want the first", v.a.idx)
	}
}

// a one shot that holds its last step: a new note crosses to the first step, and the crossfade is not cancelled
func TestRetriggerOnAHeldLastStep(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: testRate, BufferSize: 64})
	defer psalm.PopConfig()
	cfg := plain(S(0, 0, 0, 4, 0), S(1, 0, 0, 4, 0))
	cfg.Mode = OneShot
	cfg.AmpEnv = *adsr.NewSetting(1.0, 0.01, 1.0, 10.0, 1.0, 50.0)
	v := New(cfg)
	v.NoteOn(1, psalm.Message{"pitch": 57.0}, psalm.CtrlTick{}, v.Config())
	var x []float64
	for i := range 800 { // 1.16 s: the second step is held from 0.5 s on
		if i == 700 {
			v.NoteOn(1, psalm.Message{"pitch": 57.0}, psalm.CtrlTick{}, v.Config())
		}
		v.Synthesize()
		for _, s := range v.Output(0).Channels[0] {
			x = append(x, float64(s))
		}
	}
	if v.a.idx != 0 {
		t.Errorf("at step %d, want the first", v.a.idx)
	}
	biggest := 0.0
	for i := 44800; i < len(x); i++ {
		biggest = max(biggest, math.Abs(x[i]-x[i-1]))
	}
	if biggest > 0.085 {
		t.Errorf("the largest step is %.3f", biggest)
	}
}
