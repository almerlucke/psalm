package subtractive

import (
	"github.com/almerlucke/psalm/blocks/filters/ladder"
	"github.com/almerlucke/psalm/blocks/modmatrix"
	"github.com/almerlucke/psalm/blocks/oscillators/blosc"
)

// The presets of this file use an LFO as a unipolar source (a slot with Unipolar: the LFO is taken as 0 to 1, so the setting is only
// moved one way from where it is set: a filter that only opens, a width that only grows, a level that only dips).

func init() {
	Presets["unipolarWah"] = UnipolarWahPreset
	Presets["unipolarDip"] = UnipolarDipPreset
	Presets["unipolarSweep"] = UnipolarSweepPreset
}

// UnipolarWahPreset is a wah on two saws: the filter rests dark at its cutoff and the LFO only opens it (up to two octaves), never
// below; the wheel speeds the wah up, the velocity and the key brighten it
func UnipolarWahPreset() Config {
	cfg := DefaultConfig()
	cfg.Osc1Waveform = blosc.Sawtooth
	cfg.Osc2Waveform = blosc.Sawtooth
	cfg.Osc2Detune = 0.08
	cfg.Osc1Level = 0.5
	cfg.Osc2Level = 0.4
	cfg.Unison = 2
	cfg.UnisonDetune = 10
	cfg.FilterType = FilterLadder
	cfg.LadderMode = ladder.LowPass24
	cfg.Cutoff = 280
	cfg.Resonance = 0.4
	cfg.KeyTrack = 0.5
	cfg.AmpEnv = adsrEnv(5, 250, 0.85, 220)
	cfg.LFO1 = LFOConfig{Waveform: LFOSine, Rate: 1.4}
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "cutoff", Amount: 0.35, Unipolar: true}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "lfo1Rate", Amount: 0.3}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "cutoff", Amount: 0.15}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Key, Dest: "cutoff", Amount: 0.1}
	cfg.Level = 0.8140
	return cfg
}

// UnipolarDipPreset is a pad with a tremolo that only dips: the level rests at full and the LFO takes it down (a bipolar LFO would
// swing it above the set level too); the wheel speeds the tremolo, the velocity and the key open the filter
func UnipolarDipPreset() Config {
	cfg := DefaultConfig()
	cfg.Osc1Waveform = blosc.Sawtooth
	cfg.Osc2Waveform = blosc.Triangle
	cfg.Osc2Detune = 0.1
	cfg.Osc1Level = 0.4
	cfg.Osc2Level = 0.35
	cfg.Unison = 3
	cfg.UnisonDetune = 14
	cfg.FilterType = FilterLadder
	cfg.LadderMode = ladder.LowPass24
	cfg.Cutoff = 1800
	cfg.Resonance = 0.15
	cfg.KeyTrack = 0.5
	cfg.AmpEnv = adsrEnv(600, 400, 0.9, 900)
	cfg.LFO2 = LFOConfig{Waveform: LFOSine, Rate: 4.5}
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "level", Amount: -0.45, Unipolar: true}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "lfo2Rate", Amount: 0.3}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "cutoff", Amount: 0.2}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Key, Dest: "cutoff", Amount: 0.15}
	cfg.Level = 1.1662
	return cfg
}

// UnipolarSweepPreset is a pulse that sweeps from a thin pulse towards a square: the pulse width rests narrow and the LFO only
// widens it, so it stays under the square; the wheel opens the filter, the velocity and the key follow
func UnipolarSweepPreset() Config {
	cfg := DefaultConfig()
	cfg.Osc1Waveform = blosc.Rectangle
	cfg.Osc2Waveform = blosc.Rectangle
	cfg.Osc2Detune = 0.06
	cfg.PulseWidth = 0.08
	cfg.Osc1Level = 0.5
	cfg.Osc2Level = 0.4
	cfg.FilterType = FilterLadder
	cfg.LadderMode = ladder.LowPass24
	cfg.Cutoff = 900
	cfg.Resonance = 0.2
	cfg.KeyTrack = 0.5
	cfg.AmpEnv = adsrEnv(15, 300, 0.85, 400)
	cfg.LFO1 = LFOConfig{Waveform: LFOSine, Rate: 0.35}
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "pulseWidth", Amount: 0.9, Unipolar: true}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "cutoff", Amount: 0.25}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "cutoff", Amount: 0.2}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Key, Dest: "cutoff", Amount: 0.15}
	cfg.Level = 0.6384
	return cfg
}
