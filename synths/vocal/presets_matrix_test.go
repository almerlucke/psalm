package vocal

import (
	"math"
	"sort"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// mxPresets are the presets of presets_matrix.go
var mxPresets = []string{"vowelBloom", "driftingChoir", "breathingVowel", "gaspTremolo", "expressiveLead", "formantPluck", "cabledMorph", "growlBass"}

// mxUnipolar are the ones with a unipolar LFO
var mxUnipolar = []string{"breathingVowel", "gaspTremolo"}

func TestMatrixPresetsRender(t *testing.T) {
	for _, name := range mxPresets {
		f, ok := Presets[name]
		if !ok {
			t.Fatalf("%s: not in Presets", name)
		}
		for _, pitch := range []float64{36, 48, 57, 72, 84} {
			for _, vel := range []float64{0.25, 0.8, 1} {
				l, r := prRender(f(), psalm.Message{"pitch": pitch, "velocity": vel}, 0.8, 1.5, nil)
				pl, pr := prFinite(t, name, l), prFinite(t, name, r)
				if p := max(pl, pr); p < 0.003 || p > 3 {
					t.Errorf("%s pitch %g velocity %g: peak %g", name, pitch, vel, p)
				}
			}
		}
	}
}

// each of them uses the matrix with three slots or more, from at least three different sources
func TestMatrixPresetsLeanOnTheMatrix(t *testing.T) {
	for _, name := range mxPresets {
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

// mxDiff is the share of the energy of b that a differs from it by
func mxDiff(a, b []float64) float64 {
	var diff, all float64
	for i := range a {
		diff += (a[i] - b[i]) * (a[i] - b[i])
		all += b[i] * b[i]
	}
	return diff / all
}

// the matrix changes the sound of every one of them, with the wheel at 0 and at 1
func TestMatrixPresetsMatrixResponds(t *testing.T) {
	for _, name := range mxPresets {
		cfg := Presets[name]()
		bare := cfg
		bare.Mods = [modmatrix.Slots]modmatrix.Slot{}
		bare.Ext = [modmatrix.Exts]float64{}
		for _, wheel := range []float64{0, 1} {
			msg := psalm.Message{"pitch": 57.0, "velocity": 0.7}
			pre := psalm.Message{"modWheel": wheel}
			a, _ := prRender(cfg, msg, 1, 1.5, pre)
			b, _ := prRender(bare, msg, 1, 1.5, pre)
			if d := mxDiff(a, b); d < 0.01 {
				t.Errorf("%s wheel %g: the matrix changes the sound by %.3g of its energy", name, wheel, d)
			}
		}
		// the wheel itself is heard
		wa, _ := prRender(cfg, psalm.Message{"pitch": 57.0, "velocity": 0.7}, 1, 1.5, psalm.Message{"modWheel": 0.0})
		wb, _ := prRender(cfg, psalm.Message{"pitch": 57.0, "velocity": 0.7}, 1, 1.5, psalm.Message{"modWheel": 1.0})
		usesWheel := false
		for _, s := range cfg.Mods {
			usesWheel = usesWheel || s.Src == modmatrix.Wheel
		}
		if d := mxDiff(wa, wb); usesWheel && d < 0.005 {
			t.Errorf("%s: the wheel changes the sound by %.3g", name, d)
		}
	}
}

// the unipolar presets have a slot on a source that swings both ways, and a bipolar slot sounds different
func TestMatrixUnipolarPresets(t *testing.T) {
	for _, name := range mxUnipolar {
		cfg := Presets[name]()
		bipolar := cfg
		found := false
		for i, s := range cfg.Mods {
			if s.Unipolar {
				found = true
				if s.Dest == "" || s.Amount == 0 || !modmatrix.Bipolar(s.Src) {
					t.Errorf("%s: slot %d is unipolar and does nothing", name, i+1)
				}
				bipolar.Mods[i].Unipolar = false
			}
		}
		if !found {
			t.Errorf("%s: no unipolar slot", name)
			continue
		}
		msg := psalm.Message{"pitch": 57.0, "velocity": 0.7}
		a, _ := prRender(cfg, msg, 2, 2.5, nil)
		b, _ := prRender(bipolar, msg, 2, 2.5, nil)
		if d := mxDiff(a, b); d < 0.02 {
			t.Errorf("%s: the unipolar slots change the sound by %.3g", name, d)
		}
	}
}

// they sound unlike every other preset of the synth, and the matrix is on at the same note for each
func TestMatrixPresetsAreDistinct(t *testing.T) {
	all := make([]string, 0, len(Presets))
	for n := range Presets {
		all = append(all, n)
	}
	sort.Strings(all)
	prints := prPrints(all)
	index := map[string]int{}
	for i, n := range all {
		index[n] = i
	}
	for _, a := range mxPresets {
		for _, b := range all {
			if a == b {
				continue
			}
			if d := prDistance(prints[index[a]], prints[index[b]]); d < minDistance || math.IsNaN(d) {
				t.Errorf("%s and %s sound alike (%.1f, at least %g wanted)", a, b, d, float64(minDistance))
			}
		}
	}
}
