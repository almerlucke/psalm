package wavetable

import (
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// The presets of this file are made for more tables of their own (gen.PresetTables): the pulse, the double and the bend of phase
// distortion, FM of a sawtooth, a folded wave with a bias and the balance between odd and even harmonics. The position moves in every one.

func init() {
	for name, f := range map[string]func(*Table) Config{
		"pulseVowel":  PulseVowelPreset,
		"bendBass":    BendBassPreset,
		"doubleGlass": DoubleGlassPreset,
		"foldGrowl":   FoldGrowlPreset,
		"hollowChoir": HollowChoirPreset,
	} {
		Presets[name] = f
	}
}

// PulseVowelPreset is a vowel that speaks on a narrowing pulse: a band pass filter sits on the pulse and the second LFO (0.45 Hz) swings
// the cutoff round it (slot 1, +0.4), the first LFO (0.8 Hz) takes the position back and forth (slot 2, bipolar, +0.35), a random value
// gives each note another place on the pulse (slot 3, +0.3), the touch narrows it (slot 4, +0.25) and the wheel brings the sub (slot 5, +0.4)
func PulseVowelPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.4
	cfg.Unison = 3
	cfg.Detune = 9
	cfg.Spread = 0.7
	cfg.LFO1Rate = 0.8
	cfg.LFO2Rate = 0.45
	cfg.Filter = BandPass
	cfg.Cutoff = 700
	cfg.Resonance = 0.5
	cfg.KeyTrack = 0.7
	cfg.AmpEnv = env(20, 300, 0.7, 250)
	route(&cfg, 0, modmatrix.LFO2, "cutoff", 0.4)
	route(&cfg, 1, modmatrix.LFO1, "position", 0.35)
	route(&cfg, 2, modmatrix.Random, "position", 0.3)
	route(&cfg, 3, modmatrix.Velocity, "position", 0.25)
	route(&cfg, 4, modmatrix.Wheel, "subLevel", 0.4)
	cfg.Level = 1.3941 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// BendBassPreset is a bass on RC envelopes whose edge falls as the note decays: the position envelope takes the bend from the sharp edge
// back towards the sine (position envelope, +0.7), a hard touch bends it more (slot 1, +0.3) and opens the filter (slot 2, +0.3), the
// filter envelope bites at the start (slot 3, +0.3), the key takes the highs down for the high notes (slot 4, key to cutoff, -0.25) and
// the wheel opens the filter (slot 5, +0.4)
func BendBassPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.15
	cfg.PositionEnvAmount = +0.70
	cfg.PositionEnv = rcEnv(1, 420, 0.25, 160)
	cfg.SubLevel = 0.35
	cfg.Unison = 1
	cfg.Filter = LowPass
	cfg.Cutoff = 380
	cfg.Resonance = 0.25
	cfg.KeyTrack = 0.4
	cfg.FilterEnvAmount = 2.5
	cfg.FilterEnv = rcEnv(1, 300, 0.1, 150)
	cfg.AmpEnv = rcEnv(2, 900, 0.7, 140)
	route(&cfg, 0, modmatrix.Velocity, "position", 0.3)
	route(&cfg, 1, modmatrix.Velocity, "cutoff", 0.3)
	route(&cfg, 2, modmatrix.FilterEnv, "cutoff", 0.3)
	route(&cfg, 3, modmatrix.Key, "cutoff", -0.25)
	route(&cfg, 4, modmatrix.Wheel, "cutoff", 0.4)
	cfg.Level = 0.5553 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// DoubleGlassPreset is a glass pluck on the table that squeezes a whole sine into half of the cycle: the position envelope runs the
// squeeze away as the note rings (position envelope, +0.85, RC), a random value gives each pluck another start (slot 1, +0.3), the key
// lifts the position for the high notes (slot 2, +0.3), oscillator B an octave and a fifth up takes its own position from the touch
// (slot 3, +0.5), the filter envelope opens the start (slot 4, +0.3) and the wheel opens the filter (slot 5, +0.3)
func DoubleGlassPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.05
	cfg.PositionEnvAmount = +0.85
	cfg.PositionEnv = rcEnv(1, 1300, 0, 700)
	cfg.OscBLevel = 0.3
	cfg.OscBOctave = 1
	cfg.OscBSemi = 7
	cfg.OscBPosition = 0.4
	cfg.Unison = 2
	cfg.Detune = 4
	cfg.Spread = 0.7
	cfg.Filter = LowPass
	cfg.Cutoff = 3000
	cfg.KeyTrack = 0.6
	cfg.FilterEnvAmount = 1.5
	cfg.FilterEnv = rcEnv(1, 500, 0.2, 300)
	cfg.AmpEnv = rcEnv(1, 1800, 0, 900)
	route(&cfg, 0, modmatrix.Random, "position", 0.3)
	route(&cfg, 1, modmatrix.Key, "position", 0.3)
	route(&cfg, 2, modmatrix.Velocity, "oscBPosition", 0.5)
	route(&cfg, 3, modmatrix.FilterEnv, "cutoff", 0.3)
	route(&cfg, 4, modmatrix.Wheel, "cutoff", 0.3)
	cfg.Level = 0.8552 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// FoldGrowlPreset is a growl for effects on a folded wave with a bias: the first LFO (0.35 Hz) carries the fold up and down (slot 1,
// bipolar, +0.5), the second (6 Hz, unipolar) chops the position in a growl (slot 2, +0.2) and quickens with the wheel (slot 3, lfo2Rate,
// +0.4), the filter envelope opens the start (slot 4, +0.3), a random value moves the position per note (slot 5, +0.3) and the touch
// brings the warp in (slot 6, +0.3, mirror)
func FoldGrowlPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.35
	cfg.Unison = 3
	cfg.Detune = 14
	cfg.Spread = 0.6
	cfg.SubLevel = 0.3
	cfg.LFO1Rate = 0.35
	cfg.LFO2Rate = 6
	cfg.WarpMode = WarpMirror
	cfg.Warp = 0.1
	cfg.Filter = LowPass
	cfg.Cutoff = 900
	cfg.Resonance = 0.3
	cfg.KeyTrack = 0.4
	cfg.FilterEnvAmount = 1.5
	cfg.FilterEnv = env(300, 900, 0.4, 600)
	cfg.AmpEnv = env(250, 500, 0.9, 800)
	route(&cfg, 0, modmatrix.LFO1, "position", 0.5)
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "position", Amount: 0.2, Unipolar: true}
	route(&cfg, 2, modmatrix.Wheel, "lfo2Rate", 0.4)
	route(&cfg, 3, modmatrix.FilterEnv, "cutoff", 0.3)
	route(&cfg, 4, modmatrix.Random, "position", 0.3)
	route(&cfg, 5, modmatrix.Velocity, "warp", 0.3)
	cfg.Level = 0.4931 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// HollowChoirPreset is a choir that breathes between hollow and open: the table moves from only odd harmonics to a sawtooth to only even
