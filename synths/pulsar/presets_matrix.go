package pulsar

import (
	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm/blocks/modmatrix"
	"github.com/almerlucke/psalm/blocks/voicefilter"
)

// The presets of this file lean on the modulation matrix (three or more slots, from different sources: the velocity, the key, the
// wheel, a random value a note, the envelopes, the LFOs, a cabled value) and, for the plucks, stabs and kicks, on envelopes that
// follow an RC curve (rc: they fall away fast and then linger).

// rc makes the envelopes of a config (the amplitude, the formant and, when it is on, the filter) follow an RC curve
func rc(cfg *Config) {
	cfg.AmpEnv.Curve = adsr.Exponential
	cfg.FormantEnv.Curve = adsr.Exponential
	if cfg.Filter.Type != voicefilter.Off {
		cfg.Filter.Env.Curve = adsr.Exponential
	}
}

var matrixPresets = map[string]func() Config{
	"rcGlassPluck":     RCGlassPluckPreset,
	"rcPulseStab":      RCPulseStabPreset,
	"rcPulseKick":      RCPulseKickPreset,
	"elasticPulseBass": ElasticPulseBassPreset,
	"cabledVowel":      CabledVowelPreset,
	"wheelGrowl":       WheelGrowlPreset,
}

func init() {
	for n, f := range matrixPresets {
		Presets[n] = f
	}
}

// RCGlassPluckPreset is a glassy pluck on RC envelopes: the formant and the amplitude fall fast and linger; the velocity lifts the
// formant, the key narrows the duty up the keyboard, the formant envelope blends in the second pulsaret at the strike and a random
// touch moves the second formant a note
func RCGlassPluckPreset() Config {
	cfg := DefaultConfig()
	cfg.Formant = 1800
	cfg.Formant2 = 2900
	cfg.Formant2Level = 0.3
	cfg.FormantTracking = 1
	cfg.Duty = 0.8
	cfg.Window = Percussive
	cfg.Pulsaret2 = Triangle
	cfg.FormantEnvAmount = 2.2
	cfg.FormantEnv = env(1, 260, 0, 120)
	cfg.AmpEnv = env(1, 900, 0, 220)
	rc(&cfg)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "formant", Amount: 0.25}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Key, Dest: "duty", Amount: -0.4}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.FilterEnv, Dest: "shapeMix", Amount: 0.6}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Random, Dest: "formant2", Amount: 0.08}
	cfg.Level = 0.6295 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// RCPulseStabPreset is a chord stab: tapered pulses through a ladder that snaps shut on an RC curve; the velocity opens the
// cutoff, the wheel opens it further, the key lifts the formant with the pitch and a random hair of jitter roughens every note
func RCPulseStabPreset() Config {
	cfg := DefaultConfig()
	cfg.Formant = 500
	cfg.FormantTracking = 0.6
	cfg.Duty = 0.7
	cfg.Window = Tapered
	cfg.Pulsaret2 = Saw
	cfg.ShapeMix = 0.5
	cfg.FormantEnvAmount = 1.2
	cfg.FormantEnv = env(1, 200, 0, 100)
	cfg.NoteSpread = 0.4
	cfg.Filter = voicefilter.Config{Type: voicefilter.Ladder24, Cutoff: 600, Resonance: 0.25, EnvAmount: 2.8, KeyTrack: 0.6,
		Env: env(1, 280, 0, 160)}
	cfg.AmpEnv = env(1, 420, 0, 200)
	rc(&cfg)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "cutoff", Amount: 0.2}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "cutoff", Amount: 0.2}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Key, Dest: "formant", Amount: 0.15}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Random, Dest: "jitter", Amount: 0.02}
	cfg.Level = 1.5100 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// RCPulseKickPreset is a kick: a sine formant under the pitch with an RC dive; the formant envelope pushes the pitch itself
