package subtractive

import (
	"math"
	"testing"

	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// matrixPresets are the presets of presets_matrix.go
var matrixPresets = []string{"rcSubPluck", "rcStab", "elasticBass", "breathPad", "driftBrass", "rubberLead", "talkBox", "bellFM", "gateTrance", "diveKick", "randomPluck", "wheelSync", "cabledAcid", "rcPadSwell", "keyScaleHarp", "unipolarWah", "unipolarDip", "unipolarSweep"}

func TestMatrixPresetsRender(t *testing.T) {
	for _, name := range matrixPresets {
		t.Run(name, func(t *testing.T) {
			f, ok := Presets[name]
			if !ok {
				t.Fatal("not in Presets")
			}
			for _, pitch := range []float64{33, 45, 57, 69, 84} {
				for _, amp := range []float64{0.25, 0.8, 1} {
					x := renderNote(f(), pitch, amp, 0.6, 1.2, nil)
					peak := 0.0
					for _, s := range x {
						if math.IsNaN(s) || math.IsInf(s, 0) {
							t.Fatalf("pitch %v amp %v: invalid sample", pitch, amp)
						}
						peak = max(peak, math.Abs(s))
					}
					if peak < 0.005 || peak > 4 {
						t.Fatalf("pitch %v amp %v: peak %v", pitch, amp, peak)
					}
				}
			}
		})
	}
}

// each of them uses the matrix with three slots or more, from at least three different sources
func TestMatrixPresetsLeanOnTheMatrix(t *testing.T) {
	for _, name := range matrixPresets {
		cfg := Presets[name]()
		slots := 0
		srcs := map[modmatrix.Source]bool{}
		for _, s := range cfg.Mods {
			if s.Src != modmatrix.None && s.Dest != "" && s.Amount != 0 {
				slots++
				srcs[s.Src] = true
			}
		}
		if slots < 3 || len(srcs) < 3 {
			t.Errorf("%s: %d slots from %d sources", name, slots, len(srcs))
		}
	}
}

// the matrix changes the sound of every one of them (a source that rests at zero shows when it is moved)
func TestMatrixPresetsMatrixResponds(t *testing.T) {
	sr := psalm.CurrentEnv().Config().SampleRate
	for _, name := range matrixPresets {
		cfg := Presets[name]()
		bare := cfg
		bare.Mods = [modmatrix.Slots]modmatrix.Slot{}
		for _, wheel := range []float64{0, 1} {
			msg := psalm.Message{"modWheel": wheel}
			d := makePrint(renderNote(cfg, 57, 0.7, 1.0, 1.5, msg), sr).distance(makePrint(renderNote(bare, 57, 0.7, 1.0, 1.5, msg), sr))
			if d >= 0.1 {
				goto next
			}
		}
		t.Errorf("%s: the matrix changes nothing", name)
	next:
	}
}

// the presets with RC envelopes sound different on lines: the curve is a part of the sound
func TestMatrixPresetsRCMatters(t *testing.T) {
	sr := psalm.CurrentEnv().Config().SampleRate
	rcCount := 0
	for _, name := range matrixPresets {
		cfg := Presets[name]()
		if cfg.AmpEnv.Curve != adsr.Exponential && cfg.FilterEnv.Curve != adsr.Exponential {
			continue
		}
		rcCount++
		lines := cfg
		lines.AmpEnv.Curve, lines.FilterEnv.Curve = adsr.Power, adsr.Power
		d := makePrint(renderNote(cfg, 57, 0.7, 1.0, 1.5, nil), sr).distance(makePrint(renderNote(lines, 57, 0.7, 1.0, 1.5, nil), sr))
		if d < 0.5 {
			t.Errorf("%s: the RC curve changes little (%.2f)", name, d)
		}
	}
	if rcCount < 10 {
		t.Errorf("only %d of the presets use RC envelopes", rcCount)
	}
}

// they sound unlike every other preset of the synth
func TestMatrixPresetsAreDistinct(t *testing.T) {
	sr := psalm.CurrentEnv().Config().SampleRate
	prints := map[string]fingerprint{}
	for n, f := range Presets {
		prints[n] = makePrint(renderNote(f(), 57, 0.8, 1.0, 1.5, nil), sr)
	}
	for _, a := range matrixPresets {
		for b, pb := range prints {
			if a == b {
				continue
			}
			if d := prints[a].distance(pb); d < minDistinct {
				t.Errorf("%s and %s sound alike (%.2f)", a, b, d)
			}
		}
	}
}

// the presets that take an LFO as a unipolar source
var unipolarPresets = []string{"unipolarWah", "unipolarDip", "unipolarSweep"}

// they have a unipolar slot on a source that swings both ways, and the sound is not the one a bipolar slot makes
func TestUnipolarPresets(t *testing.T) {
	sr := psalm.CurrentEnv().Config().SampleRate
	for _, name := range unipolarPresets {
		cfg := Presets[name]()
		bipolar := cfg
		found := false
		for i, s := range cfg.Mods {
			if s.Unipolar {
				found = true
				if s.Dest == "" || s.Amount == 0 {
					t.Errorf("%s: slot %d is unipolar and moves nothing", name, i+1)
				}
				if !modmatrix.Bipolar(s.Src) {
					t.Errorf("%s: slot %d is unipolar on a source that has no negative half", name, i+1)
				}
				bipolar.Mods[i].Unipolar = false
			}
		}
		if !found {
			t.Errorf("%s: no unipolar slot", name)
			continue
		}
		d := makePrint(renderNote(cfg, 57, 0.7, 1.5, 2, nil), sr).distance(makePrint(renderNote(bipolar, 57, 0.7, 1.5, 2, nil), sr))
		if d < 0.3 {
			t.Errorf("%s: the unipolar slot changes little (%.2f)", name, d)
		}
	}
}
