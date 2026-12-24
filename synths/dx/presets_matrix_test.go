package dx

import (
	"math"
	"testing"

	"github.com/almerlucke/psalm"
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// matrixPresets are the presets of presets_matrix.go
var matrixPresets = []string{"keyBell", "swellFM", "chanceGlass", "cabledFM", "warbleKeys", "dropTom", "unipolarGrowl", "unipolarDip"}

// renderWheel plays a note with the mod wheel at a position
func renderWheel(p Patch, wheel, pitch, vel float64) []float64 {
	psalm.Seed(1) // the same random value for every render
	psalm.SetCurrentEnv(psalm.NewEnv(psalm.CurrentStackConfig()))
	v := New(p, 2)
	v.ReceiveMessage(psalm.Message{"modWheel": wheel})
	v.NoteOn(vel, psalm.Message{"pitch": pitch, "velocity": vel}, psalm.CtrlTick{}, v.Config())
	var out []float64
	for len(out) < int(1.2*sr) {
		if len(out) >= int(0.8*sr) {
			v.NoteOff()
		}
		v.Synthesize()
		for _, s := range v.Output(0).Channels[0] {
			out = append(out, float64(s))
		}
	}
	return out
}

func TestMatrixPresetsRender(t *testing.T) {
	for _, name := range matrixPresets {
		f, ok := Presets[name]
		if !ok {
			t.Fatalf("%s: not in Presets", name)
		}
		p := f()
		if len(p.Name) == 0 || len(p.Name) > 10 || p.Level <= 0 || p.Level == 1 {
			t.Errorf("%s: name %q, level %v", name, p.Name, p.Level)
		}
		for _, pitch := range []float64{33, 45, 57, 69, 84} {
			for _, vel := range []float64{0.25, 0.8, 1} {
				peak := 0.0
				for _, s := range renderNote(p, pitch, vel, 0.6, 1.2) {
					if math.IsNaN(s) || math.IsInf(s, 0) {
						t.Fatalf("%s pitch %v velocity %v: invalid sample", name, pitch, vel)
					}
					peak = max(peak, math.Abs(s))
				}
				if peak > 4 || (pitch <= 69 && vel >= 0.8 && peak < 0.02) {
					t.Errorf("%s pitch %v velocity %v: peak %v", name, pitch, vel, peak)
				}
			}
		}
	}
}

// each of them uses the matrix with three slots or more, from at least three different sources
func TestMatrixPresetsLeanOnTheMatrix(t *testing.T) {
	for _, name := range matrixPresets {
		p := Presets[name]()
		slots := 0
		srcs := map[modmatrix.Source]bool{}
		for _, s := range p.Mods {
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

func rmsOf(x []float64) float64 {
	var e float64
	for _, s := range x {
		e += s * s
	}
	return math.Sqrt(e / float64(len(x)))
}

// difference is the rms of what is left when a sound is taken from another, over the rms of the first
func difference(a, b []float64) float64 {
	d := make([]float64, min(len(a), len(b)))
	for i := range d {
		d[i] = a[i] - b[i]
	}
	return rmsOf(d) / max(rmsOf(a), 1e-9)
}

// the matrix changes the sound of every one of them, with the wheel at 0 and at 1
func TestMatrixPresetsMatrixResponds(t *testing.T) {
	for _, name := range matrixPresets {
		p := Presets[name]()
		changes := false
		for _, wheel := range []float64{0, 1} {
			if difference(renderWheel(p, wheel, 57, 0.7), renderWheel(withoutMatrix(p), wheel, 57, 0.7)) >= 0.05 {
				changes = true
			}
		}
		if !changes {
			t.Errorf("%s: the matrix changes little, with the wheel at 0 or at 1", name)
		}
		// and each source of it matters: the wheel moves the sound (when it is a source)
		for i, s := range p.Mods {
			if s.Src == modmatrix.None {
				continue
			}
			q := p
			q.Mods[i] = modmatrix.Slot{}
			if d := difference(renderWheel(p, 0.5, 36, 0.7), renderWheel(q, 0.5, 36, 0.7)); d < 0.005 {
				t.Errorf("%s: slot %d (%s to %s) changes nothing (%.4f)", name, i+1, modmatrix.SourceNames[s.Src], s.Dest, d)
			}
		}
	}
}

// the presets that take an LFO as a unipolar source
var unipolarPresets = []string{"unipolarGrowl", "unipolarDip"}

// they have a unipolar slot on a source that swings both ways, and the sound is not the one a bipolar slot makes
func TestUnipolarPresets(t *testing.T) {
	for _, name := range unipolarPresets {
		p := Presets[name]()
		bipolar := p
		found := false
		for i, s := range p.Mods {
			if s.Unipolar {
				found = true
				if s.Dest == "" || s.Amount == 0 || (s.Src != modmatrix.LFO1 && s.Src != modmatrix.LFO2) {
					t.Errorf("%s: slot %d is unipolar on %v to %q (%v)", name, i+1, s.Src, s.Dest, s.Amount)
				}
				bipolar.Mods[i].Unipolar = false
			}
		}
		if !found {
			t.Errorf("%s: no unipolar slot", name)
			continue
		}
		if d := difference(renderWheel(p, 0.3, 57, 0.7), renderWheel(bipolar, 0.3, 57, 0.7)); d < 0.05 {
			t.Errorf("%s: the unipolar slot changes little (%.3f)", name, d)
		}
	}
}

// they sound unlike every other preset of the synth
func TestMatrixPresetsAreDistinct(t *testing.T) {
	prints := map[string]fingerprint{}
	for n, f := range Presets {
		prints[n] = fingerprintOf(f())
	}
	for _, a := range matrixPresets {
		for b, pb := range prints {
			if a != b {
				if d := prints[a].distance(pb); d < 4 {
					t.Errorf("%s and %s sound alike (%.2f)", a, b, d)
				}
			}
		}
	}
}
