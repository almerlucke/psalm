package shaper

import "github.com/almerlucke/psalm/blocks/modmatrix"

// The presets of this file use an LFO as a unipolar source (a slot with Unipolar: the LFO is taken as 0 to 1, so the setting is only
// moved one way from where it is set: a fold that only deepens, a morph that only moves on, a level that only dips).

func init() {
	Presets["unipolarFold"] = UnipolarFold
	Presets["unipolarFM"] = UnipolarFM
	Presets["unipolarMorph"] = UnipolarMorph
}

// UnipolarFold is a pad whose fold only deepens: a sine rests pure and the slow LFO folds it up to a bright edge and lets it go back,
// never to a thinner sound than the one that is set; the wheel and the velocity fold it further, the key keeps the high notes plain
func UnipolarFold() Config {
	return Config{
		Chains: [NumChains]string{"sin | fold m1[1,5] | softclip 1.2"},
		Macros: [4]float64{0}, Sub: 0.15, Line1: Line{Level: 1}, Line2: Line{Octave: 1, Detune: 5, Level: 0.2},
		Unison: 2, Spread: 8, UniStereo: 0.7, Filter: softLow(5000),
		AmpEnv: env(300, 500, 0.9, 800), Width: 0.5, Level: 0.5, LFO1Rate: 0.3,
		Mods: slots(modmatrix.Slot{Src: modmatrix.LFO1, Dest: "macro1", Amount: 0.8, Unipolar: true},
			modmatrix.Slot{Src: wheel, Dest: "macro1", Amount: 0.3}, modmatrix.Slot{Src: vel, Dest: "macro1", Amount: 0.2},
			modmatrix.Slot{Src: key, Dest: "macro1", Amount: -0.2}),
	}
}

// UnipolarFM is a keyboard of phase modulation with two unipolar LFOs: the modulation index rests low and the first LFO only raises
// it, the second takes the level down by a fifth of full scale in a tremolo that never goes above the set level; the wheel raises the index, the key softens it
func UnipolarFM() Config {
	return Config{
		Chains: [NumChains]string{pm(2, "m1[0.02,0.45]")},
		Macros: [4]float64{0}, Sub: 0.1, Line1: Line{Level: 1}, Line2: Line{Octave: 1, Detune: 7, Level: 0.2},
		Filter: softLow(6500),
		AmpEnv: env(15, 600, 0.8, 500), Width: 0.4, Level: 0.55, LFO1Rate: 0.7, LFO2Rate: 5,
		Mods: slots(modmatrix.Slot{Src: modmatrix.LFO1, Dest: "macro1", Amount: 0.7, Unipolar: true},
			modmatrix.Slot{Src: modmatrix.LFO2, Dest: "level", Amount: -0.2, Unipolar: true},
			modmatrix.Slot{Src: wheel, Dest: "macro1", Amount: 0.3}, modmatrix.Slot{Src: key, Dest: "macro1", Amount: -0.2}),
	}
}

// UnipolarMorph is a pad that only moves on from a pure sine: the morph rests at the first chain and the slow LFO takes it towards
// the folded one, a random hair of fold for every note; the wheel and the velocity push it on
func UnipolarMorph() Config {
	return Config{
		Chains: [NumChains]string{"sin", "sin | fold m1[1,4] | softclip 1.2"},
		Morph:  0, Macros: [4]float64{0.2}, Sub: 0.1, Line1: Line{Level: 1}, Line2: Line{Octave: 1, Detune: 4, Level: 0.2},
		Unison: 3, Spread: 10, UniStereo: 0.8, Filter: softLow(5500),
		AmpEnv: env(900, 500, 0.9, 1400), Width: 0.6, Level: 0.45, LFO1Rate: 0.12,
		Mods: slots(modmatrix.Slot{Src: modmatrix.LFO1, Dest: "morph", Amount: 0.9, Unipolar: true},
			modmatrix.Slot{Src: random, Dest: "macro1", Amount: 0.3}, modmatrix.Slot{Src: wheel, Dest: "morph", Amount: 0.2},
			modmatrix.Slot{Src: vel, Dest: "macro1", Amount: 0.2}),
	}
}
