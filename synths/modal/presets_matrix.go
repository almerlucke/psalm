package modal

import (
	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm/blocks/modmatrix"
	"github.com/almerlucke/psalm/blocks/voicefilter"
)

// The presets of this file lean on the modulation matrix (four slots or more, from three or more sources: the velocity, the key,
// the wheel, a random value a note, the amplitude and filter envelopes, the LFOs, a cabled value). In this synth the amplitude
// envelope is the ring itself (1 at the strike, falling with the decay), the filter envelope is that of the filter after the
// modes (so a preset that reads it has the filter on), and the decay, hardness, position, beat, noise, inharmonicity and high
// damping are worked out when the note is struck, from the velocity, key, random value, wheel and cabled values.

func init() {
	for name, f := range map[string]func() Config{
		"mxGlassSwell":  GlassSwellPreset,
		"mxBowlDrone":   BowlDronePreset,
		"mxRainMarimba": RainMarimbaPreset,
		"mxBellBloom":   BellBloomPreset,
		"mxWahKalimba":  WahKalimbaPreset,
		"mxWobblePan":   WobblePanPreset,
		"mxGongBreath":  GongBreathPreset,
		"mxCabledVibes": CabledVibesPreset,
	} {
		Presets[name] = f
	}
}

// GlassSwellPreset is a bowed glass pad: a slow LFO 1 (0.3 Hz), taken as unipolar, only opens the low pass (up to 0.5 x 6 = 3 octaves
// over where it is set), LFO 2 (0.17 Hz), also unipolar, only dips the level (by up to 0.3), the wheel presses the bow harder (hardness), the velocity
// opens the filter further, a random value a note moves the pitch by a few cents and the key shortens the ring of the high notes
func GlassSwellPreset() Config {
	c := GlassHarmonica()
	c.Decay, c.LFORate, c.LFO2Rate = 6, 0.3, 0.17
	c.Hardness = 0.3
	c.Filter = voicefilter.Config{Type: voicefilter.LowPass, Cutoff: 450, Resonance: 0.25, EnvAmount: 1.2, KeyTrack: 0.5,
		Env: *adsr.NewSetting(1.0, 900.0, 0.5, 600.0, 1.0, 600.0)}
	c.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "cutoff", Amount: 0.5, Unipolar: true}
	c.Mods[1] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "level", Amount: -0.3, Unipolar: true}
	c.Mods[2] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "hardness", Amount: 0.5}
	c.Mods[3] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "cutoff", Amount: 0.15}
	c.Mods[4] = modmatrix.Slot{Src: modmatrix.Random, Dest: "pitch", Amount: 0.004}
	c.Mods[5] = modmatrix.Slot{Src: modmatrix.Key, Dest: "decay", Amount: -0.4}
	c.Level = 1.176
	return c
}

// BowlDronePreset is a bowed singing bowl that does not hold still: LFO 1 (0.21 Hz) sways the pitch by a few cents (0.006 x 12 semitones),
// LFO 2 (0.11 Hz) swells the resonance of a low pass (0.35), the wheel brings in the tremolo, the velocity widens the beat of the
// pairs of modes (0.5 x 0.02), a random value a note moves where the bowl is struck and the key lengthens the low notes
func BowlDronePreset() Config {
	c := BowedBowl()
	c.Decay, c.LFORate, c.LFO2Rate = 14, 0.21, 0.11
	c.Filter = voicefilter.Config{Type: voicefilter.LowPass, Cutoff: 2500, Resonance: 0.3, EnvAmount: 0.5, KeyTrack: 1,
		Env: *adsr.NewSetting(1.0, 1500.0, 0.6, 800.0, 1.0, 800.0)}
	c.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "pitch", Amount: 0.006}
	c.Mods[1] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "resonance", Amount: 0.35}
	c.Mods[2] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "tremoloDepth", Amount: 0.8}
	c.Mods[3] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "beat", Amount: 0.5}
	c.Mods[4] = modmatrix.Slot{Src: modmatrix.Random, Dest: "position", Amount: 0.3}
	c.Mods[5] = modmatrix.Slot{Src: modmatrix.Key, Dest: "decay", Amount: -0.5}
	c.Level = 0.841
	return c
}

// RainMarimbaPreset is a marimba of droplets: the amplitude envelope bends the pitch (0.04 x 12 semitones sharp at the strike, settling as the
// note rings), the velocity hardens the mallet, the key shortens the high notes, a random value a note moves the strike
// along the bar and the wheel brings in a tremolo
func RainMarimbaPreset() Config {
	c := Marimba()
	c.Decay, c.Hardness, c.Resonator = 1.3, 0.35, 0.5
	c.Mods[0] = modmatrix.Slot{Src: modmatrix.AmpEnv, Dest: "pitch", Amount: 0.04}
	c.Mods[1] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "hardness", Amount: 0.6}
	c.Mods[2] = modmatrix.Slot{Src: modmatrix.Key, Dest: "decay", Amount: -0.7}
	c.Mods[3] = modmatrix.Slot{Src: modmatrix.Random, Dest: "position", Amount: 0.25}
	c.Mods[4] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "tremoloDepth", Amount: 0.9}
	c.Level = 0.3716
	return c
}

