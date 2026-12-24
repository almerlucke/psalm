package wavetable

import "github.com/almerlucke/psalm/blocks/modmatrix"

// The presets of this file use an LFO as a unipolar source (a slot with Unipolar: the LFO is taken as 0 to 1, so a setting is only
// moved one way from where it is set).

func init() {
	Presets["unipolarBloom"] = UnipolarBloomPreset
	Presets["unipolarGrind"] = UnipolarGrindPreset
}

// UnipolarBloomPreset is a pad that blooms: the position rests at the start of the table and the first LFO only moves it on (slot
// 1, unipolar: it never goes back past where it is set); the wheel quickens the LFO (slot 2), the velocity (slot 3) and the key (slot
// 4) open the filter
func UnipolarBloomPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.05
	cfg.Unison = 4
	cfg.Detune = 14
	cfg.SubLevel = 0.1
	cfg.LFO1Rate = 0.25
	cfg.Filter = LowPass
	cfg.Cutoff = 1100
	cfg.Resonance = 0.15
	cfg.KeyTrack = 0.5
	cfg.FilterEnvAmount = 0.8
	cfg.FilterEnv = env(1000, 1200, 0.7, 1500)
	cfg.AmpEnv = env(700, 500, 0.9, 1600)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "position", Amount: 0.9, Unipolar: true}
	route(&cfg, 1, modmatrix.Wheel, "lfo1Rate", 0.3)
	route(&cfg, 2, modmatrix.Velocity, "cutoff", 0.2)
	route(&cfg, 3, modmatrix.Key, "cutoff", 0.15)
	cfg.Level = 0.4900 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// UnipolarGrindPreset is a bass that grinds: a synced oscillator rests nearly in tune and the second LFO only drives the sync up from
// there (slot 1, unipolar: a bipolar LFO would swing it under the set amount too); the wheel quickens it (slot 2), the velocity
// pushes the sync further (slot 3) and the filter envelope bites at the start (slot 4)
func UnipolarGrindPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.3
	cfg.Unison = 2
	cfg.Detune = 10
	cfg.SubLevel = 0.3
	cfg.WarpMode = WarpSync
	cfg.Warp = 0.05
	cfg.Oversample = 1
	cfg.LFO2Rate = 2.5
	cfg.Filter = LowPass
	cfg.Cutoff = 350
	cfg.Resonance = 0.3
	cfg.FilterEnvAmount = 2
	cfg.KeyTrack = 0.4
	cfg.FilterEnv = env(1, 250, 0.3, 200)
	cfg.AmpEnv = env(3, 200, 0.85, 200)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "warp", Amount: 0.8, Unipolar: true}
	route(&cfg, 1, modmatrix.Wheel, "lfo2Rate", 0.3)
	route(&cfg, 2, modmatrix.Velocity, "warp", 0.15)
	route(&cfg, 3, modmatrix.FilterEnv, "cutoff", 0.2)
	cfg.Level = 0.7800 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}
