package wavetable

import (
	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// The presets of this file lean on the modulation matrix (three or more slots, from different sources: the velocity, the key, the
// wheel, a random value a note, the envelopes, the LFOs, a cabled value) and, where an analog envelope would fall away fast and then
// linger, on envelopes that follow an RC curve (rcEnv). Dests are moved by amount x span: the position, the warp, the spread, the sub
// and the levels by the setting itself, the cutoff by octaves (6 at full), the pitch by semitones (24), the detunes by cents (100)
// and the LFO rates by three octaves.

func init() {
	for name, f := range map[string]func(*Table) Config{
		"rcGlassPing":  RCGlassPingPreset,
		"rcMalletBell": RCMalletBellPreset,
		"rcThump":      RCThumpPreset,
		"rcRandomArp":  RCRandomArpPreset,
		"wheelMorph":   WheelMorphPreset,
		"cabledTable":  CabledTablePreset,
	} {
		Presets[name] = f
	}
}

// rcEnv is an envelope that follows an RC curve: attack, decay, sustain level, release (milliseconds)
func rcEnv(attack, decay, sustain, release float64) adsr.Setting {
	e := env(attack, decay, sustain, release)
	e.Curve = adsr.Exponential
	return e
}

// RCGlassPingPreset is a glassy pluck on RC envelopes: a sine at the pitch folds the phase and the filter envelope takes the fold
// away as the ping dies (slot 1, filter envelope to the warp), the velocity opens the filter (slot 2) and the key closes it for the
// high notes (slot 3), the wheel moves the position through the table (slot 4)
func RCGlassPingPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.25
	cfg.WarpMode = WarpFMSine
	cfg.Warp = 0.03
	cfg.Oversample = 2 // the FM of the warp folds back at a high note
	cfg.Filter = LowPass
	cfg.Cutoff = 1500
	cfg.Resonance = 0.2
	cfg.KeyTrack = 0.6
	cfg.FilterEnvAmount = 2
	cfg.FilterEnv = rcEnv(1, 260, 0, 120)
	cfg.AmpEnv = rcEnv(1, 700, 0, 260)
	route(&cfg, 0, modmatrix.FilterEnv, "warp", 0.3)
	route(&cfg, 1, modmatrix.Velocity, "cutoff", 0.25)
	route(&cfg, 2, modmatrix.Key, "cutoff", -0.15)
	route(&cfg, 3, modmatrix.Wheel, "position", 0.5)
	cfg.Level = 1.0300 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// RCMalletBellPreset is a mallet and a bell in one: a second oscillator an octave and a fifth up rings inharmonically and the RC
// filter envelope throws its level up at the strike and lets it sink (slot 1, filter envelope to level b), the velocity turns it up
// (slot 2), a random value a note detunes it by a few cents (slot 3), the wheel moves the position of it (slot 4)
func RCMalletBellPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.05
	cfg.OscBLevel = 0.15
	cfg.OscBOctave = 1
	cfg.OscBSemi = 7
	cfg.OscBPosition = 0.1
	cfg.Filter = LowPass
	cfg.Cutoff = 6000
	cfg.KeyTrack = 0.5
	cfg.FilterEnv = rcEnv(1, 380, 0, 200)
	cfg.AmpEnv = rcEnv(1, 1500, 0, 500)
	route(&cfg, 0, modmatrix.FilterEnv, "oscBLevel", 0.7)
	route(&cfg, 1, modmatrix.Velocity, "oscBLevel", 0.2)
	route(&cfg, 2, modmatrix.Random, "oscBDetune", 0.1)
	route(&cfg, 3, modmatrix.Wheel, "oscBPosition", 0.6)
	cfg.Level = 0.7400 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// RCThumpPreset is a kick-bass thump on RC envelopes: the filter envelope drops the pitch from fourteen semitones up (slot 1, filter
// envelope to pitch), the velocity brings the fold of the phase in at the click (slot 2) and the sub up (slot 3), the wheel
// lengthens the fall by opening the cutoff (slot 4)
func RCThumpPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0
	cfg.Unison = 1
	cfg.SubLevel = 0.3
	cfg.WarpMode = WarpFMSine
	cfg.Warp = 0
	cfg.Oversample = 1
	cfg.Filter = LowPass
	cfg.Cutoff = 250
	cfg.Resonance = 0.15
	cfg.KeyTrack = 0.3
	cfg.FilterEnv = rcEnv(1, 120, 0, 60)
	cfg.AmpEnv = rcEnv(1, 420, 0, 120)
	route(&cfg, 0, modmatrix.FilterEnv, "pitch", 0.6)
	route(&cfg, 1, modmatrix.Velocity, "warp", 0.2)
	route(&cfg, 2, modmatrix.Velocity, "subLevel", 0.3)
	route(&cfg, 3, modmatrix.Wheel, "cutoff", 0.4)
	cfg.Level = 1.7300 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// RCRandomArpPreset is an arpeggio pluck that never plays a note the same way: a random value a note picks the position (slot 1) and
// the position of the second oscillator (slot 2), the RC filter envelope bends the phase (slot 3) and the velocity opens the filter
// (slot 4)
func RCRandomArpPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.4
	cfg.Unison = 2
	cfg.Detune = 8
	cfg.OscBLevel = 0.35
	cfg.OscBOctave = 1
	cfg.OscBPosition = 0.5
	cfg.WarpMode = WarpMirror
	cfg.Oversample = 1
	cfg.Filter = LowPass
	cfg.Cutoff = 900
	cfg.Resonance = 0.3
	cfg.FilterEnvAmount = 2.5
	cfg.KeyTrack = 0.7
	cfg.FilterEnv = rcEnv(1, 200, 0, 90)
	cfg.AmpEnv = rcEnv(1, 300, 0, 110)
	route(&cfg, 0, modmatrix.Random, "position", 0.4)
	route(&cfg, 1, modmatrix.Random, "oscBPosition", 0.4)
	route(&cfg, 2, modmatrix.FilterEnv, "warp", 0.25)
	route(&cfg, 3, modmatrix.Velocity, "cutoff", 0.2)
	cfg.Level = 0.8300 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// WheelMorphPreset is a pad the wheel plays: it moves the position through the table (slot 1), opens the filter (slot 2) and spreads
// the unison over the stereo field and the cents (slots 3 and 4); a slow LFO breathes the level of the second oscillator (slot 5) and
// the velocity turns the pad up (slot 6)
func WheelMorphPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.1
	cfg.Unison = 5
	cfg.Detune = 6
	cfg.Spread = 0.3
	cfg.SubLevel = 0.15
	cfg.OscBLevel = 0.3
	cfg.OscBOctave = -1
	cfg.OscBPosition = 0.6
	cfg.LFO1Rate = 0.15
	cfg.Filter = LowPass
	cfg.Cutoff = 700
	cfg.Resonance = 0.15
	cfg.FilterEnvAmount = 1
	cfg.KeyTrack = 0.6
	cfg.FilterEnv = env(1200, 1500, 0.6, 1500)
	cfg.AmpEnv = env(900, 600, 0.9, 1800)
	route(&cfg, 0, modmatrix.Wheel, "position", 0.8)
	route(&cfg, 1, modmatrix.Wheel, "cutoff", 0.5)
	route(&cfg, 2, modmatrix.Wheel, "spread", 0.6)
	route(&cfg, 3, modmatrix.Wheel, "detune", 0.2)
	route(&cfg, 4, modmatrix.LFO1, "oscBLevel", 0.15)
	route(&cfg, 5, modmatrix.Velocity, "level", 0.2)
	cfg.Level = 0.2700 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// CabledTablePreset is a voice made for cables: the position, the warp, the cutoff and the level of the second oscillator are moved by
// the four cabled values (InExt1 to InExt4 in the patcher: a script, an LFO or a sequence), slots 1 to 4; the velocity opens the
// filter (slot 5)
func CabledTablePreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.2
	cfg.Unison = 3
	cfg.Detune = 12
	cfg.WarpMode = WarpBendUp
	cfg.Warp = 0.1
	cfg.OscBLevel = 0.2
	cfg.OscBOctave = 1
	cfg.OscBPosition = 0.7
	cfg.Filter = LowPass
	cfg.Cutoff = 900
	cfg.Resonance = 0.2
	cfg.KeyTrack = 0.6
	cfg.FilterEnv = env(10, 500, 0.7, 400)
	cfg.AmpEnv = env(10, 300, 0.9, 400)
	cfg.Ext = [modmatrix.Exts]float64{0.3, 0.3, 0.4, 0.1}
	route(&cfg, 0, modmatrix.Ext1, "position", 0.8)
	route(&cfg, 1, modmatrix.Ext2, "warp", 0.6)
	route(&cfg, 2, modmatrix.Ext3, "cutoff", 0.5)
	route(&cfg, 3, modmatrix.Ext4, "oscBLevel", 0.8)
	route(&cfg, 4, modmatrix.Velocity, "cutoff", 0.15)
	cfg.Level = 0.4250 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}