// ones, the first LFO (0.7 Hz, unipolar) carries the position from the hollow end (slot 1, +0.9), the second (0.9 Hz) moves oscillator
// B's position the other way (slot 2, -0.8), the touch opens the position (slot 3, +0.2), the key darkens the high notes (slot 4, key
// to cutoff, -0.2) and the wheel quickens the first LFO (slot 5, +0.5)
func HollowChoirPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0
	cfg.OscBLevel = 0.5
	cfg.OscBPosition = 0.9
	cfg.OscBOctave = 1
	cfg.OscBDetune = 6
	cfg.Unison = 3
	cfg.Detune = 22
	cfg.Spread = 0.9
	cfg.SubLevel = 0
	cfg.LFO1Rate = 0.7
	cfg.LFO2Rate = 0.9
	cfg.Filter = LowPass
	cfg.Cutoff = 5200
	cfg.Resonance = 0.1
	cfg.KeyTrack = 0.5
	cfg.AmpEnv = env(500, 500, 0.9, 1400)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "position", Amount: 0.9, Unipolar: true}
	route(&cfg, 1, modmatrix.LFO2, "oscBPosition", -0.8)
	route(&cfg, 2, modmatrix.Velocity, "position", 0.2)
	route(&cfg, 3, modmatrix.Key, "cutoff", -0.2)
	route(&cfg, 4, modmatrix.Wheel, "lfo1Rate", 0.5)
	cfg.Level = 0.4558 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}
