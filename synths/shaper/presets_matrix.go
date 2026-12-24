package shaper

import (
	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// The presets of this file lean on the modulation matrix (three or more slots, from different sources: the velocity, the key, the
// wheel, a random value a note, the LFOs, a cabled value) and, where an analog envelope would fall away fast and then linger, on
// envelopes that follow an RC curve (the amp, the morph and the shape envelopes are rc envelopes here).

// rcEnv is env on an RC curve
func rcEnv(attack, decay, sustain, release float64) adsr.Setting {
	e := env(attack, decay, sustain, release)
	e.Curve = adsr.Exponential
	return e
}

var wheel = modmatrix.Wheel

func init() {
	for name, f := range map[string]func() Config{
		"rcFoldBass":    RCFoldBass,
		"rcBellMorph":   RCBellMorph,
		"elasticPluck":  ElasticPluck,
		"driftPad":      DriftPad,
		"wheelGrowl":    WheelGrowl,
		"touchKeys":     TouchKeys,
		"randomMallet":  RandomMallet,
		"cabledMorph":   CabledMorph,
		"gateFold":      GateFold,
		"rcDive":        RCDive,
		"keyBloomPluck": KeyBloomPluck,
	} {
		Presets[name] = f
	}
}

// RCFoldBass is a bass whose fold falls with an RC curve: the note bites and then rounds off; the velocity and the wheel fold it
// further, the key keeps the high notes from getting harsh
func RCFoldBass() Config {
	return Config{
		Chains: [NumChains]string{"sin | fold m1[1,5] | softclip 1.3", "par(sin, mult 2 | sin | mult m2[0.1,0.6]) | fold m1[1,4]"},
		Morph:  0, MorphAmount: 0.5, MorphEnv: rcEnv(1, 320, 0.1, 160),
		Macros: [4]float64{0.1, 0.3}, ShapeEnv: rcEnv(1, 380, 0.15, 160), ShapeAmount: 0.7,
		Sub: 0.25, Line1: Line{Level: 1}, Line2: Line{Octave: 1, Detune: 4, Level: 0.2},
		PitchEnv: rcEnv(1, 60, 0, 40), PitchAmount: 2,
		AmpEnv: rcEnv(1, 520, 0.4, 180), Width: 0.2, Level: 0.945,
		Mods: slots(modmatrix.Slot{Src: vel, Dest: "macro1", Amount: 0.3}, modmatrix.Slot{Src: wheel, Dest: "macro1", Amount: 0.4},
			modmatrix.Slot{Src: key, Dest: "macro1", Amount: -0.2}, modmatrix.Slot{Src: random, Dest: "macro2", Amount: 0.3}),
	}
}

// RCBellMorph is a bell that rings through its colours: the morph envelope falls on an RC curve from a bright bend of the phase to a pure
// sine, the high notes are softer and plainer, a new inharmonic hair for every note
func RCBellMorph() Config {
	return Config{
		Chains: [NumChains]string{pm(3, "m1[0.05,0.35]"), pm(2, "m2[0.02,0.2]"), "sin"},
		Morph:  0, MorphAmount: 0.9, MorphEnv: rcEnv(1, 1800, 0, 900),
		Macros: [4]float64{0.6, 0.5}, ShapeEnv: rcEnv(1, 900, 0, 600), ShapeAmount: 0.4,
		Unison: 2, Spread: 3, UniStereo: 0.5,
		Line1: Line{Level: 1}, Line2: Line{Octave: 1, Detune: 9, Level: 0.25},
		AmpEnv: rcEnv(1, 3200, 0, 1600), Width: 0.5, Level: 0.532,
		Mods: slots(modmatrix.Slot{Src: vel, Dest: "morph", Amount: -0.3}, modmatrix.Slot{Src: key, Dest: "macro1", Amount: -0.4},
			modmatrix.Slot{Src: random, Dest: "detune2", Amount: 0.12}, modmatrix.Slot{Src: vel, Dest: "macro1", Amount: 0.3}),
	}
}

// ElasticPluck is a pluck that stretches: the shape envelope on an RC curve folds it in and lets it go, the velocity brings the harder
// wave, the key and a random value a note shift the second line
func ElasticPluck() Config {
	return Config{
		Chains: [NumChains]string{"sin | mult m1[1,2.5] | softclip 1.4", "bipolar | softclip m2[1,3]", "par(bipolar, mult 3 | bipolar | mult 0.5) | softclip 2"},
		Morph:  0.05, MorphAmount: 0.8, MorphEnv: rcEnv(1, 300, 0.05, 220),
		Macros: [4]float64{0.3, 0.4}, ShapeEnv: rcEnv(1, 240, 0, 180), ShapeAmount: -0.3,
		Line1: Line{Level: 1}, Line2: Line{Octave: 1, Detune: 5, Level: 0.3},
		AmpEnv: rcEnv(1, 1100, 0.03, 300), Width: 0.4, Level: 0.53,
		Filter: softLow(6500),
		Mods: slots(modmatrix.Slot{Src: vel, Dest: "morph", Amount: 0.35}, modmatrix.Slot{Src: key, Dest: "morph", Amount: 0.15},
			modmatrix.Slot{Src: random, Dest: "detune2", Amount: 0.1}, modmatrix.Slot{Src: vel, Dest: "macro2", Amount: 0.4}),
	}
}

// DriftPad is a pad that never turns the same way twice: two slow LFOs on the morph and a macro, a random value a note on another,
// the wheel moves the morph and opens the filter
func DriftPad() Config {
	return Config{
		Chains: [NumChains]string{"par(sin, mult 2 | sin | mult 0.3)", "par(sin, mult 3 | sin | mult m1[0.1,0.6], mult 5 | sin | mult 0.2)", "sin | mult m2[1,3] | mirror -0.8 0.8 | sin"},
		Morph:  0.3, Macros: [4]float64{0.4, 0.5},
		Unison: 3, Spread: 12, UniStereo: 0.9, Drift: 0.6, Sub: 0.1,
		Line1: Line{Level: 1}, Line2: Line{Octave: 1, Detune: 6, Level: 0.25, Morph: 0.15},
		AmpEnv: env(1500, 800, 0.9, 2600), Width: 0.7, Level: 0.301, LFO1Rate: 1.0 / 9, LFO2Rate: 1.0 / 6,
		Filter: softLow(3800),
		Mods: slots(modmatrix.Slot{Src: lfo1, Dest: "morph", Amount: 0.4}, modmatrix.Slot{Src: lfo2, Dest: "macro1", Amount: 0.5},
			modmatrix.Slot{Src: random, Dest: "macro2", Amount: 0.4}, modmatrix.Slot{Src: wheel, Dest: "morph", Amount: 0.3},
			modmatrix.Slot{Src: wheel, Dest: "cutoff", Amount: 0.15}, modmatrix.Slot{Src: vel, Dest: "level", Amount: 0.15}),
	}
}

// WheelGrowl is a growling lead: the wheel brings in the cross modulation of the second line and folds the first, the velocity and the
// key move the macros, a slow vibrato comes in late
func WheelGrowl() Config {
	return Config{
		Chains: [NumChains]string{"bipolar | fold m1[1,3] | softclip 1.5", "par(sin, mult 2 | sin | mult 0.5) | fold m2[1,3]"},
		Morph:  0, Macros: [4]float64{0.2, 0.2},
		Unison: 2, Spread: 7, UniStereo: 0.6, Drift: 0.2, XMod: 0.1, XModType: 0,
		Line1: Line{Level: 1}, Line2: Line{Octave: -1, Detune: 3, Level: 0.6},
		Glide: 40, Mono: true, Legato: true,
		AmpEnv: rcEnv(4, 220, 0.85, 220), Width: 0.4, Level: 0.355,
		VibratoRate: 5.5, VibratoDepth: 0.12, VibratoDelay: 0.45,
		Filter: softLow(5200),
		Mods: slots(modmatrix.Slot{Src: wheel, Dest: "xmod", Amount: 0.5}, modmatrix.Slot{Src: wheel, Dest: "macro1", Amount: 0.5},
			modmatrix.Slot{Src: vel, Dest: "macro2", Amount: 0.4}, modmatrix.Slot{Src: key, Dest: "macro1", Amount: -0.25}),
	}
}

// TouchKeys is an electric piano of the touch: the velocity brings in the bark (the morph and the fold), the key makes the high notes
// plainer, LFO2 adds a tremolo and the wheel widens it, the envelopes are RC
func TouchKeys() Config {
	return Config{
		Chains: [NumChains]string{"par(sin, mult 2 | sin | mult 0.15)", "par(sin, mult 2 | sin | mult 0.4, mult 4 | sin | mult 0.15) | softclip 1.6", "sin | mult m1[1,3] | fold 2 | sin"},
		Morph:  0, Macros: [4]float64{0.4},
		Line1: Line{Level: 1}, Line2: Line{Octave: 1, Detune: 4, Level: 0.2},
		MorphEnv: rcEnv(1, 500, 0, 300), MorphAmount: 0.5,
		AmpEnv: rcEnv(1, 1800, 0.12, 380), Width: 0.4, Level: 0.914, LFO2Rate: 4.5,
		Filter: softLow(4500),
		Mods: slots(modmatrix.Slot{Src: vel, Dest: "morph", Amount: 0.6}, modmatrix.Slot{Src: vel, Dest: "macro1", Amount: 0.4},
			modmatrix.Slot{Src: key, Dest: "morph", Amount: -0.3}, modmatrix.Slot{Src: wheel, Dest: "width", Amount: 0.3}, modmatrix.Slot{Src: lfo2, Dest: "level", Amount: 0.12}),
	}
}

// RandomMallet is a mallet that never strikes the same way: a random value a note moves the morph, a macro and the second line's
// pitch, the key and the velocity shape the rest; RC envelopes
func RandomMallet() Config {
	return Config{
		Chains: [NumChains]string{"par(sin, mult m1[2,4.2] | sin | mult 0.35)", "par(sin, mult 3 | sin | mult 0.2, mult m2[5,9] | sin | mult 0.15)"},
		Morph:  0, Macros: [4]float64{0.5, 0.5},
		Line1: Line{Level: 1}, Line2: Line{Octave: 1, Detune: 8, Level: 0.3},
		MorphEnv: rcEnv(1, 700, 0, 400), MorphAmount: 0.5,
		AmpEnv: rcEnv(1, 1400, 0, 500), Width: 0.5, Level: 0.723,
		Mods: slots(modmatrix.Slot{Src: random, Dest: "morph", Amount: 0.4}, modmatrix.Slot{Src: random, Dest: "macro1", Amount: 0.7},
			modmatrix.Slot{Src: random, Dest: "detune2", Amount: 0.15}, modmatrix.Slot{Src: key, Dest: "level", Amount: -0.2},
			modmatrix.Slot{Src: vel, Dest: "macro2", Amount: 0.5}),
	}
}

// CabledMorph is a morphing tone made for cables: the morph, two macros and the width are moved by the four cabled values
// (InExt1 to InExt4 in the patcher), a script, an LFO or a sequence; the velocity brightens it
func CabledMorph() Config {
	return Config{
		Chains: [NumChains]string{"sin", "par(sin, mult 2 | sin | mult 0.5, mult 3 | sin | mult m1[0.1,0.5])", "sin | mult m2[1,4] | mirror -0.8 0.8 | sin", "par(sin, mult 5 | sin | mult 0.3, mult 7 | sin | mult 0.2)"},
		Morph:  0.1, Macros: [4]float64{0.3, 0.3},
		Unison: 2, Spread: 6, UniStereo: 0.5,
		Line1: Line{Level: 1}, Line2: Line{Octave: 1, Detune: 4, Level: 0.2},
		AmpEnv: env(30, 400, 0.85, 500), Width: 0.4, Level: 0.412,
		Ext: [modmatrix.Exts]float64{0.2, 0.3, 0.4, 0.3},
		Mods: slots(modmatrix.Slot{Src: modmatrix.Ext1, Dest: "morph", Amount: 0.8}, modmatrix.Slot{Src: modmatrix.Ext2, Dest: "macro1", Amount: 0.7},
			modmatrix.Slot{Src: modmatrix.Ext3, Dest: "macro2", Amount: 0.7}, modmatrix.Slot{Src: modmatrix.Ext4, Dest: "width", Amount: 0.5},
			modmatrix.Slot{Src: vel, Dest: "morph", Amount: 0.2}),
	}
}

// GateFold is a gated, folded pad: a fast LFO chops the level, the wheel brings in the fold, the velocity and the key set the
// colour; the chop goes round with every note
func GateFold() Config {
	return Config{
		Chains: [NumChains]string{"bipolar | fold m1[1,3] | softclip 1.4", "par(sin, mult 2 | sin | mult 0.5) | fold m1[1,4]"},
		Morph:  0.1, Macros: [4]float64{0.2},
		Unison: 3, Spread: 14, UniStereo: 0.9,
		Line1: Line{Level: 1}, Line2: Line{Octave: -1, Detune: 3, Level: 0.5},
		AmpEnv: env(20, 200, 1, 300), Width: 0.6, Level: 0.598, LFO1Rate: 7,
		Filter: softLow(4200),
		Mods: slots(modmatrix.Slot{Src: lfo1, Dest: "level", Amount: 0.35}, modmatrix.Slot{Src: wheel, Dest: "macro1", Amount: 0.6},
			modmatrix.Slot{Src: vel, Dest: "morph", Amount: 0.3}, modmatrix.Slot{Src: key, Dest: "macro1", Amount: -0.2}),
	}
}

// RCDive is a pitch dive on an RC curve, from a bright fold to a sine: a kick, a tom or a laser, by where it is played; the velocity
// deepens the dive and the fold, the wheel makes it louder
func RCDive() Config {
	return Config{
		Chains: [NumChains]string{"sin | fold m1[1,4]"},
		Morph:  0, Macros: [4]float64{0.1}, ShapeEnv: rcEnv(1, 90, 0, 60), ShapeAmount: 0.8,
		Sub: 0.15, Line1: Line{Level: 1},
		PitchEnv: rcEnv(1, 110, 0, 50), PitchAmount: 18,
		AmpEnv: rcEnv(1, 420, 0, 140), Width: 0.1, Level: 0.852,
		Mods: slots(modmatrix.Slot{Src: vel, Dest: "pitch", Amount: 0.25}, modmatrix.Slot{Src: vel, Dest: "macro1", Amount: 0.3},
			modmatrix.Slot{Src: wheel, Dest: "level", Amount: 0.2}, modmatrix.Slot{Src: key, Dest: "macro1", Amount: -0.1}),
	}
}

// KeyBloomPluck is a pluck whose colour follows the key: the low notes are round, the high ones open into the second wave, and a
// harder touch opens them more; RC envelopes
func KeyBloomPluck() Config {
	return Config{
		Chains: [NumChains]string{"sin | mult 1.2 | softclip 1.3", "par(sin, mult 2 | sin | mult 0.6, mult 3 | sin | mult 0.4) | softclip 1.5"},
		Morph:  0, MorphAmount: 0.5, MorphEnv: rcEnv(1, 400, 0, 260),
		Line1: Line{Level: 1}, Line2: Line{Octave: 1, Detune: 5, Level: 0.25},
		AmpEnv: rcEnv(1, 1300, 0.03, 350), Width: 0.4, Level: 0.669,
		Mods: slots(modmatrix.Slot{Src: key, Dest: "morph", Amount: 0.6}, modmatrix.Slot{Src: vel, Dest: "morph", Amount: 0.3},
			modmatrix.Slot{Src: random, Dest: "detune2", Amount: 0.1}, modmatrix.Slot{Src: key, Dest: "level", Amount: -0.15}),
	}
}
