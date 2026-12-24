package waveguide

import (
	"math"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

var matrixNames = []string{"touchGuitar", "duskLute", "slackBass", "wahPick", "swellBow", "surgeFlute", "cabledDrum", "cabledReed"}

var unipolarNames = []string{"duskLute", "wahPick", "surgeFlute"}

func playWith(cfg Config, pitch, vel float64, wheel float64, seconds float64) []float64 {
	psalm.Seed(1)
	psalm.SetCurrentEnv(psalm.NewEnv(psalm.CurrentStackConfig()))
	v := New(cfg)
	v.NoteOn(1, psalm.Message{"pitch": pitch, "velocity": vel, "modWheel": wheel}, psalm.CtrlTick{}, v.Config())
	return run(v, seconds)
}

func TestMatrixPresetsRender(t *testing.T) {
	for _, name := range matrixNames {
		cfg := Presets[name]()
		warm(cfg)
		for _, p := range []float64{40, 52, 64, 76} {
			for _, vel := range []float64{0.3, 1} {
				peak := 0.0
				for _, s := range playWith(cfg, p, vel, 0, 1) {
					if math.IsNaN(s) || math.IsInf(s, 0) {
						t.Fatalf("%s pitch %g velocity %g: invalid sample", name, p, vel)
					}
					peak = max(peak, math.Abs(s))
				}
				if peak < 0.005 || peak > 6 {
					t.Errorf("%s pitch %g velocity %g: peak %g", name, p, vel, peak)
				}
			}
		}
	}
}

func TestMatrixPresetsLeanOnTheMatrix(t *testing.T) {
	for _, name := range matrixNames {
		slots, srcs := 0, map[modmatrix.Source]bool{}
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

// the matrix changes the sound (with the wheel at 0 or at 1), and so does every slot of it
func TestMatrixPresetsMatrixResponds(t *testing.T) {
	for _, name := range matrixNames {
		cfg := Presets[name]()
		warm(cfg)
		bare := cfg
		bare.Mods = [modmatrix.Slots]modmatrix.Slot{}
		ok := false
		for _, wheel := range []float64{0, 1} {
			a, b := playWith(cfg, 57, 0.7, wheel, 1.2), playWith(bare, 57, 0.7, wheel, 1.2)
			d, ref := 0.0, 0.0
			for k := range a {
				d += (a[k] - b[k]) * (a[k] - b[k])
				ref += b[k] * b[k]
			}
			if math.Sqrt(d/(ref+1e-12)) > 0.05 {
				ok = true
			}
		}
		if !ok {
			t.Errorf("%s: the matrix changes nothing", name)
		}
		for i, sl := range cfg.Mods {
			if sl.Dest == "" {
				continue
			}
			c := cfg
			c.Mods[i] = modmatrix.Slot{}
			rel := 0.0
			for _, wheel := range []float64{0, 1} {
				a, b := playWith(cfg, 43, 0.7, wheel, 1.2), playWith(c, 43, 0.7, wheel, 1.2)
				d, ref := 0.0, 0.0
				for k := range a {
					d += (a[k] - b[k]) * (a[k] - b[k])
					ref += b[k] * b[k]
				}
				rel = max(rel, math.Sqrt(d/(ref+1e-12)))
			}
			if rel < 0.02 {
				t.Errorf("%s: slot %d (%v to %s) changes the sound by %.4f", name, i, sl.Src, sl.Dest, rel)
			}
		}
	}
}

// the unipolar slots sit on a source with a negative half, and a bipolar slot would sound different
func TestMatrixUnipolar(t *testing.T) {
	for _, name := range unipolarNames {
		cfg := Presets[name]()
		warm(cfg)
		bi := cfg
		found := false
		for i, s := range cfg.Mods {
			if s.Unipolar {
				found = true
				if !modmatrix.Bipolar(s.Src) {
					t.Errorf("%s: slot %d is unipolar on a source with no negative half", name, i)
				}
				bi.Mods[i].Unipolar = false
			}
		}
		if !found {
			t.Errorf("%s: no unipolar slot", name)
			continue
		}
		a, b := playWith(cfg, 57, 0.7, 0, 1.5), playWith(bi, 57, 0.7, 0, 1.5)
		d, ref := 0.0, 0.0
		for k := range a {
			d += (a[k] - b[k]) * (a[k] - b[k])
			ref += b[k] * b[k]
		}
		if r := math.Sqrt(d / (ref + 1e-12)); r < 0.05 {
			t.Errorf("%s: the unipolar slot changes little (%.3f)", name, r)
		}
	}
}

func TestMatrixPresetsAreDistinct(t *testing.T) {
	prints := map[string]fingerprint{}
	for n, f := range Presets {
		cfg := f()
		warm(cfg)
		sameNoise()
		v := New(cfg)
		v.NoteOn(1, psalm.Message{"pitch": 57.0, "velocity": 0.8}, psalm.CtrlTick{}, v.Config())
		prints[n] = fingerprintOf(run(v, 1.5))
	}
	for _, a := range matrixNames {
		for b, pb := range prints {
			if a != b {
				if d := distance(prints[a], pb); d < distinctThreshold {
					t.Errorf("%s and %s sound alike: distance %.2f", a, b, d)
				}
			}
		}
	}
}
