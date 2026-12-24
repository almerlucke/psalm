package wavetable

import (
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// The presets of this file are each made for one of the tables that follow the character of a sound (gen.PresetTables): a bell dying
// away, a stretched string, noise with a tilt, a walking harmonic, stacked FM and a vector of the four basic shapes.

func init() {
	for name, f := range map[string]func(*Table) Config{
		"bellStrike":    BellStrikePreset,
		"stiffString":   StiffStringPreset,
		"roughBuzz":     RoughBuzzPreset,
		"formantWalker": FormantWalkerPreset,
		"glassStack":    GlassStackPreset,
		"vectorPad":     VectorPadPreset,
	} {
		Presets[name] = f
	}
}

// BellStrikePreset is a struck bell on the table of a bell dying away: the position envelope (RC, -0.9) takes the table from the strike
// with all its partials to the soft tone left, a hard strike starts brighter (slot 1, velocity to position, -0.25), a random value
// detunes oscillator B for every strike (slot 2, +0.2), the key takes the high bells down (slot 3, key to level, -0.2), the wheel
// opens the filter (slot 4, +0.3) and the filter envelope lets it ring brighter at the start (slot 5, +0.25)
func BellStrikePreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.90
	cfg.PositionEnvAmount = -0.90
	cfg.PositionEnv = rcEnv(1, 2400, 0, 900)
	cfg.OscBLevel = 0.3
	cfg.OscBOctave = 1
	cfg.OscBSemi = 7
	cfg.OscBPosition = 0.1
	cfg.Unison = 2
	cfg.Detune = 4
	cfg.Spread = 0.6
	cfg.Filter = LowPass
	cfg.Cutoff = 6000
	cfg.KeyTrack = 0.6
	cfg.FilterEnv = rcEnv(1, 900, 0, 400)
	cfg.AmpEnv = rcEnv(1, 3000, 0, 1500)
	route(&cfg, 0, modmatrix.Velocity, "position", -0.25)
	route(&cfg, 1, modmatrix.Random, "oscBDetune", 0.2)
	route(&cfg, 2, modmatrix.Key, "level", -0.2)
	route(&cfg, 3, modmatrix.Wheel, "cutoff", 0.3)
	route(&cfg, 4, modmatrix.FilterEnv, "cutoff", 0.25)
	cfg.Level = 0.9431 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// StiffStringPreset is a stiff string, a plate struck: the table pushes the partials apart and the position envelope (RC, +0.7) lets
// the string settle from the metallic start towards a plain sawtooth, the touch strikes it harder (slot 1, velocity to position, +0.2),
// the key keeps the high notes plainer (slot 2, key to position, -0.3), the filter envelope closes the filter (slot 3, +0.35), the
// wheel moves the position of oscillator B (slot 4, +0.5) and a random value detunes it (slot 5, +0.15)
func StiffStringPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.10
	cfg.PositionEnvAmount = +0.70
	cfg.PositionEnv = rcEnv(1, 700, 0.1, 300)
	cfg.OscBLevel = 0.3
	cfg.OscBOctave = -1
	cfg.OscBPosition = 0.3
	cfg.Unison = 2
	cfg.Detune = 6
	cfg.Spread = 0.5
	cfg.Filter = LowPass
	cfg.Cutoff = 900
	cfg.Resonance = 0.15
	cfg.KeyTrack = 0.5
	cfg.FilterEnvAmount = 2.5
	cfg.FilterEnv = rcEnv(1, 600, 0.1, 250)
	cfg.AmpEnv = rcEnv(1, 1500, 0.05, 400)
	route(&cfg, 0, modmatrix.Velocity, "position", 0.2)
	route(&cfg, 1, modmatrix.Key, "position", -0.3)
	route(&cfg, 2, modmatrix.FilterEnv, "cutoff", 0.35)
	route(&cfg, 3, modmatrix.Wheel, "oscBPosition", 0.5)
	route(&cfg, 4, modmatrix.Random, "oscBDetune", 0.15)
	cfg.Level = 1.2440 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// RoughBuzzPreset is a bass that buzzes on a fixed cycle of noise: the first LFO (3 Hz) moves the position up and down around the
// middle of the tilt (slot 1, +0.35), a hard touch brings the highs back (slot 2, velocity to position, -0.3), the filter envelope
// barks at the start (slot 3, +0.3), the key closes the filter for the high notes (slot 4, -0.25) and the wheel speeds the LFO up
// (slot 5, wheel to lfo1Rate, +0.5)
func RoughBuzzPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.5
	cfg.SubLevel = 0.35
	cfg.Unison = 2
	cfg.Detune = 5
	cfg.Spread = 0.3
	cfg.LFO1Rate = 3
	cfg.Filter = LowPass
	cfg.Cutoff = 500
	cfg.Resonance = 0.2
	cfg.KeyTrack = 0.5
	cfg.FilterEnvAmount = 2
	cfg.FilterEnv = rcEnv(1, 350, 0.2, 200)
	cfg.AmpEnv = env(3, 400, 0.8, 180)
	route(&cfg, 0, modmatrix.LFO1, "position", 0.35)
	route(&cfg, 1, modmatrix.Velocity, "position", -0.3)
	route(&cfg, 2, modmatrix.FilterEnv, "cutoff", 0.3)
	route(&cfg, 3, modmatrix.Key, "cutoff", -0.25)
	route(&cfg, 4, modmatrix.Wheel, "lfo1Rate", 0.5)
	cfg.Level = 1.1018 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// FormantWalkerPreset is a lead on a single harmonic that walks the spectrum: the first LFO (0.6 Hz) only carries it up from the
// fundamental (slot 1, unipolar, +0.8), the touch pushes it further (slot 2, +0.2), the key moves it up on the high notes (slot 3,
// +0.3), a random value moves oscillator B (slot 4, +0.6) and the wheel quickens the LFO (slot 5, wheel to lfo1Rate, +0.5)
func FormantWalkerPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.05
	cfg.Glide = 50
	cfg.OscBLevel = 0.3
	cfg.OscBOctave = 1
	cfg.OscBPosition = 0.2
	cfg.Unison = 3
	cfg.Detune = 7
	cfg.Spread = 0.6
	cfg.VibratoRate = 5
	cfg.VibratoDepth = 0.12
	cfg.LFO1Rate = 0.6
	cfg.Filter = LowPass
	cfg.Cutoff = 5000
	cfg.KeyTrack = 0.4
	cfg.AmpEnv = env(25, 300, 0.85, 300)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "position", Amount: 0.8, Unipolar: true}
	route(&cfg, 1, modmatrix.Velocity, "position", 0.2)
	route(&cfg, 2, modmatrix.Key, "position", 0.3)
	route(&cfg, 3, modmatrix.Random, "oscBPosition", 0.6)
	route(&cfg, 4, modmatrix.Wheel, "lfo1Rate", 0.5)
	cfg.Level = 0.6330 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// GlassStackPreset is a glassy arpeggio pluck on stacked FM: the position envelope (RC, +0.8) takes the sidebands away as the note dies,