// down from an octave up, the velocity hits harder (a higher formant), the wheel adds grit (jitter) and a random touch
// of formant makes every hit its own
func RCPulseKickPreset() Config {
	cfg := DefaultConfig()
	cfg.Formant = 55
	cfg.FormantTracking = 0
	cfg.Duty = 1
	cfg.FormantEnvAmount = 2.5
	cfg.FormantEnv = env(1, 90, 0, 60)
	cfg.AmpEnv = env(1, 380, 0, 90)
	rc(&cfg)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.FilterEnv, Dest: "pitch", Amount: 0.5}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "formant", Amount: 0.2}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "jitter", Amount: 0.25}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Random, Dest: "formant", Amount: 0.03}
	cfg.Level = 0.9099 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// ElasticPulseBassPreset is a rubbery bass: the formant envelope pushes the duty (the note starts full and thins out as it
// falls), the velocity opens the ladder, the wheel blends in the square pulsaret and the key closes the resonance on high notes
func ElasticPulseBassPreset() Config {
	cfg := DefaultConfig()
	cfg.Formant = 260
	cfg.FormantTracking = 1
	cfg.Duty = 0.3
	cfg.Window = Tapered
	cfg.Pulsaret2 = Square
	cfg.ShapeMix = 0.4
	cfg.FormantEnvAmount = 0.8
	cfg.FormantEnv = env(1, 260, 0.3, 140)
	cfg.Glide = 25
	cfg.Filter = voicefilter.Config{Type: voicefilter.Ladder24, Cutoff: 450, Resonance: 0.4, EnvAmount: 1.6, KeyTrack: 0.5,
		Env: env(1, 240, 0.2, 140)}
	cfg.AmpEnv = env(2, 320, 0.7, 130)
	cfg.AmpEnv.Curve = adsr.Exponential
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.FilterEnv, Dest: "duty", Amount: 1}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "cutoff", Amount: 0.2}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "shapeMix", Amount: 0.5}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Key, Dest: "resonance", Amount: -0.3}
	cfg.Level = 0.9862 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// CabledVowelPreset is a sung vowel that is played from outside: Ext 1 moves the first formant (up to an octave and a half), Ext 2
// the second, Ext 3 blends in the saw pulsaret, and the second LFO adds a gentle vibrato. The cabled values rest at a vowel
func CabledVowelPreset() Config {
	cfg := DefaultConfig()
	cfg.Formant = 450
	cfg.Formant2 = 1100
	cfg.Formant2Level = 0.6
	cfg.FormantTracking = 0.3
	cfg.Duty = 0.65
	cfg.Pulsaret2 = Saw
	cfg.NoteSpread = 0.3
	cfg.LFO2Rate = 5
	cfg.Ext = [modmatrix.Exts]float64{0.35, 0.3, 0.2, 0}
	cfg.AmpEnv = env(80, 300, 0.9, 400)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Ext1, Dest: "formant", Amount: 0.5}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Ext2, Dest: "formant2", Amount: 0.5}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Ext3, Dest: "shapeMix", Amount: 1}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "pitch", Amount: 0.012}
	cfg.Level = 0.4064 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// WheelGrowlPreset is a lead that growls under the wheel: the wheel brings in jitter and the saw pulsaret, the velocity lifts
// the formant, a random bit of pitch detunes every note and the second LFO sways the second formant
func WheelGrowlPreset() Config {
	cfg := DefaultConfig()
	cfg.Formant = 900
	cfg.Formant2 = 1700
	cfg.Formant2Level = 0.5
	cfg.FormantTracking = 0.5
	cfg.Duty = 0.55
	cfg.Window = Tapered
	cfg.Pulsaret2 = Saw
	cfg.Glide = 50
	cfg.VibratoRate = 5.5
	cfg.VibratoDepth = 0.12
	cfg.LFO2Rate = 0.7
	cfg.AmpEnv = env(8, 250, 0.85, 220)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "jitter", Amount: 0.4}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "shapeMix", Amount: 0.8}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "formant", Amount: 0.3}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Random, Dest: "pitch", Amount: 0.01}
	cfg.Mods[4] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "formant2", Amount: 0.15}
	cfg.Level = 0.3540 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}
