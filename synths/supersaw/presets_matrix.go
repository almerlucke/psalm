package supersaw

import (
	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// The presets of this file lean on the modulation matrix (three or more slots, from different sources: the velocity, the key, the
// wheel, a random value a note, the envelopes, the LFOs, a cabled value) and, where an analog envelope would fall away fast and then
// linger, on envelopes that follow an RC curve (rcEnv).

// rcEnv is env on an RC curve
func rcEnv(attack, decay, sustain, release float64) adsr.Setting {
	e := env(attack, decay, sustain, release)
	e.Curve = adsr.Exponential
	return e
}

// slots fills the first slots of a matrix
func slots(s ...modmatrix.Slot) (m [modmatrix.Slots]modmatrix.Slot) {
	copy(m[:], s)
	return
}

func init() {
	for name, f := range map[string]func() Config{
		"rcStabSaw":     RCStabSaw,
		"rcPluckSaw":    RCPluckSaw,
		"rcBassSaw":     RCBassSaw,
		"wheelWall":     WheelWall,
		"breathStrings": BreathStrings,
		"touchBrass":    TouchBrass,
		"randomArp":     RandomArp,
		"cabledSaw":     CabledSaw,
		"gateSaw":       GateSaw,
		"swellLead":     SwellLead,
		"keyChoir":      KeyChoir,
	} {
		Presets[name] = f
	}
}

// RCStabSaw is a trance stab on RC envelopes: the filter snaps shut and lingers, the velocity opens it and widens the saws, the
// key keeps the high chords from getting harsh, the wheel pulls the saws apart
func RCStabSaw() Config {
	return Config{Detune: 0.3, Mix: 0.7, Stereo: 0.9, HighPass: true, Cutoff: 600, Resonance: 0.15, FilterEnvAmount: 3.2, KeyTrack: 0.7,
		FilterEnv: rcEnv(2, 380, 0.05, 220), AmpEnv: rcEnv(2, 560, 0.1, 260), Level: 1.2353,
		Mods: slots(mod(modmatrix.Velocity, "cutoff", 0.2), mod(modmatrix.Velocity, "detune", 0.2), mod(modmatrix.Key, "cutoff", -0.12),
			mod(modmatrix.Wheel, "detune", 0.3))}
}

// RCPluckSaw is a pluck of saws: a short RC envelope, a sub that follows the touch, a random hair of detune a note
func RCPluckSaw() Config {
	return Config{Detune: 0.15, Mix: 0.6, Stereo: 0.7, Sub: 0.2, HighPass: true, Cutoff: 500, Resonance: 0.25, FilterEnvAmount: 3, KeyTrack: 0.6,
		FilterEnv: rcEnv(1, 260, 0, 140), AmpEnv: rcEnv(1, 480, 0, 200), Ensemble: 0.2, Level: 0.7606,
		Mods: slots(mod(modmatrix.Velocity, "cutoff", 0.25), mod(modmatrix.Velocity, "sub", 0.3), mod(modmatrix.Random, "detune", 0.05),
			mod(modmatrix.Key, "resonance", -0.2))}
}

// RCBassSaw is a unison bass that thumps: an RC filter envelope, the sub, the velocity and the wheel push the cutoff and the
// resonance
func RCBassSaw() Config {
	return Config{Detune: 0.1, Mix: 0.5, Stereo: 0.3, Sub: 0.5, Cutoff: 220, Resonance: 0.3, FilterEnvAmount: 3.4, KeyTrack: 0.4,
		FilterEnv: rcEnv(1, 240, 0.1, 120), AmpEnv: rcEnv(1, 380, 0.5, 140), Level: 0.7862,
		Mods: slots(mod(modmatrix.Velocity, "cutoff", 0.2), mod(modmatrix.Wheel, "resonance", 0.4), mod(modmatrix.Key, "sub", -0.3),
			mod(modmatrix.AmpEnv, "detune", 0.1))}
}

// WheelWall is a wall of saws the wheel opens: from a tight unison to a wide smear, with the filter and the ensemble following it
func WheelWall() Config {
	return Config{Saws: 12, Detune: 0.1, Mix: 0.8, Stereo: 1, HighPass: true, Cutoff: 1400, Resonance: 0.1, FilterEnvAmount: 1.4, KeyTrack: 0.6,
		FilterEnv: env(900, 1500, 0.6, 1800), AmpEnv: env(500, 600, 0.9, 1800), Ensemble: 0.3, Level: 0.8513,
		Mods: slots(mod(modmatrix.Wheel, "detune", 0.8), mod(modmatrix.Wheel, "cutoff", 0.3), mod(modmatrix.Wheel, "ensemble", 0.6),
			mod(modmatrix.Velocity, "level", 0.2), mod(modmatrix.Key, "stereo", 0.2))}
}

// BreathStrings is a string machine that breathes: a slow triangle moves the ensemble and the cutoff, a random value a note the
// detune, the velocity the swell
func BreathStrings() Config {
	return Config{Saws: 5, Detune: 0.24, Mix: 0.4, Stereo: 0.9, Sub: 0.1, HighPass: true, Cutoff: 1500, Resonance: 0.2, FilterEnvAmount: 0.8, KeyTrack: 0.5,
		FilterEnv: env(1100, 900, 0.7, 900), AmpEnv: env(1000, 600, 0.95, 1400), Ensemble: 0.7, EnsembleRate: 0.35, LFO2Rate: 0.2, LFO2Shape: 1, Level: 0.5544,
		Mods: slots(mod(modmatrix.LFO2, "ensemble", 0.25), mod(modmatrix.LFO2, "cutoff", 0.25), mod(modmatrix.Random, "detune", 0.1),
			mod(modmatrix.Velocity, "level", 0.15))}
}

// TouchBrass is a brass of saws that the touch plays: a soft note is dark and narrow, a hard one blares open and wide; a vibrato from the second LFO, and the wheel adds resonance
func TouchBrass() Config {
	return Config{Detune: 0.08, Mix: 0.6, Stereo: 0.6, HighPass: true, Cutoff: 500, Resonance: 0.12, FilterEnvAmount: 2.4, KeyTrack: 0.7,
		FilterEnv: rcEnv(80, 380, 0.5, 220), AmpEnv: env(60, 300, 0.85, 220), Glide: 0.02, LFO2Rate: 5.3, Level: 0.8182,
		Mods: slots(mod(modmatrix.Velocity, "cutoff", 0.45), mod(modmatrix.Velocity, "detune", 0.25), mod(modmatrix.Velocity, "resonance", 0.2),
			mod(modmatrix.LFO2, "pitch", 0.012), mod(modmatrix.Wheel, "resonance", 0.3))}
}

// RandomArp is an arpeggio pluck that never plays a note the same way: a random value a note moves the detune, the cutoff and the
// stereo spread
func RandomArp() Config {
	return Config{Detune: 0.2, Mix: 0.6, Stereo: 0.8, HighPass: true, Cutoff: 900, Resonance: 0.3, FilterEnvAmount: 2.6, KeyTrack: 0.6,
		FilterEnv: rcEnv(1, 220, 0, 120), AmpEnv: rcEnv(1, 340, 0, 160), Ensemble: 0.15, Level: 0.7382,
		Mods: slots(mod(modmatrix.Random, "detune", 0.3), mod(modmatrix.Random, "cutoff", 0.1), mod(modmatrix.Random, "stereo", 0.3),
			mod(modmatrix.Velocity, "cutoff", 0.15), mod(modmatrix.Wheel, "ensemble", 0.5))}
}

// CabledSaw is a supersaw made for cables: the detune, the mix, the cutoff and the resonance are moved by the four cabled values
// (InExt1 to InExt4 in the patcher), a script, an LFO or a sequence
func CabledSaw() Config {
	return Config{Detune: 0.1, Mix: 0.4, Stereo: 0.8, HighPass: true, Cutoff: 900, Resonance: 0.1, FilterEnvAmount: 1.2, KeyTrack: 0.6,
		FilterEnv: env(10, 500, 0.7, 400), AmpEnv: env(10, 300, 0.9, 400), Level: 0.8164, Ext: [modmatrix.Exts]float64{0.3, 0.3, 0.4, 0.1},
		Mods: slots(mod(modmatrix.Ext1, "detune", 1), mod(modmatrix.Ext2, "mix", 0.8), mod(modmatrix.Ext3, "cutoff", 0.6),
			mod(modmatrix.Ext4, "resonance", 0.8), mod(modmatrix.Velocity, "cutoff", 0.15))}
}

// GateSaw is a gated pad: a fast LFO chops the level, the wheel opens the filter and brings in the ensemble, the velocity widens the saws
func GateSaw() Config {
	return Config{Detune: 0.35, Mix: 0.7, Stereo: 1, HighPass: true, Cutoff: 1800, Resonance: 0.15, FilterEnvAmount: 1, KeyTrack: 0.7,
		FilterEnv: env(15, 500, 0.7, 300), AmpEnv: env(10, 200, 1, 260), LFO2Rate: 8, Level: 0.4514,
		Mods: slots(mod(modmatrix.LFO2, "level", 0.4), mod(modmatrix.Wheel, "ensemble", 0.4), mod(modmatrix.Wheel, "cutoff", 0.25),
			mod(modmatrix.Velocity, "detune", 0.2))}
}

// SwellLead is a lead on RC envelopes with a vibrato from the second LFO: the wheel bends it up a little and widens the saws, the
// velocity sharpens the resonance
func SwellLead() Config {
	return Config{Detune: 0.25, Mix: 0.7, Stereo: 0.8, HighPass: true, Cutoff: 1800, Resonance: 0.15, FilterEnvAmount: 1.6, KeyTrack: 0.8,
		Velocity: 0.6, FilterEnv: rcEnv(4, 420, 0.5, 260), AmpEnv: rcEnv(4, 250, 0.9, 300), Glide: 0.05, Ensemble: 0.2, LFO2Rate: 5.5, Level: 0.7625,
		Mods: slots(mod(modmatrix.Wheel, "pitch", 0.02), mod(modmatrix.Wheel, "detune", 0.25), mod(modmatrix.LFO2, "pitch", 0.012),
			mod(modmatrix.Velocity, "resonance", 0.15))}
}

// KeyChoir is a choir of saws whose colour follows the key: dark and wide low, bright and tight high, with a slow ensemble
func KeyChoir() Config {
	return Config{Saws: 5, Detune: 0.45, Mix: 0.5, Stereo: 1, HPCutoff: 200, Cutoff: 900, Resonance: 0.25, FilterEnvAmount: 1.4, KeyTrack: 0.3,
		FilterEnv: env(1100, 1400, 0.6, 1600), AmpEnv: env(900, 700, 0.9, 2000), Ensemble: 1, EnsembleRate: 0.28, Level: 0.7267,
		Mods: slots(mod(modmatrix.Key, "cutoff", 0.4), mod(modmatrix.Key, "detune", -0.25), mod(modmatrix.Random, "ensemble", 0.1),
			mod(modmatrix.Velocity, "cutoff", 0.15))}
}
