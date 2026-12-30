package subtractive

import (
	"testing"

	"github.com/almerlucke/psalm"
)

// highEnergy is the energy of the second difference of the first frames of what a voice plays after a note: what is left of the top
func highEnergy(v *Voice, runs int) float64 {
	var out []float64
	for range runs {
		v.Synthesize()
		for _, s := range v.Output(0).Channels[0] {
			out = append(out, float64(s))
		}
	}
	e := 0.0
	for i := 2; i < len(out); i++ {
		d := out[i] - 2*out[i-1] + out[i-2]
		e += d * d
	}
	return e
}

// a new note starts at the cutoff it was given, not gliding to it from where the voice last had it: a setting that arrives (from a mod
// cable, a lane, an LFO) in the run before a note, a fast fall from open to closed, must be there when the note sounds
func TestNewNoteStartsAtTheCutoffItIsGiven(t *testing.T) {
	cfg := DefaultConfig()
	cfg.Cutoff, cfg.Resonance = 200, 0.1
	tickOf := func(prep func(v *Voice)) float64 {
		psalm.Seed(1)
		psalm.SetCurrentEnv(psalm.NewEnv(psalm.CurrentStackConfig()))
		v := New(cfg)
		prep(v)
		v.NoteOn(0.8, psalm.Message{"pitch": 48.0}, psalm.CtrlTick{}, v.Config())
		return highEnergy(v, 2)
	}
	ref := tickOf(func(v *Voice) {})
	if ref <= 0 {
		t.Fatalf("the reference is silent")
	}
	// a voice that played with the filter wide open and is done, then the cutoff falls right before the next note
	ended := func(v *Voice) {
		v.Note(0.05, 0.8, psalm.Message{"pitch": 48.0, "cutoff": 12000.0}, psalm.CtrlTick{}, v.Config())
		for range 400 {
			v.Synthesize()
		}
		if v.IsActive() {
			t.Fatalf("the first note did not end")
		}
		v.ReceiveMessage(psalm.Message{"cutoff": 200.0})
	}
	// a voice that is taken (cleared) while the filter is open, then the cutoff falls
	stolen := func(v *Voice) {
		v.NoteOn(0.8, psalm.Message{"pitch": 48.0, "cutoff": 12000.0}, psalm.CtrlTick{}, v.Config())
		for range 4 {
			v.Synthesize()
		}
		v.Clear()
		v.ReceiveMessage(psalm.Message{"cutoff": 200.0})
	}
	for name, prep := range map[string]func(*Voice){"ended": ended, "stolen": stolen} {
		got := tickOf(prep)
		if got > ref*3+0.01 {
			t.Errorf("%s: the top of the first note is %.3g, with the cutoff there from the start it is %.3g (the filter glided from the old cutoff)", name, got, ref)
		}
	}
}

// a voice that still sounds (held, or in its release) and is struck again with the cutoff fallen: no jump of the output from the
// filter being told its new cutoff late (the old code stepped by 0.77 where the signal peaks at 0.55, the new one by 0.10; a reset only for voices that are silent would keep the 0.77)
func TestNewNoteOnASoundingVoiceDoesNotJump(t *testing.T) {
	for _, release := range []bool{false, true} {
		psalm.Seed(1)
		psalm.SetCurrentEnv(psalm.NewEnv(psalm.CurrentStackConfig()))
		v := New(DefaultConfig())
		v.NoteOn(0.8, psalm.Message{"pitch": 48.0, "cutoff": 8000.0}, psalm.CtrlTick{}, v.Config())
		for range 40 {
			v.Synthesize()
		}
		if release {
			v.NoteOff()
			for range 2 {
				v.Synthesize()
			}
		}
		v.ReceiveMessage(psalm.Message{"cutoff": 300.0})
		v.NoteOn(0.8, psalm.Message{"pitch": 48.0}, psalm.CtrlTick{}, v.Config())
		var out []float64
		for range 3 {
			v.Synthesize()
			for _, s := range v.Output(0).Channels[0] {
				out = append(out, float64(s))
			}
		}
		jump, peak := 0.0, 0.0
		for i := 1; i < len(out); i++ {
			jump, peak = max(jump, abs(out[i]-out[i-1])), max(peak, abs(out[i]))
		}
		if peak < 0.05 || jump > 0.2 {
			t.Errorf("release %v: the largest step is %.3g (peak %.3g)", release, jump, peak)
		}
	}
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
