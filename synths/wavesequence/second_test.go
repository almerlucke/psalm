package wavesequence

import (
	"math"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// without a second sequence, or with it at level 0, it is not heard and does not run
func TestSecondSequenceOffIsNotHeard(t *testing.T) {
	cfg := plain(S(0, 0, 0, 16, 0))
	cfg.StepsB = []Step{S(0, 0, 12, 16, 0)}
	alone, _ := playMsg(plain(S(0, 0, 0, 16, 0)), psalm.Message{"pitch": 57.0}, 0.5)
	cfg.LevelB = 0
	zero, _ := playMsg(cfg, psalm.Message{"pitch": 57.0}, 0.5)
	for i := range alone {
		if alone[i] != zero[i] {
			t.Fatalf("a second sequence at level 0 changed the sound at %d", i)
		}
	}
}

// the second sequence is heard at its own pitch: with the first at rest, what sounds is an octave up (220 Hz to 440)
func TestSecondSequenceSounds(t *testing.T) {
	cfg := plain(Step{Level: 0, Length: 16}) // a rest
	cfg.StepsB = []Step{S(0, 0, 12, 16, 0)}
	cfg.LevelB = 1
	x, _ := playMsg(cfg, psalm.Message{"pitch": 57.0}, 1)
	if h := hz(x[4000:]); math.Abs(h-440) > 5 {
		t.Errorf("the second sequence sounds at %.1f Hz, want 440", h)
	}
	if r := rms(x[4000:]); r < 0.6 {
		t.Errorf("rms %.3f", r)
	}
	cfg.LevelB = 0.5
	y, _ := playMsg(cfg, psalm.Message{"pitch": 57.0}, 1)
	if q := rms(y[4000:]) / rms(x[4000:]); math.Abs(q-0.5) > 0.03 {
		t.Errorf("at half the level, %.3f of the level", q)
	}
}

// two sequences of different lengths run at their own pace (2 steps and 3 steps of a beat at 120 bpm) and a rate for the second changes only it
func TestSequencesRunApart(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: testRate, BufferSize: 256})
	defer psalm.PopConfig()
	run := func(rateB float64) (a, b int) {
		cfg := plain(S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0))
		cfg.StepsB = []Step{S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0)}
		cfg.LevelB, cfg.RateB = 0.5, rateB
		v := New(cfg)
		v.NoteOn(1, psalm.Message{"pitch": 57.0}, psalm.CtrlTick{}, v.Config())
		for range 107 { // 0.62 s
			v.Synthesize()
		}
		return v.a.idx, v.b.idx
	}
	if a, b := run(1); a != 1 || b != 1 {
		t.Errorf("after 0.62 s: first at step %d, second at step %d, want 1 and 1", a, b)
	}
	// 1.37 s: the first has gone through 2 beats and a bit (step 0 of 2 after the third beat is its step 0 -> idx 0), the second 2 beats: step 2
	psalm.PopConfig()
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: testRate, BufferSize: 256})
	cfg := plain(S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0))
	cfg.StepsB = []Step{S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0)}
	cfg.LevelB = 0.5
	v := New(cfg)
	v.NoteOn(1, psalm.Message{"pitch": 57.0}, psalm.CtrlTick{}, v.Config())
	for range 236 { // 1.37 s
		v.Synthesize()
	}
	if v.a.idx != 0 || v.b.idx != 2 {
		t.Errorf("after 1.37 s: first at step %d (want 0), second at step %d (want 2)", v.a.idx, v.b.idx)
	}
	// the second twice as fast: 0.62 s is 2.5 of its beats-of-two... a step lasts 0.25 s, so it is at step 2 of 3 (0.62/0.25 = 2.48)
	if a, b := run(2); a != 1 || b != 2 {
		t.Errorf("with the second at twice the speed: first at step %d (want 1), second at step %d (want 2)", a, b)
	}
}

