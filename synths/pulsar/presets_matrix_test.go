package pulsar

import (
	"math"
	"testing"

	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

var matrixNames = []string{"rcGlassPluck", "rcPulseStab", "rcPulseKick", "elasticPulseBass", "cabledVowel", "wheelGrowl", "unipolarVowelSwell", "unipolarCrumble"}

func renderMatrix(cfg Config, pitch, amp, wheel, seconds float64) []float64 {
	fresh()
	msg := psalm.Message{"pitch": pitch, "velocity": amp, "modWheel": wheel}
	return playMono(cfg, msg, amp, 0, seconds)
}

func TestMatrixPresetsRender(t *testing.T) {
	for _, name := range matrixNames {
		f, ok := Presets[name]
		if !ok {
			t.Fatalf("%s: not in Presets", name)
		}
		for _, pitch := range []float64{33, 45, 57, 69, 84} {
			for _, amp := range []float64{0.25, 0.8, 1} {
				peak := finitePeak(t, name, renderMatrix(f(), pitch, amp, 0, 1.2))
				if peak < 0.005 || peak > 4 {
					t.Errorf("%s pitch %v amp %v: peak %v", name, pitch, amp, peak)
				}
			}
		}
	}
}

// each of them uses the matrix with three slots or more, from at least three different sources
func TestMatrixPresetsLeanOnTheMatrix(t *testing.T) {
	for _, name := range matrixNames {
		slots := 0
		srcs := map[modmatrix.Source]bool{}
		for _, s := range Presets[name]().Mods {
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

// the matrix changes the sound of every one of them
func TestMatrixPresetsMatrixResponds(t *testing.T) {
	for _, name := range matrixNames {
		cfg := Presets[name]()
		bare := cfg
		bare.Mods = [modmatrix.Slots]modmatrix.Slot{}
		changed := false
		for _, wheel := range []float64{0, 1} {
			a, b := renderMatrix(cfg, 57, 0.7, wheel, 1.5), renderMatrix(bare, 57, 0.7, wheel, 1.5)
			diff, norm := 0.0, 0.0
			for i := range a {
				d := a[i] - b[i]
				diff += d * d
				norm += b[i] * b[i]
			}
			if math.Sqrt(diff/max(norm, 1e-12)) > 0.05 {
				changed = true
			}
		}
		if !changed {
			t.Errorf("%s: the matrix changes nothing", name)
		}
	}
}

// the presets with RC envelopes sound different on lines: the curve is a part of the sound
func TestMatrixPresetsRCMatters(t *testing.T) {
	count := 0
	for _, name := range matrixNames {
		cfg := Presets[name]()
		if cfg.AmpEnv.Curve != adsr.Exponential {
			continue
		}
		count++
		lines := cfg
		lines.AmpEnv.Curve, lines.FormantEnv.Curve, lines.Filter.Env.Curve = adsr.Power, adsr.Power, adsr.Power
		d := distance(fingerprintOf(renderMatrix(cfg, 57, 0.7, 0, 1.5)), fingerprintOf(renderMatrix(lines, 57, 0.7, 0, 1.5)))
		if d < 0.5 {
			t.Errorf("%s: the RC curve changes little (%.2f)", name, d)
		}
	}
	if count < 3 {
		t.Errorf("only %d presets use RC envelopes", count)
	}
}

// the unipolar slots sit on a source that swings both ways and the sound is not the one a bipolar slot makes
func TestMatrixUnipolarPresets(t *testing.T) {
	count := 0
	for _, name := range matrixNames {
		cfg := Presets[name]()
		bipolar := cfg
		found := false
		for i, s := range cfg.Mods {
			if s.Unipolar {
				found = true
				if !modmatrix.Bipolar(s.Src) || s.Dest == "" || s.Amount == 0 {
					t.Errorf("%s: slot %d is a unipolar slot that does nothing", name, i+1)
				}
				bipolar.Mods[i].Unipolar = false
			}
		}
		if !found {
			continue
		}
		count++
		d := distance(fingerprintOf(renderMatrix(cfg, 57, 0.7, 0, 2.5)), fingerprintOf(renderMatrix(bipolar, 57, 0.7, 0, 2.5)))
		if d < 0.3 {
			t.Errorf("%s: the unipolar slot changes little (%.2f)", name, d)
		}
	}
	if count < 2 {
		t.Errorf("only %d unipolar presets", count)
	}
}

// they sound unlike every other preset of the synth
func TestMatrixPresetsAreDistinct(t *testing.T) {
	prints := map[string]fingerprint{}
	for n := range Presets {
		prints[n] = fingerprints([]string{n})[n]
	}
	for _, a := range matrixNames {
		for b, pb := range prints {
			if a != b {
				if d := distance(prints[a], pb); d < 5 {
					t.Errorf("%s and %s sound alike: distance %.2f", a, b, d)
				}
			}
		}
	}
}
