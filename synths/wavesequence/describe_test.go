package wavesequence

import (
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/modmatrix"
	"github.com/almerlucke/psalm/params"
	"github.com/almerlucke/psalm/params/paramstest"
)

func described() Config {
	cfg := plain(S(0, 0, 0, 4, 0.5), S(1, 0.5, 7, 2, 0))
	cfg.TableNames = []string{"sine", "cosine"}
	cfg.StepsB = []Step{S(1, 0, 12, 4, 0)}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Motion, Dest: "cutoff", Amount: -0.4}
	return cfg
}

// every setting that is described is a message the voice takes, and the value lands where the description says
func TestDescribeRoundTrip(t *testing.T) {
	v := New(described())
	set := Describe(v.cfg)
	for _, k := range []string{"mode", "stepCount", "step1Level", "step16Motion", "stepB8Fade", "levelB", "rateB", "unison", "mod3Src", "ext4", "cutoff"} {
		if _, ok := set.Find(k); !ok {
			t.Errorf("%s not described", k)
		}
	}
	if p, _ := set.Find("mod3Src"); p.Options[int(p.Value)] != "motion" {
		t.Errorf("mod3Src at %v", p.Value)
	}
	if p, _ := set.Find("step2Table"); p.Options[0] != "sine" || p.Options[1] != "cosine" || p.Value != 1 {
		t.Errorf("step2Table %v at %v", p.Options, p.Value)
	}
	if p, _ := set.Find("stepCount"); p.Value != 2 {
		t.Errorf("stepCount %v, want 2", p.Value)
	}
	paramstest.Check(t, func() params.Set { return Describe(v.cfg) }, func(m psalm.Message) { v.ReceiveMessage(m) })
}

// the steps that come in by a field are new steps that do not play until the count says so, and a count that is less keeps what the others were set to
func TestStepCountAndNewSteps(t *testing.T) {
	v := New(plain(S(0, 0, 0, 4, 0), S(0, 0, 3, 4, 0)))
	v.ReceiveMessage(psalm.Message{"step5Semitones": 9.0, "step5Level": 0.5})
	if len(v.cfg.Steps) != 5 || len(playing(v.cfg.Steps, v.cfg.Count)) != 2 {
		t.Fatalf("%d steps, %d playing: a field of a new step must not make it play", len(v.cfg.Steps), len(playing(v.cfg.Steps, v.cfg.Count)))
	}
	if s := v.cfg.Steps[4]; s.Semitones != 9 || s.Level != 0.5 || s.Length != 1 || s.Table != 0 {
		t.Errorf("the new step %+v", s)
	}
	v.ReceiveMessage(psalm.Message{"stepCount": 5})
	if len(playing(v.cfg.Steps, v.cfg.Count)) != 5 {
		t.Errorf("a count of 5 plays %d", len(playing(v.cfg.Steps, v.cfg.Count)))
	}
	v.ReceiveMessage(psalm.Message{"stepCount": 3})
	if len(playing(v.cfg.Steps, v.cfg.Count)) != 3 || v.cfg.Steps[4].Semitones != 9 {
		t.Errorf("a count of 3: %d playing, the fifth step %+v", len(playing(v.cfg.Steps, v.cfg.Count)), v.cfg.Steps[4])
	}
	// a count and a field of the steps in the one message, whichever order the map gives
	for range 20 {
		w := New(plain(S(0, 0, 0, 4, 0)))
		w.ReceiveMessage(psalm.Message{"stepCount": 3, "step3Semitones": 5.0, "step2Length": 2.0})
		if len(playing(w.cfg.Steps, w.cfg.Count)) != 3 || w.cfg.Steps[2].Semitones != 5 || w.cfg.Steps[1].Length != 2 {
			t.Fatalf("%d playing, steps %+v", len(playing(w.cfg.Steps, w.cfg.Count)), w.cfg.Steps)
		}
	}
	// a list of steps given whole plays whole
	v.ReceiveMessage(psalm.Message{"steps": []Step{S(0, 0, 0, 1, 0), S(0, 0, 0, 1, 0), S(0, 0, 0, 1, 0), S(0, 0, 0, 1, 0)}})
	if len(playing(v.cfg.Steps, v.cfg.Count)) != 4 {
		t.Errorf("%d playing after steps", len(playing(v.cfg.Steps, v.cfg.Count)))
	}
}

// the steps that play are the ones the count says: a count of 1 of 2 steps holds the first
func TestOnlyTheCountedStepsPlay(t *testing.T) {
	cfg := plain(S(0, 0, 0, 4, 0), S(0, 0, 12, 4, 0)) // a beat at the note, a beat an octave up
	cfg.Count = 1
	x, _ := playMsg(cfg, psalm.Message{"pitch": 57.0}, 1.2)
	if h := hz(x[int(0.6*testRate):int(1.1*testRate)]); h < 215 || h > 225 {
		t.Errorf("a count of 1 sounds %.1f Hz in the second beat, want 220", h)
	}
}

// every preset can be edited as it is: an editor shows 16 steps of the first sequence and 8 of the second, a preset with more would lose its last steps
// the first time the count is touched; and every setting of it is a message it takes
func TestPresetsFitTheEditor(t *testing.T) {
	for n, f := range Presets {
		cfg := f()
		if len(cfg.Steps) > EditSteps || len(cfg.StepsB) > EditStepsB {
			t.Errorf("%s has %d and %d steps: the editor has %d and %d", n, len(cfg.Steps), len(cfg.StepsB), EditSteps, EditStepsB)
		}
		for _, st := range append(append([]Step{}, cfg.Steps...), cfg.StepsB...) { // the editor's range of a length: a preset must not be moved by showing it
			if l := orOneF(st.Length); l < 0.05 || l > 64 {
				t.Errorf("%s has a step of %.3f sixteenths: the editor's range is 0.05 to 64", n, l)
			}
		}
		if len(cfg.TableNames) != len(cfg.Tables) || len(cfg.Tables) < 1 {
			t.Errorf("%s: %d tables, %d names", n, len(cfg.Tables), len(cfg.TableNames))
		}
		v := New(cfg)
		t.Run(n, func(t *testing.T) {
			paramstest.Check(t, func() params.Set { return Describe(v.cfg) }, func(m psalm.Message) { v.ReceiveMessage(m) })
		})
	}
}

// the presets that keep their hard steps are presets
func TestCrispNamesArePresets(t *testing.T) {
	for n := range crisp {
		if _, ok := Presets[n]; !ok {
			t.Errorf("%q is in crisp and is not a preset", n)
		}
	}
}
