package organ

import (
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

var matrixNames = []string{"dippingTremolo", "openingWah", "touchLead", "driftChoir", "punchPerc", "pedalSwell", "keyGrowl", "cabledRotor"}

func TestMatrixPresetsRender(t *testing.T) {
	for _, name := range matrixNames {
		t.Run(name, func(t *testing.T) {
			f, ok := Presets[name]
			if !ok {
				t.Fatal("not in Presets")
			}
			for _, pitch := range []float64{33, 45, 57, 69, 84} {
				for _, vel := range []float64{0.25, 0.8, 1} {
					l, _ := prRender(f(), psalm.Message{"pitch": pitch, "velocity": vel}, 0.6, 1.2, nil)
					if p := prFinite(t, name, l); p < 0.005 || p > 4 {
						t.Fatalf("pitch %v velocity %v: peak %v", pitch, vel, p)
					}
				}
			}
		})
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

func prDiff(a, b []float64) float64 {
	var diff, all float64
	for i := range a {
		diff += (a[i] - b[i]) * (a[i] - b[i])
		all += b[i] * b[i]
	}
	return diff / (all + 1e-30)
}

// the sound differs with the matrix removed, at the wheel at 0 and at 1
func TestMatrixPresetsMatrixResponds(t *testing.T) {
	for _, name := range matrixNames {
		cfg := Presets[name]()
		bare := cfg
		bare.Mods = [modmatrix.Slots]modmatrix.Slot{}
		for _, wheel := range []float64{0, 1} {
			pre := psalm.Message{"modWheel": wheel}
			msg := psalm.Message{"pitch": 57.0, "velocity": 0.8}
			a, _ := prRender(cfg, msg, 1.2, 1.5, pre)
			b, _ := prRender(bare, msg, 1.2, 1.5, pre)
			if d := prDiff(a, b); d < 1e-3 {
				t.Errorf("%s: wheel %v: the matrix changes the sound by %.2g of its energy", name, wheel, d)
			}
		}
	}
}

// every slot matters: with a slot taken out the sound differs (the wheel at 1, a strong velocity, a high key)
func TestMatrixPresetsEverySlotMatters(t *testing.T) {
	for _, name := range matrixNames {
		cfg := Presets[name]()
		pre := psalm.Message{"modWheel": 1.0}
		msg := psalm.Message{"pitch": 84.0, "velocity": 1}
		full, _ := prRender(cfg, msg, 1.2, 1.5, pre)
		for i, s := range cfg.Mods {
			if s.Src == modmatrix.None {
				continue
			}
			less := cfg
			less.Mods[i] = modmatrix.Slot{}
			x, _ := prRender(less, msg, 1.2, 1.5, pre)
			if d := prDiff(full, x); d < 1e-6 {
				t.Errorf("%s: slot %d (%s) changes nothing (%.2g)", name, i+1, s.Dest, d)
			}
		}
	}
}

// the presets with an LFO as a unipolar source: it differs from the same slot bipolar
func TestMatrixPresetsUnipolar(t *testing.T) {
	n := 0
	for _, name := range matrixNames {
		cfg := Presets[name]()
		for i, s := range cfg.Mods {
			if !s.Unipolar {
				continue
			}
			n++
			if s.Src != modmatrix.LFO1 && s.Src != modmatrix.LFO2 {
				t.Errorf("%s: slot %d is unipolar on %v, not an LFO", name, i+1, s.Src)
			}
			bi := cfg
			bi.Mods[i].Unipolar = false
			msg := psalm.Message{"pitch": 57.0, "velocity": 0.8}
			a, _ := prRender(cfg, msg, 1.5, 2, nil)
			b, _ := prRender(bi, msg, 1.5, 2, nil)
			if d := prDiff(a, b); d < 1e-3 {
				t.Errorf("%s: the unipolar slot %d changes little (%.2g)", name, i+1, d)
			}
		}
	}
	if n < 2 {
		t.Errorf("%d unipolar slots, want two presets", n)
	}
}

// they sound unlike every other preset of the synth
func TestMatrixPresetsAreDistinct(t *testing.T) {
	all := make([]string, 0, len(Presets))
	for n := range Presets {
		all = append(all, n)
	}
	prints := prPrints(all)
	index := map[string]int{}
	for i, n := range all {
		index[n] = i
	}
	for _, a := range matrixNames {
		for _, b := range all {
			if a == b {
				continue
			}
			if d := prDistance(prints[index[a]], prints[index[b]]); d < minDistance {
				t.Errorf("%s and %s sound alike (%.1f)", a, b, d)
			}
		}
	}
}