// the matrix moves the level and the rate of the second sequence, and a note starts both again
func TestSecondSequenceMatrix(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: testRate, BufferSize: 256})
	defer psalm.PopConfig()
	cfg := plain(Step{Level: 0, Length: 16}) // a rest
	cfg.StepsB = []Step{S(0, 0, 0, 16, 0)}
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Ext1, Dest: "levelB", Amount: 1}
	cfg.Ext[0] = 1
	x, _ := playMsg(cfg, psalm.Message{"pitch": 57.0}, 0.5)
	if rms(x[8000:]) < 0.6 {
		t.Errorf("the level of the second sequence cabled to full: rms %.3f", rms(x[8000:]))
	}
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Ext1, Dest: "rateB", Amount: 1}
	cfg.StepsB = []Step{S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0)}
	cfg.LevelB = 1
	v := New(cfg)
	v.NoteOn(1, psalm.Message{"pitch": 57.0}, psalm.CtrlTick{}, v.Config())
	for range 52 { // 0.3 s; the steps are 0.5 s, and 0.125 s at four times the speed
		v.Synthesize()
	}
	if v.b.idx != 2 {
		t.Errorf("the second sequence at step %d with its rate cabled up, want 2", v.b.idx)
	}
	v.NoteOn(1, psalm.Message{"pitch": 57.0}, psalm.CtrlTick{}, v.Config())
	v.Synthesize() // both go to their first step in a millisecond
	if v.a.idx != 0 || v.b.idx != 0 || v.b.pos > 2000 {
		t.Errorf("a new note: first at %d, second at %d (%.0f samples in)", v.a.idx, v.b.idx, v.b.pos)
	}
}

// messages and copies
func TestSecondSequenceMessages(t *testing.T) {
	cfg := plain(S(0, 0, 0, 1, 0))
	cfg.StepsB = []Step{S(0, 0, 3, 1, 0)}
	v := New(cfg)
	cfg.StepsB[0].Semitones = 9
	if v.cfg.StepsB[0].Semitones != 3 {
		t.Errorf("the voice shares the steps of the caller")
	}
	v.ReceiveMessage(psalm.Message{"stepsB": []Step{S(0, 0, 5, 1, 0), S(0, 0, 7, 1, 0)}, "modeB": int(PingPong), "rateB": 1.5, "levelB": 3.0})
	if len(v.cfg.StepsB) != 2 || v.cfg.ModeB != PingPong || v.cfg.RateB != 1.5 || v.cfg.LevelB != 1 {
		t.Errorf("config %+v", v.cfg)
	}
	v.ReceiveMessage(psalm.Message{"stepsB": []Step{}})
	if len(v.cfg.StepsB) != 0 {
		t.Errorf("the second sequence is not off with no steps")
	}
}

// the mode changes to a one shot while the crossfade out of the last step runs: no panic, and the last step is held
func TestModeChangeInTheLastCrossfade(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: testRate, BufferSize: 64})
	defer psalm.PopConfig()
	for _, second := range []bool{false, true} {
		cfg := plain(S(0, 0, 0, 1, 1), S(1, 0, 0, 1, 1)) // a sixteenth each (0.125 s), crossfading the whole step
		if second {
			cfg.StepsB, cfg.LevelB = cfg.Steps, 0.5
		}
		v := New(cfg)
		v.NoteOn(1, psalm.Message{"pitch": 57.0}, psalm.CtrlTick{}, v.Config())
		// into the crossfade out of the last step (0.125 to 0.25 s), then the one shot
		for range 138 { // 0.2 s
			v.Synthesize()
		}
		if v.a.idx != 1 || !v.a.fading {
			t.Fatalf("not in the crossfade of the last step: step %d, fading %v", v.a.idx, v.a.fading)
		}
		v.ReceiveMessage(psalm.Message{"mode": int(OneShot), "modeB": int(OneShot)})
		for range 200 {
			v.Synthesize()
			for _, s := range v.Output(0).Channels[0] {
				if math.IsNaN(float64(s)) || math.Abs(float64(s)) > 2 {
					t.Fatalf("sample %v", s)
				}
			}
		}
		if v.a.idx != 1 {
			t.Errorf("the one shot is at step %d, want 1 (held)", v.a.idx)
		}
	}
}

// the motion of the step is a source of the matrix: it moves the level, and glides from step to step over the crossfade
func TestMotionLane(t *testing.T) {
	a, b := S(0, 0, 0, 4, 0.5), S(0, 0, 0, 4, 0.5) // a beat each, half of it a crossfade
	a.Motion, b.Motion = 0, 1
	cfg := plain(a, b)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Motion, Dest: "level", Amount: -1}
	x, _ := playMsg(cfg, psalm.Message{"pitch": 56.7}, 1)
	first, second := rms(x[int(0.05*testRate):int(0.2*testRate)]), rms(x[int(0.55*testRate):int(0.7*testRate)])
	if first < 0.5 || second > 0.1 {
		t.Errorf("the first step at %.3f (want full), the second at %.3f (want silent)", first, second)
	}
	// the glide: over the crossfade (0.25 to 0.5 s) the motion goes from 0 to 1, so the level falls steadily and the sound has no step
	biggest := 0.0
	for i := int(0.1 * testRate); i < int(0.9*testRate); i++ {
		biggest = max(biggest, math.Abs(x[i]-x[i-1]))
	}
	if biggest > 0.05 {
		t.Errorf("the largest step is %.3f", biggest)
	}
	// with nothing set in the lane, the source is 0 and does nothing
	cfg2 := plain(S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0))
	cfg2.Mods[0] = modmatrix.Slot{Src: modmatrix.Motion, Dest: "level", Amount: -1}
	y, _ := playMsg(cfg2, psalm.Message{"pitch": 57.0}, 1)
	if rms(y[2000:]) < 0.6 {
		t.Errorf("a lane of zeros moved the level: rms %.3f", rms(y[2000:]))
	}
}

