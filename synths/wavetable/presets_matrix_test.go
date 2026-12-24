package wavetable_test

import (
	"math"
	"testing"

	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/modmatrix"
	"github.com/almerlucke/psalm/synths/wavetable"
	"github.com/almerlucke/psalm/synths/wavetable/gen"
)

// matrixPresets are the presets of presets_matrix.go and presets_unipolar.go
var matrixPresets = []string{"rcGlassPing", "rcMalletBell", "rcThump", "rcRandomArp", "wheelMorph", "cabledTable", "unipolarBloom", "unipolarGrind"}

// unipolarPresets are the ones that take an LFO as a unipolar source
var unipolarPresets = []string{"unipolarBloom", "unipolarGrind"}

func TestMatrixPresetsRender(t *testing.T) {
	table := gen.Brightness(32)
	for _, n := range matrixPresets {
		f, ok := wavetable.Presets[n]
		if !ok {
			t.Fatalf("%s is not registered", n)
		}
		for _, pitch := range []float64{33, 45, 57, 69, 84} {
			for _, vel := range []float64{0.25, 0.8, 1} {
				x := play(f(table), pitch, vel, 30, 25, nil)
				peak := 0.0
				for i, v := range x {
					if math.IsNaN(v) || math.IsInf(v, 0) {
						t.Fatalf("%s pitch %g velocity %g: not finite at %d", n, pitch, vel, i)
					}
					if i < 30*1024 {
						peak = max(peak, math.Abs(v))
					}
				}
				if peak < 0.005 || peak > 2 {
					t.Errorf("%s pitch %g velocity %g: peak %g", n, pitch, vel, peak)
				}
			}
		}
	}
}

// each of them uses the matrix with three slots or more, from at least three different sources
func TestMatrixPresetsLeanOnTheMatrix(t *testing.T) {
	table := gen.Brightness(32)
	for _, n := range matrixPresets {
		cfg := wavetable.Presets[n](table)
		slots := 0
		srcs := map[modmatrix.Source]bool{}
		for _, s := range cfg.Mods {
			if s.Src != modmatrix.None && s.Dest != "" && s.Amount != 0 {
				slots++
				srcs[s.Src] = true
			}
		}
		if slots < 3 || len(srcs) < 3 {
			t.Errorf("%s: %d slots from %d sources", n, slots, len(srcs))
		}
	}
}

// the matrix changes the sound of every one of them (with the wheel at rest and all the way up)
func TestMatrixPresetsMatrixResponds(t *testing.T) {
	table := gen.Brightness(32)
	for _, n := range matrixPresets {
		cfg := wavetable.Presets[n](table)
		bare := cfg
		bare.Mods = [modmatrix.Slots]modmatrix.Slot{}
		changed := false
		for _, wheel := range []float64{0, 1} {
			msg := psalm.Message{"modWheel": wheel}
			a := fingerprintOf(play(cfg, 57, 0.7, 70, 0, msg))
			b := fingerprintOf(play(bare, 57, 0.7, 70, 0, msg))
			if distance(a, b) >= 0.5 {
				changed = true
			}
		}
		if !changed {
			t.Errorf("%s: the matrix changes nothing", n)
		}
	}
}

// the presets with RC envelopes sound different on lines: the curve is a part of the sound
func TestMatrixPresetsRCMatters(t *testing.T) {
	table := gen.Brightness(32)
	rc := 0
	for _, n := range matrixPresets {
		cfg := wavetable.Presets[n](table)
		if cfg.AmpEnv.Curve != adsr.Exponential && cfg.FilterEnv.Curve != adsr.Exponential {
			continue
		}
		rc++
		lines := cfg
		lines.AmpEnv.Curve, lines.FilterEnv.Curve = adsr.Power, adsr.Power
		a := fingerprintOf(play(cfg, 57, 0.7, 70, 0, nil))
		b := fingerprintOf(play(lines, 57, 0.7, 70, 0, nil))
		if d := distance(a, b); d < 0.5 {
			t.Errorf("%s: the RC curve changes little (%.2f)", n, d)
		}
	}
	if rc < 3 {
		t.Errorf("only %d of the presets use RC envelopes", rc)
	}
}

// they have a unipolar slot on a source that swings both ways, and the sound is not the one a bipolar slot makes
func TestMatrixUnipolarPresets(t *testing.T) {
	table := gen.Brightness(32)
	for _, n := range unipolarPresets {
		cfg := wavetable.Presets[n](table)
		bipolar := cfg
		found := false
		for i, s := range cfg.Mods {
			if s.Unipolar {
				found = true
				if s.Dest == "" || s.Amount == 0 {
					t.Errorf("%s: slot %d is unipolar and moves nothing", n, i+1)
				}
				if !modmatrix.Bipolar(s.Src) {
					t.Errorf("%s: slot %d is unipolar on a source with no negative half", n, i+1)
				}
				bipolar.Mods[i].Unipolar = false
			}
		}
		if !found {
			t.Errorf("%s: no unipolar slot", n)
			continue
		}
		a := fingerprintOf(play(cfg, 57, 0.7, 120, 0, nil))
		b := fingerprintOf(play(bipolar, 57, 0.7, 120, 0, nil))
		if d := distance(a, b); d < 0.3 {
			t.Errorf("%s: the unipolar slot changes little (%.2f)", n, d)
		}
	}
}

// they sound unlike every other preset (TestPresetsDistinct covers the new ones of presets_more.go; this one the matrix presets)
func TestMatrixPresetsDistinct(t *testing.T) {
	buffers := int(1.5 * sampleRate / float64(psalm.CurrentStackConfig().BufferSize))
	fps := map[string]fingerprint{}
	for n, f := range wavetable.Presets {
		fps[n] = fingerprintOf(play(f(gen.For(n)), 57, 0.8, buffers, 0, nil))
	}
	for _, a := range matrixPresets {
		for b, fb := range fps {
			if a == b {
				continue
			}
			if d := distance(fps[a], fb); d < minDistance {
				t.Errorf("%s and %s are too alike: distance %.2f (< %g)", a, b, d, minDistance)
			}
		}
	}
}