// the filter envelope brings them back for a moment (slot 1, filter envelope to position, +0.3), the touch strikes harder (slot 2,
// velocity to position, +0.3), the key takes the high notes down (slot 3, key to level, -0.2), a random value moves oscillator B
// (slot 4, +0.5) and the wheel mirrors the phase (slot 5, wheel to warp, +0.6)
func GlassStackPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.00
	cfg.PositionEnvAmount = +0.80
	cfg.PositionEnv = rcEnv(1, 450, 0.05, 250)
	cfg.WarpMode = WarpMirror
	cfg.OscBLevel = 0.3
	cfg.OscBOctave = 1
	cfg.OscBSemi = 7
	cfg.OscBPosition = 0.4
	cfg.Unison = 2
	cfg.Detune = 4
	cfg.Spread = 0.6
	cfg.Filter = LowPass
	cfg.Cutoff = 3000
	cfg.KeyTrack = 0.5
	cfg.FilterEnv = rcEnv(1, 150, 0, 100)
	cfg.AmpEnv = rcEnv(1, 700, 0, 300)
	route(&cfg, 0, modmatrix.FilterEnv, "position", 0.3)
	route(&cfg, 1, modmatrix.Velocity, "position", 0.3)
	route(&cfg, 2, modmatrix.Key, "level", -0.2)
	route(&cfg, 3, modmatrix.Random, "oscBPosition", 0.5)
	route(&cfg, 4, modmatrix.Wheel, "warp", 0.6)
	cfg.Level = 1.4552 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// VectorPadPreset is a wide pad that drifts between the four basic shapes: the first LFO (0.17 Hz) swings the position over the sine,
// the triangle, the sawtooth and the square and back (slot 1, +0.7), the second (0.11 Hz) swings oscillator B the other way (slot 2,
// -0.6), the wheel quickens the first (slot 3, wheel to lfo1Rate, +0.5), a random value starts every note somewhere else (slot 4,
// +0.3) and the touch opens the filter (slot 5, +0.3)
func VectorPadPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.5
	cfg.OscBLevel = 0.5
	cfg.OscBPosition = 0.5
	cfg.OscBOctave = 1
	cfg.OscBDetune = 9
	cfg.Unison = 4
	cfg.Detune = 14
	cfg.Spread = 0.9
	cfg.SubLevel = 0.1
	cfg.LFO1Rate = 0.17
	cfg.LFO2Rate = 0.11
	cfg.Filter = LowPass
	cfg.Cutoff = 1800
	cfg.Resonance = 0.12
	cfg.KeyTrack = 0.4
	cfg.AmpEnv = env(1200, 700, 0.9, 2200)
	route(&cfg, 0, modmatrix.LFO1, "position", 0.7)
	route(&cfg, 1, modmatrix.LFO2, "oscBPosition", -0.6)
	route(&cfg, 2, modmatrix.Wheel, "lfo1Rate", 0.5)
	route(&cfg, 3, modmatrix.Random, "position", 0.3)
	route(&cfg, 4, modmatrix.Velocity, "cutoff", 0.3)
	cfg.Level = 0.4008 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}
