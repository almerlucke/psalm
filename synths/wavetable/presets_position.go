package wavetable

import (
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// The presets of this file are about the position: what is read from the table moves in every one of them (with the key, the touch, a
// random value for each note, an envelope or an LFO), and each is made for a table of its own (gen.PresetTables: phase distortion,
// walsh functions, a plucked string dying away, a feedback operator, ring modulated FM and modulo distortion).

func init() {
	for name, f := range map[string]func(*Table) Config{
		"pdBloom":       PDBloomPreset,
		"keyMorphKeys":  KeyMorphKeysPreset,
		"touchPDPluck":  TouchPDPluckPreset,
		"walshArp":      WalshArpPreset,
		"stringDies":    StringDiesPreset,
		"feedbackLead":  FeedbackLeadPreset,
		"ringBellMorph": RingBellMorphPreset,
		"moduloDrone":   ModuloDronePreset,
	} {
		Presets[name] = f
	}
}

// PDBloomPreset is a pad on a phase distortion table that opens like a flower: the position rests at the first frames (a sine) and the
// first LFO (0.3 Hz) only carries it on towards the bent end (slot 1, unipolar, +0.8), the wheel quickens that LFO (slot 2, +0.5), the
// velocity pushes the position further (slot 3, +0.25) and the key closes the filter on the high notes (slot 4, -0.15)
func PDBloomPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.05
	cfg.Unison = 5
	cfg.Detune = 16
	cfg.Spread = 0.8
	cfg.SubLevel = 0.1
	cfg.LFO1Rate = 0.3
	cfg.Filter = LowPass
	cfg.Cutoff = 3500
	cfg.Resonance = 0.1
	cfg.KeyTrack = 0.4
	cfg.AmpEnv = env(900, 600, 0.9, 1800)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "position", Amount: 0.8, Unipolar: true}
	route(&cfg, 1, modmatrix.Wheel, "lfo1Rate", 0.5)
	route(&cfg, 2, modmatrix.Velocity, "position", 0.25)
	route(&cfg, 3, modmatrix.Key, "cutoff", -0.15)
	cfg.Level = 0.4109 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// KeyMorphKeysPreset is a keyboard whose timbre follows the keys: the low notes read the first frames of the table and the high ones the
// later (slot 1, key to position, +0.7), the touch moves it further (slot 2, velocity to position, +0.25), a random value for each note
// moves the position of oscillator B (slot 3, +0.5) which is mixed in a little, and the wheel opens the filter (slot 4, +0.3)
func KeyMorphKeysPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.25
	cfg.OscBLevel = 0.35
	cfg.OscBPosition = 0.5
	cfg.OscBOctave = 1
	cfg.Unison = 2
	cfg.Detune = 6
	cfg.Spread = 0.5
	cfg.Filter = LowPass
	cfg.Cutoff = 2500
	cfg.Resonance = 0.12
	cfg.KeyTrack = 0.5
	cfg.AmpEnv = rcEnv(3, 900, 0.3, 350)
	route(&cfg, 0, modmatrix.Key, "position", 0.7)
	route(&cfg, 1, modmatrix.Velocity, "position", 0.25)
	route(&cfg, 2, modmatrix.Random, "oscBPosition", 0.5)
	route(&cfg, 3, modmatrix.Wheel, "cutoff", 0.3)
	cfg.Level = 1.0478 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// TouchPDPluckPreset is a pluck on RC envelopes whose bend falls with the note: the position envelope takes the table from its bent end
// back to the sine while the note dies (position envelope, +0.8), a hard touch starts it further along (slot 1, velocity to position,
// +0.3) and opens the filter (slot 2, +0.25), the key keeps the high notes mellow (slot 3, key to cutoff, -0.2) and the wheel adds the
// sub (slot 4, +0.4)
func TouchPDPluckPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.10
	cfg.PositionEnvAmount = +0.80
	cfg.PositionEnv = rcEnv(1, 320, 0, 200)
	cfg.Unison = 2
	cfg.Detune = 7
	cfg.Spread = 0.5
	cfg.Filter = LowPass
	cfg.Cutoff = 1800
	cfg.Resonance = 0.15
	cfg.KeyTrack = 0.5
	cfg.AmpEnv = rcEnv(2, 650, 0, 220)
	route(&cfg, 0, modmatrix.Velocity, "position", 0.3)
	route(&cfg, 1, modmatrix.Velocity, "cutoff", 0.25)
	route(&cfg, 2, modmatrix.Key, "cutoff", -0.2)
	route(&cfg, 3, modmatrix.Wheel, "subLevel", 0.4)
	cfg.Level = 0.8796 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// WalshArpPreset is an arpeggio on a table of walsh functions where every note lands on another frame: a random value for each note
// picks the position (slot 1, +1), the filter envelope closes the filter after the note starts (slot 2, filter envelope to cutoff,
// +0.35), the velocity brings the second oscillator in (slot 3, +0.4) and the key slows the notes' brightness for the high ones
// (slot 4, key to cutoff, -0.2)
func WalshArpPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.1
	cfg.OscBLevel = 0.3
	cfg.OscBPosition = 0.4
	cfg.OscBOctave = -1
	cfg.Unison = 2
	cfg.Detune = 5
	cfg.Filter = LowPass
	cfg.Cutoff = 700
	cfg.Resonance = 0.2
	cfg.KeyTrack = 0.4
	cfg.FilterEnvAmount = 2
	cfg.FilterEnv = rcEnv(1, 260, 0.1, 150)
	cfg.AmpEnv = rcEnv(1, 380, 0, 160)
	route(&cfg, 0, modmatrix.Random, "position", 1)
	route(&cfg, 1, modmatrix.FilterEnv, "cutoff", 0.35)
	route(&cfg, 2, modmatrix.Velocity, "oscBLevel", 0.4)
	route(&cfg, 3, modmatrix.Key, "cutoff", -0.2)
	cfg.Level = 1.3977 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// StringDiesPreset is a plucked string made of the table: the table is a cycle of noise that loses its highs frame by frame, so the position
