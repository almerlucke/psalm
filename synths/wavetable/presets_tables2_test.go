package wavetable_test

import (
	"math"
	"sort"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/modmatrix"
	"github.com/almerlucke/psalm/synths/wavetable"
	"github.com/almerlucke/psalm/synths/wavetable/gen"
)

// tables2Presets are the presets of presets_tables2.go, each made for a table of its own
var tables2Presets = []string{"pulseVowel", "bendBass", "doubleGlass", "foldGrowl", "hollowChoir"}

func TestTables2PresetsRender(t *testing.T) {
	for _, n := range tables2Presets {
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

func TestTables2PresetsLeanOnTheMatrix(t *testing.T) {
	for _, n := range tables2Presets {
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

func TestTables2PresetsNeedTheirTable(t *testing.T) {
	other := gen.Named("brightness")
	for _, n := range tables2Presets {
		own := wavetable.Presets[n](gen.For(n))
		bright := wavetable.Presets[n](other)
		a := fingerprintOf(play(own, 57, 0.7, 70, 0, nil))
		b := fingerprintOf(play(bright, 57, 0.7, 70, 0, nil))
		if d := distance(a, b); d < 1 {
			t.Errorf("%s: it sounds the same on the brightness table (%.2f)", n, d)
		}
	}
}

func TestTables2PresetsSlotsAreHeard(t *testing.T) {
	for _, n := range tables2Presets {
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

// each is far enough from every other preset
func TestTables2PresetsDistinct(t *testing.T) {
	names := make([]string, 0, len(wavetable.Presets))
	for n := range wavetable.Presets {
		names = append(names, n)
	}
	sort.Strings(names)
	buffers := int(1.5 * sampleRate / float64(psalm.CurrentStackConfig().BufferSize))
	fps := map[string]fingerprint{}
	for _, n := range names {
		fps[n] = fingerprintOf(play(wavetable.Presets[n](gen.For(n)), 57, 0.8, buffers, 0, nil))
	}
	mine := map[string]bool{}
	for _, n := range tables2Presets {
		mine[n] = true
	}
	for _, a := range tables2Presets {
		for _, b := range names {
			if a == b || (mine[b] && b < a) {
				continue
			}
			if d := distance(fps[a], fps[b]); d < minDistance {
				t.Errorf("%s and %s are too alike: distance %.2f (< %g)", a, b, d, minDistance)
			}
		}
	}
}
