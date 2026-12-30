package wavesequence

import (
	"math"
	"sort"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// howMuchItMoves renders a note of the preset with its matrix and with the matrix cleared, and says how big the difference is against the sound (rms)
func howMuchItMoves(name string) float64 {
	render := func(clear bool) []float64 {
		psalm.Seed(1)
		psalm.SetCurrentEnv(psalm.NewEnv(psalm.CurrentStackConfig()))
		cfg := Presets[name]()
		if clear {
			cfg.Mods = [modmatrix.Slots]modmatrix.Slot{}
		}
		v := New(cfg)
		v.Note(8, 1, psalm.Message{"pitch": 50.0, "velocity": 0.8}, psalm.CtrlTick{}, v.Config())
		var out []float64
		for range int(8 * v.Config().SampleRate / float64(v.Config().BufferSize)) {
			v.Synthesize()
			for _, s := range v.Output(0).Channels[0] {
				out = append(out, float64(s))
			}
		}
		return out
	}
	a, b := render(false), render(true)
	var d, e float64
	for i := range a {
		d += (a[i] - b[i]) * (a[i] - b[i])
		e += a[i] * a[i]
	}
	return math.Sqrt(d / (e + 1e-12))
}

// the presets are moved by the matrix: every one has a route, and the sound is not the same with the routes cleared (a difference of a tenth of the sound
// or more), but for those that are meant to sound the way they do
func TestPresetsAreModulated(t *testing.T) {
	if testing.Short() {
		t.Skip("renders every preset twice")
	}
	var names []string
	for n := range Presets {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		cfg := Presets[n]()
		slots := 0
		for _, s := range cfg.Mods {
			if s.Src != modmatrix.None {
				slots++
			}
		}
		if slots == 0 && !leave[n] {
			t.Errorf("%s has no route in the matrix", n)
		}
		if m := howMuchItMoves(n); m < 0.1 {
			t.Errorf("%s: the matrix changes the sound by %.3f of its rms (less than a tenth)", n, m)
		}
	}
}
