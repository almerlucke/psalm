package wavetable_test

import (
	"math"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/modmatrix"
	"github.com/almerlucke/psalm/synths/wavetable"
	"github.com/almerlucke/psalm/synths/wavetable/gen"
)

// tablesPresets are the presets of presets_tables.go: each is made for a table that follows the character of a sound
var tablesPresets = []string{"bellStrike", "stiffString", "roughBuzz", "formantWalker", "glassStack", "vectorPad"}

func TestTablesPresetsRender(t *testing.T) {
	for _, n := range tablesPresets {
		f, ok := wavetable.Presets[n]
		if !ok {
			t.Fatalf("%s is not registered", n)
		}
		if _, ok := gen.PresetTables[n]; !ok {
			t.Errorf("%s has no table of its own", n)
		}
		cfg := f(gen.For(n))
		if !movesPosition(cfg) {
			t.Errorf("%s: the position does not move", n)
		}
		for _, pitch := range []float64{33, 45, 57, 69, 84} {
			for _, vel := range []float64{0.25, 0.8, 1} {
				x := play(cfg, pitch, vel, 30, 25, nil)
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

func TestTablesPresetsLeanOnTheMatrix(t *testing.T) {
	for _, n := range tablesPresets {
		cfg := wavetable.Presets[n](gen.For(n))
		slots, onPosition := 0, 0
		srcs := map[modmatrix.Source]bool{}
		for _, s := range cfg.Mods {
			if s.Src != modmatrix.None && s.Dest != "" && s.Amount != 0 {
				slots++
				srcs[s.Src] = true
				if s.Dest == "position" || s.Dest == "oscBPosition" {
					onPosition++
				}
			}
		}
		if slots < 4 || len(srcs) < 3 || onPosition < 1 {
			t.Errorf("%s: %d slots from %d sources, %d on a position", n, slots, len(srcs), onPosition)
		}
	}
}

func TestTablesPresetsNeedTheirTable(t *testing.T) {
	other := gen.Named("brightness")
	for _, n := range tablesPresets {
		own := wavetable.Presets[n](gen.For(n))
		bright := wavetable.Presets[n](other)
		a := fingerprintOf(play(own, 57, 0.7, 70, 0, nil))
		b := fingerprintOf(play(bright, 57, 0.7, 70, 0, nil))
		if d := distance(a, b); d < 1 {
			t.Errorf("%s: it sounds the same on the brightness table (%.2f)", n, d)
		}
	}
}

func TestTablesPresetsSlotsAreHeard(t *testing.T) {
	for _, n := range tablesPresets {
		cfg := wavetable.Presets[n](gen.For(n))
		for i, sl := range cfg.Mods {
			if sl.Dest == "" || sl.Amount == 0 {
				continue
			}
			extra := psalm.Message{}
			pitch := 57.0
			if sl.Src == modmatrix.Wheel {
				extra["modWheel"] = 0.8
			}
			if sl.Src == modmatrix.Key {
				pitch = 88
			}
			base := play(cfg, pitch, 0.8, 110, 0, extra)
			without := cfg
			without.Mods[i].Amount = 0
			x := play(without, pitch, 0.8, 110, 0, extra)
			best := 0.0
			for w := 0; w+20 <= 110; w += 10 {
				var diff []float64
				for j := w * 1024; j < (w+20)*1024; j++ {
					diff = append(diff, x[j]-base[j])
				}
				if r := rmsOf(base[w*1024 : (w+20)*1024]); r > 1e-3 {
					best = max(best, rmsOf(diff)/r)
				}
			}
			if best < 0.02 {
				t.Errorf("%s slot %d (%v to %s): silent, the largest change is %.4f of the level", n, i+1, sl.Src, sl.Dest, best)
			}
		}
	}
}

// each is far enough from every other preset (each on its own table)
func TestTablesPresetsDistinct(t *testing.T) {
	mine := map[string]bool{}
	for _, n := range tablesPresets {
		mine[n] = true
	}
	cache := map[string]fingerprint{}
	fp := func(n string) fingerprint {
		if f, ok := cache[n]; ok {
			return f
		}
		f := fingerprintOf(play(wavetable.Presets[n](gen.For(n)), 57, 0.7, 70, 0, nil))
		cache[n] = f
		return f
	}
	for _, n := range tablesPresets {
		a := fp(n)
		for o := range wavetable.Presets {
			if o == n || (mine[o] && o < n) {
				continue
			}
			if d := distance(a, fp(o)); d < minDistance {
				t.Errorf("%s and %s sound alike (%.2f)", n, o, d)
			}
		}
	}
}
