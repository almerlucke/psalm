package modal

import (
	"math"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// mxPresets are the presets of presets_matrix.go
var mxPresets = []string{"mxGlassSwell", "mxBowlDrone", "mxRainMarimba", "mxBellBloom", "mxWahKalimba", "mxWobblePan", "mxGongBreath", "mxCabledVibes"}

// mxUnipolar are the ones with an LFO taken as a unipolar source
var mxUnipolar = []string{"mxGlassSwell", "mxGongBreath"}

func TestMatrixPresetsRender(t *testing.T) {
	for _, name := range mxPresets {
		for _, pitch := range []float64{36, 57, 72, 93} {
			for _, vel := range []float64{0.25, 0.8, 1} {
				l, r := prRender(Presets[name](), psalm.Message{"pitch": pitch, "velocity": vel}, 0.6, 1.2, nil)
				pl, pr := prFinite(t, name, l), prFinite(t, name, r)
				if pl < 1e-4 || pr < 1e-4 || math.Max(pl, pr) > 4 {
					t.Errorf("%s: pitch %g velocity %g: peaks %g, %g", name, pitch, vel, pl, pr)
				}
			}
		}
	}
}

// each leans on the matrix with three slots or more, from three sources or more
func TestMatrixPresetsLeanOnTheMatrix(t *testing.T) {
	for _, name := range mxPresets {
		slots := 0
		srcs := map[modmatrix.Source]bool{}
		for _, s := range Presets[name]().Mods {
			if s.Src != modmatrix.None && s.Dest != "" && s.Amount != 0 {
				if Dests[0].Key == "" || indexOfDest(s.Dest) < 0 {
					t.Errorf("%s: no destination %q", name, s.Dest)
				}
				slots++
				srcs[s.Src] = true
			}
		}
		if slots < 4 || len(srcs) < 3 {
			t.Errorf("%s: %d slots from %d sources", name, slots, len(srcs))
		}
	}
}

func indexOfDest(key string) int {
	for i, d := range Dests {
		if d.Key == key {
			return i
		}
	}
	return -1
}

func mxRenderWheel(cfg Config, wheel float64) []float64 {
	l, _ := prRender(cfg, psalm.Message{"pitch": 57.0, "velocity": 0.8}, 1, 1.5, psalm.Message{"modWheel": wheel})
	return l
}

func mxDistance(a, b []float64) float64 {
	sr := psalm.CurrentEnv().Config().SampleRate
	var pa, pb prPrint
	pa.bands, pa.attack, pa.centroid = prFingerprint(a, sr)
	pb.bands, pb.attack, pb.centroid = prFingerprint(b, sr)
	return prDistance(pa, pb)
}

// the matrix changes the sound of each, with the wheel at 0 and at 1
func TestMatrixPresetsMatrixResponds(t *testing.T) {
	for _, name := range mxPresets {
		cfg := Presets[name]()
		bare := cfg
		bare.Mods = [modmatrix.Slots]modmatrix.Slot{}
		for _, wheel := range []float64{0, 1} {
			a, b := mxRenderWheel(cfg, wheel), mxRenderWheel(bare, wheel)
			var diff, all float64
			for i := range a {
				diff += (a[i] - b[i]) * (a[i] - b[i])
				all += b[i] * b[i]
			}
			if diff < 1e-3*all {
				t.Errorf("%s: wheel %g: the matrix changes the sound by %.2g of its energy", name, wheel, diff/all)
			}
		}
	}
}

// a unipolar slot on an LFO changes the sound against the same slot taken both ways
func TestMatrixUnipolarMatters(t *testing.T) {
	for _, name := range mxUnipolar {
		cfg := Presets[name]()
		bipolar := cfg
		found := false
		for i, s := range cfg.Mods {
			if s.Unipolar {
				found = true
				if !modmatrix.Bipolar(s.Src) || s.Dest == "" || s.Amount == 0 {
					t.Errorf("%s: slot %d is unipolar and moves nothing", name, i+1)
				}
				bipolar.Mods[i].Unipolar = false
			}
		}
		if !found {
			t.Errorf("%s: no unipolar slot", name)
			continue
		}
		a, _ := prRender(cfg, psalm.Message{"pitch": 57.0, "velocity": 0.8}, 1.5, 2, nil)
		b, _ := prRender(bipolar, psalm.Message{"pitch": 57.0, "velocity": 0.8}, 1.5, 2, nil)
		if d := mxDistance(a, b); d < 0.3 {
			t.Errorf("%s: the unipolar slots change little (%.2f)", name, d)
		}
	}
}

// they sound unlike every other preset, and like each other
func TestMatrixPresetsAreDistinct(t *testing.T) {
	var all []string
	for n := range Presets {
		all = append(all, n)
	}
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
			if d := prDistance(prints[index[a]], prints[index[b]]); d < minDistance {
				t.Errorf("%s and %s sound alike (%.1f, at least %d wanted)", a, b, d, minDistance)
			}
		}
	}
}