// envelope runs through it as the note dies (position envelope, -1, RC) and the pluck rings out darker and darker; the velocity opens
// the first frame a little (slot 1, +0.15), the key shortens the ring of the high notes (slot 2, key to position, +0.25), a random
// value moves the second oscillator (slot 3, +0.3) and the wheel brings the sub (slot 4, +0.3)
func StringDiesPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 1.00
	cfg.PositionEnvAmount = -1.00
	cfg.PositionEnv = rcEnv(1, 1100, 0.15, 400)
	cfg.OscBLevel = 0.25
	cfg.OscBOctave = 1
	cfg.OscBPosition = 0.2
	cfg.Unison = 2
	cfg.Detune = 4
	cfg.Spread = 0.4
	cfg.Filter = LowPass
	cfg.Cutoff = 4000
	cfg.KeyTrack = 0.6
	cfg.AmpEnv = rcEnv(1, 1400, 0.05, 500)
	route(&cfg, 0, modmatrix.Velocity, "position", 0.15)
	route(&cfg, 1, modmatrix.Key, "position", 0.25)
	route(&cfg, 2, modmatrix.Random, "oscBPosition", 0.3)
	route(&cfg, 3, modmatrix.Wheel, "subLevel", 0.3)
	cfg.Level = 1.3671 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1, then lowered 0.7 dB so no table of the tests peaks over 1.2
	return cfg
}

// FeedbackLeadPreset is a lead on a table of an operator that modulates itself: the wheel pushes the position into the feedback (slot 1,
// +0.6), the second LFO only brings it in and out a little (slot 2, unipolar, +0.2), the key takes the feedback down for the high notes
// (slot 3, key to position, -0.3) and the touch opens the filter (slot 4, +0.25)
func FeedbackLeadPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.2
	cfg.Glide = 40
	cfg.Unison = 2
	cfg.Detune = 8
	cfg.Spread = 0.4
	cfg.VibratoRate = 5.2
	cfg.VibratoDepth = 0.15
	cfg.LFO2Rate = 4.1
	cfg.Filter = LowPass
	cfg.Cutoff = 2200
	cfg.Resonance = 0.12
	cfg.KeyTrack = 0.6
	cfg.AmpEnv = env(30, 300, 0.85, 260)
	route(&cfg, 0, modmatrix.Wheel, "position", 0.6)
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "position", Amount: 0.2, Unipolar: true}
	route(&cfg, 2, modmatrix.Key, "position", -0.3)
	route(&cfg, 3, modmatrix.Velocity, "cutoff", 0.25)
	cfg.Level = 0.4717 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// RingBellMorphPreset is a bell on a table of ring modulated FM: the position envelope takes the table from its busy end to the plain tone
// as the bell dies (position envelope, +0.9, RC), a hard strike starts further in (slot 1, +0.3), a random value gives every strike
// another oscillator B (slot 2, position B, +0.6), the key takes the high notes down (slot 3, key to level, -0.2) and the wheel opens the
// filter (slot 4, +0.3)
func RingBellMorphPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.05
	cfg.PositionEnvAmount = +0.90
	cfg.PositionEnv = rcEnv(1, 1600, 0, 900)
	cfg.OscBLevel = 0.4
	cfg.OscBOctave = 1
	cfg.OscBSemi = 7
	cfg.OscBPosition = 0.5
	cfg.Unison = 2
	cfg.Detune = 3
	cfg.Spread = 0.6
	cfg.Filter = LowPass
	cfg.Cutoff = 5000
	cfg.KeyTrack = 0.6
	cfg.AmpEnv = rcEnv(1, 2600, 0, 1200)
	route(&cfg, 0, modmatrix.Velocity, "position", 0.3)
	route(&cfg, 1, modmatrix.Random, "oscBPosition", 0.6)
	route(&cfg, 2, modmatrix.Key, "level", -0.2)
	route(&cfg, 3, modmatrix.Wheel, "cutoff", 0.3)
	cfg.Level = 0.8142 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// ModuloDronePreset is a drone on a table of modulo distortion that never turns the same way twice: the first LFO (0.07 Hz) and the second
// (0.11 Hz) only carry the position and the position of oscillator B on (slots 1 and 2, unipolar, +0.7 and +0.6), a random value moves the
// first when a note starts (slot 3, +0.25) and the wheel opens the filter (slot 4, +0.3)
func ModuloDronePreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.05
	cfg.OscBLevel = 0.5
	cfg.OscBPosition = 0.1
	cfg.OscBOctave = -1
	cfg.OscBDetune = 7
	cfg.Unison = 4
	cfg.Detune = 12
	cfg.Spread = 0.9
	cfg.SubLevel = 0.2
	cfg.LFO1Rate = 0.07
	cfg.LFO2Rate = 0.11
	cfg.Filter = LowPass
	cfg.Cutoff = 1400
	cfg.Resonance = 0.15
	cfg.KeyTrack = 0.4
	cfg.AmpEnv = env(1800, 800, 0.95, 3000)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "position", Amount: 0.7, Unipolar: true}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "oscBPosition", Amount: 0.6, Unipolar: true}
	route(&cfg, 2, modmatrix.Random, "position", 0.25)
	route(&cfg, 3, modmatrix.Wheel, "cutoff", 0.3)
	cfg.Level = 0.8862 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}