// BellBloomPreset is a tubular bell whose partials stretch with the wheel (inharmonicity, 0 to 0.5), the velocity hardens and
// roughens the strike (hardness and noise), a random value a note widens the beat of the pairs and the key shortens the
// ring of the high bells; the amplitude envelope takes up to 0.1 off the level at the strike (it adds back as the ring falls), so the ring blooms after the strike
func BellBloomPreset() Config {
	c := TubularBells()
	c.Decay, c.Hardness, c.Beat, c.Noise, c.Position, c.Inharmonicity, c.Release = 6, 0.2, 0.002, 0.15, 0.3, 0.3, 2
	c.Mods[0] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "inharmonicity", Amount: 0.5}
	c.Mods[1] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "hardness", Amount: 0.5}
	c.Mods[2] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "noise", Amount: 0.4}
	c.Mods[3] = modmatrix.Slot{Src: modmatrix.Random, Dest: "beat", Amount: 0.5}
	c.Mods[4] = modmatrix.Slot{Src: modmatrix.Key, Dest: "decay", Amount: -0.6}
	c.Mods[5] = modmatrix.Slot{Src: modmatrix.AmpEnv, Dest: "level", Amount: -0.1}
	c.Level = 0.45
	return c
}

// WahKalimbaPreset is a thumb piano through a resonant ladder: the amplitude envelope closes the cutoff as the note dies (0.5 x 6 octaves),
// the filter envelope pushes the resonance (0.4), the wheel and the velocity open the cutoff (0.5 and 0.2) and the key
// shortens the ring of the high tines
func WahKalimbaPreset() Config {
	c := Kalimba()
	c.Decay = 2.2
	c.Filter = voicefilter.Config{Type: voicefilter.Ladder24, Cutoff: 500, Resonance: 0.35, EnvAmount: 2.5, KeyTrack: 0.6,
		Env: *adsr.NewSetting(1.0, 350.0, 0.1, 200.0, 1.0, 200.0)}
	c.Mods[0] = modmatrix.Slot{Src: modmatrix.AmpEnv, Dest: "cutoff", Amount: 0.5}
	c.Mods[1] = modmatrix.Slot{Src: modmatrix.FilterEnv, Dest: "resonance", Amount: 0.4}
	c.Mods[2] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "cutoff", Amount: 0.5}
	c.Mods[3] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "cutoff", Amount: 0.2}
	c.Mods[4] = modmatrix.Slot{Src: modmatrix.Key, Dest: "decay", Amount: -0.5}
	c.Level = 0.9937
	return c
}

// WobblePanPreset is a steel pan on a rocking boat: LFO 1 (4.5 Hz) swings the pitch by 0.03 x 12 = 0.36 semitones either way, LFO 2 (0.7 Hz)
// swings the tremolo depth (0.6), the velocity hardens the sticks, a random value a note moves the strike, and the wheel adds noise
func WobblePanPreset() Config {
	c := SteelPanSoft()
	c.Decay, c.Tremolo, c.TremoloDepth, c.LFORate, c.LFO2Rate = 4, 5, 0.1, 4.5, 0.7
	c.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "pitch", Amount: 0.03}
	c.Mods[1] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "tremoloDepth", Amount: 0.6}
	c.Mods[2] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "hardness", Amount: 0.5}
	c.Mods[3] = modmatrix.Slot{Src: modmatrix.Random, Dest: "position", Amount: 0.2}
	c.Mods[4] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "noise", Amount: 0.5}
	c.Level = 0.6886
	return c
}

// GongBreathPreset is a gong that breathes through a low pass: LFO 1 (0.4 Hz), taken as unipolar, only opens the cutoff (up to 0.25 x 6 = 1.5
// octaves), the filter envelope (it rises in 20 ms, holds while the note is held and falls over 1.5 s once it ends) opens it further (0.2 x 6 octaves), the wheel lengthens the ring (to twice as long at 1),
// the velocity moves where it is struck and lessens the high damping, the key darkens the high notes (the cutoff)
func GongBreathPreset() Config {
	c := Gong()
	c.Decay, c.LFORate, c.Nonlinearity = 5, 0.4, 0
	c.Filter = voicefilter.Config{Type: voicefilter.LowPass, Cutoff: 400, Resonance: 0.2, EnvAmount: 1, KeyTrack: 0.3,
		Env: *adsr.NewSetting(1.0, 20.0, 1.0, 1500.0, 1.0, 1500.0)}
	c.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "cutoff", Amount: 0.25, Unipolar: true}
	c.Mods[1] = modmatrix.Slot{Src: modmatrix.FilterEnv, Dest: "cutoff", Amount: 0.2}
	c.Mods[2] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "decay", Amount: 0.5}
	c.Mods[3] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "position", Amount: 0.3}
	c.Mods[4] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "highDamping", Amount: -0.2}
	c.Mods[5] = modmatrix.Slot{Src: modmatrix.Key, Dest: "cutoff", Amount: -0.15}
	c.Level = 0.4398
	return c
}

// CabledVibesPreset is a vibraphone that two cabled values play (InExt1 hardens the mallet and InExt2 moves where it is struck, both
// at 0.4 to begin with): the velocity deepens the tremolo, LFO 1 (2.5 Hz) adds a shiver to the level (0.1) and a random value a
// note moves the pitch by a few cents
func CabledVibesPreset() Config {
	c := Vibraphone()
	c.Decay, c.Hardness, c.Position, c.Tremolo, c.TremoloDepth, c.LFORate, c.Resonator, c.Release = 1.5, 0.5, 0.06, 7, 0.5, 2.5, 0, 0.15
	c.Ext = [modmatrix.Exts]float64{0.4, 0.4, 0, 0}
	c.Mods[0] = modmatrix.Slot{Src: modmatrix.Ext1, Dest: "hardness", Amount: 0.8}
	c.Mods[1] = modmatrix.Slot{Src: modmatrix.Ext2, Dest: "position", Amount: 0.4}
	c.Mods[2] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "tremoloDepth", Amount: 0.5}
	c.Mods[3] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "level", Amount: 0.1}
	c.Mods[4] = modmatrix.Slot{Src: modmatrix.Random, Dest: "pitch", Amount: 0.004}
	c.Level = 3.38
	return c
}
