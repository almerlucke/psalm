package shaper

import (
	"math"
	"testing"

	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// matrixPresets are the presets of presets_matrix.go
var matrixPresets = []string{"rcFoldBass", "rcBellMorph", "elasticPluck", "driftPad", "wheelGrowl", "touchKeys", "randomMallet", "cabledMorph", "gateFold", "rcDive", "keyBloomPluck", "unipolarFold", "unipolarFM", "unipolarMorph"}

// renderNote renders a note of a config (a held second and a second of release)
func renderNote(cfg Config, pitch float64, wheelValue float64) []float64 {
	psalm.CurrentEnv().Seed(3)
	v := New(cfg)
	v.NoteOn(0.8, psalm.Message{"pitch": pitch, "modWheel": wheelValue}, psalm.CtrlTick{}, v.Config())
	x := run(v, 1)
	v.NoteOff()
	return append(x, run(v, 1)...)
}

// apart is how different two renders are: the rms of the difference over the rms of the first
func apart(a, b []float64) float64 {
	var d, s float64
	for i := range min(len(a), len(b)) {
		d += (a[i] - b[i]) * (a[i] - b[i])
		s += a[i] * a[i]
	}
	return math.Sqrt(d / (s + 1e-12))
}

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
	for _, name := range matrixPresets {
		cfg := Presets[name]()
		bare := cfg
		bare.Mods = [modmatrix.Slots]modmatrix.Slot{}
		moved := false
		for _, wheelValue := range []float64{0, 1} {
			if apart(renderNote(bare, 57, wheelValue), renderNote(cfg, 57, wheelValue)) > 0.05 {
				moved = true
			}
		}
		if !moved {
			t.Errorf("%s: the matrix changes nothing", name)
		}
	}
}

// the RC envelopes are a part of the sound: on lines they are another
func TestMatrixPresetsRCMatters(t *testing.T) {
	rcCount := 0
	for _, name := range matrixPresets {
		cfg := Presets[name]()
		lines := cfg
		any := false
		for _, e := range []*adsr.Setting{&lines.AmpEnv, &lines.MorphEnv, &lines.ShapeEnv, &lines.PitchEnv} {
			if e.Curve == adsr.Exponential {
				any = true
				e.Curve = adsr.Power
			}
		}
		if !any {
			continue
		}
		rcCount++
		if d := apart(renderNote(cfg, 57, 0), renderNote(lines, 57, 0)); d < 0.1 {
			t.Errorf("%s: the RC curve changes little (%.3f)", name, d)
		}
	}
	if rcCount < 8 {
		t.Errorf("only %d of the presets use RC envelopes", rcCount)
	}
}

// they render finite sound, neither silent nor clipping, over the keyboard and the touch
func TestMatrixPresetsRender(t *testing.T) {
	for _, name := range matrixPresets {
		t.Run(name, func(t *testing.T) {
			for _, pitch := range []float64{33, 45, 57, 69, 84} {
				for _, wheelValue := range []float64{0, 1} {
					x := renderNote(Presets[name](), pitch, wheelValue)
					p := 0.0
					for _, s := range x {
						if math.IsNaN(s) || math.IsInf(s, 0) {
							t.Fatalf("pitch %v wheel %v: invalid sample", pitch, wheelValue)
						}
						p = max(p, math.Abs(s))
					}
					if p < 0.005 || p > 2 {
						t.Fatalf("pitch %v wheel %v: peak %v", pitch, wheelValue, p)
					}
				}
			}
		})
	}
}

// they are in the presets (that they differ from the others is in the audit of all the presets)
func TestMatrixPresetsAreRegistered(t *testing.T) {
	for _, name := range matrixPresets {
		if _, ok := Presets[name]; !ok {
			t.Errorf("%s is not in Presets", name)
		}
	}
}

// the presets that take an LFO as a unipolar source
var unipolarPresets = []string{"unipolarFold", "unipolarFM", "unipolarMorph"}

// they have a unipolar slot on a source that swings both ways, and the sound is not the one a bipolar slot makes
func TestUnipolarPresets(t *testing.T) {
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
		if d := apart(renderNote(cfg, 57, 0), renderNote(bipolar, 57, 0)); d < 0.1 {
			t.Errorf("%s: the unipolar slot changes little (%.2f)", name, d)
		}
	}
}