// a ping pong of one step plays it again and again, as a loop of one does
func TestPingPongOfOneStep(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: testRate, BufferSize: 256})
	defer psalm.PopConfig()
	cfg := plain(S(0, 0, 0, 4, 0))
	cfg.Mode = PingPong
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.StepPos, Dest: "level", Amount: -1}
	x, _ := playMsg(cfg, psalm.Message{"pitch": 56.7}, 1.5) // 0.5 s a step
	// the level falls over each step and comes back at the next: the start of the 2nd and 3rd steps are loud again
	for _, at := range []float64{0.55, 1.05} {
		if r := rms(x[int(at*testRate):int((at+0.05)*testRate)]); r < 0.5 {
			t.Errorf("at %.2f s (the start of a step) rms %.3f: the step did not play again", at, r)
		}
	}
}

// the second sequence goes on while the matrix has it silent, so it comes back where it would be
func TestSecondSequenceKeepsItsPlace(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: testRate, BufferSize: 256})
	defer psalm.PopConfig()
	cfg := plain(S(0, 0, 0, 4, 0))
	cfg.StepsB = []Step{S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0)}
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Ext1, Dest: "levelB", Amount: 1} // the level of the second: 0 now
	v := New(cfg)
	v.NoteOn(1, psalm.Message{"pitch": 57.0}, psalm.CtrlTick{}, v.Config())
	for range 236 { // 1.37 s: two beats and a bit
		v.Synthesize()
	}
	if v.b.idx != 2 {
		t.Errorf("the silent second sequence is at step %d, want 2", v.b.idx)
	}
}

// a second sequence that comes in while a note sounds starts at its first step, and a new note leaves nothing of the old motion
func TestSecondSequenceComesIn(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: testRate, BufferSize: 256})
	defer psalm.PopConfig()
	cfg := plain(S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0))
	v := New(cfg)
	v.NoteOn(1, psalm.Message{"pitch": 57.0}, psalm.CtrlTick{}, v.Config())
	for range 30 {
		v.Synthesize()
	}
	v.b.pos, v.b.fading, v.b.motion = 5000, true, 0.9 // what a sequence that ran before would have been left at
	v.ReceiveMessage(psalm.Message{"stepsB": []Step{S(0, 0, 0, 4, 0), S(0, 0, 0, 4, 0)}, "levelB": 0.5})
	if v.b.pos != 0 || v.b.fading || v.b.idx != 0 {
		t.Errorf("the second sequence comes in at step %d, %.0f samples, fading %v", v.b.idx, v.b.pos, v.b.fading)
	}
	// a note that comes to a voice that does not sound starts from the first step: its speed, and the motion of that step
	first := S(0, 0, 0, 4, 0)
	first.Motion = 0.6
	w := New(plain(first, S(0, 0, 0, 4, 0)))
	w.a.motion, w.a.speed = 0.8, 3
	w.NoteOn(1, psalm.Message{"pitch": 57.0}, psalm.CtrlTick{}, w.Config())
	if w.a.motion != 0.6 || w.a.speed != 1 {
		t.Errorf("a new note: motion %.2f (want 0.60, that of the first step) and speed %.2f", w.a.motion, w.a.speed)
	}
}

// a field of a step of an empty second sequence makes the steps up to it, and only the first plays (the count says so): the others wait for the count
func TestFieldOfAnEmptySecondSequence(t *testing.T) {
	psalm.PushConfig(psalm.Config{BPM: 120, PPQ: 240, SampleRate: testRate, BufferSize: 64})
	defer psalm.PopConfig()
	v := New(plain(S(0, 0, 0, 4, 0)))
	v.ReceiveMessage(psalm.Message{"stepB3Level": 0.5})
	if n := len(playing(v.cfg.StepsB, v.cfg.CountB)); n != 1 {
		t.Errorf("%d steps of the second sequence play, want 1 (the count %d of %d)", n, v.cfg.CountB, len(v.cfg.StepsB))
	}
	v.ReceiveMessage(psalm.Message{"stepCountB": 3})
	if n := len(playing(v.cfg.StepsB, v.cfg.CountB)); n != 3 {
		t.Errorf("%d steps play after the count of 3", n)
	}
}
