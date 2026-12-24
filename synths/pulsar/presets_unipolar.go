package pulsar

import "github.com/almerlucke/psalm/blocks/modmatrix"

// The presets of this file take an LFO as a unipolar source (a slot with Unipolar: the LFO is taken as 0 to 1, so a setting is only
// moved one way from where it is set).

func init() {
	for n, f := range map[string]func() Config{
		"unipolarVowelSwell": UnipolarVowelSwellPreset,
		"unipolarCrumble":    UnipolarCrumblePreset,
	} {
		Presets[n] = f
	}
}

// UnipolarVowelSwellPreset is a pad whose vowel only opens: the second LFO (a slow sine) lifts the first formant by up to an
// octave and a half from where it rests, never below it; the wheel brings in the triangle pulsaret, the velocity widens the duty
// and the key lifts the second formant
func UnipolarVowelSwellPreset() Config {
	cfg := DefaultConfig()
	cfg.Formant = 380
	cfg.Formant2 = 900
	cfg.Formant2Level = 0.5
	cfg.FormantTracking = 0.3
	cfg.Duty = 0.6
	cfg.Pulsaret2 = Triangle
	cfg.NoteSpread = 0.6
	cfg.LFO2Rate = 0.2
	cfg.AmpEnv = env(900, 500, 0.9, 1200)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "formant", Amount: 0.5, Unipolar: true}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "shapeMix", Amount: 0.6}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "duty", Amount: 0.3}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Key, Dest: "formant2", Amount: 0.2}
	cfg.Level = 0.4355 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// UnipolarCrumblePreset is a held tone that crumbles: the formant LFO (a slow sine) only takes pulses away, masking up to
// seven in ten from a clean train and never below it; the wheel speeds the crumbling up, the velocity brightens the formant
// and a random touch of pitch detunes every note
func UnipolarCrumblePreset() Config {
	cfg := DefaultConfig()
	cfg.Formant = 1100
	cfg.FormantTracking = 0.8
	cfg.Duty = 0.45
	cfg.Window = Gaussian
	cfg.FormantLFORate = 0.4
	cfg.StereoSpread = 0.3
	cfg.AmpEnv = env(20, 300, 0.9, 400)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "masking", Amount: 0.7, Unipolar: true}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "lfoRate", Amount: 0.4}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "formant", Amount: 0.2}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Random, Dest: "pitch", Amount: 0.008}
	cfg.Level = 0.4207 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}
