package organ

import (
	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm/blocks/modmatrix"
	"github.com/almerlucke/psalm/blocks/voicefilter"
)

// The presets of this file lean on the modulation matrix (three or more slots, from different sources). The organ feeds the matrix
// the velocity and the key of the last key down, a random value for each note, the mod wheel, the amplitude (AmpEnv) and the filter
// envelope, LFO 1 (a sine at the speed of the vibrato scanner, VibratoHz, running even with the vibrato off), LFO 2 (a sine at
// LFO2Rate) and the four cabled values. Two of them take an LFO as a unipolar source.

func init() {
	for name, f := range matrixPresets {
		Presets[name] = f
	}
}

// matrixPresets are the registrations of presets_matrix.go
var matrixPresets = map[string]func() Config{
	"dippingTremolo": DippingTremolo,
	"openingWah":     OpeningWah,
	"touchLead":      TouchLead,
	"driftChoir":     DriftChoir,
	"punchPerc":      PunchPerc,
	"pedalSwell":     PedalSwell,
	"keyGrowl":       KeyGrowl,
	"cabledRotor":    CabledRotor,
}

// lowpass is a low pass over the sum of the drawbars, its envelope a given ADSR (milliseconds)
func lowpass(cutoff, res, envAmount, keyTrack float64, a, d, s, r float64) voicefilter.Config {
	return voicefilter.Config{Type: voicefilter.LowPass, Cutoff: cutoff, Resonance: res, EnvAmount: envAmount, KeyTrack: keyTrack,
		Env: *adsr.NewSetting(1.0, a, d, s, 1.0, r)}
}

// DippingTremolo is a full 888888000 pad whose level rests at full and LFO 2 (4.5 Hz, unipolar) only takes it down, never above:
// a tremolo that dips. Slots: 1 LFO 2 unipolar to the level (negative, so it only dips, by up to 1 of the output level, which sits near 1.95); 2 the velocity to the
// click (a harder key clicks more); 3 the key to the tone (higher keys brighter); 4 the wheel to the vibrato depth (the scanner
// comes in); 5 a random value per note to the pitch, a hair (a few cents)
func DippingTremolo() Config {
	return preset("888888000", func(c *Config) {
		c.Click, c.Tone, c.LFO2Rate = 0.3, 0.45, 4.5
		c.Vibrato = C1
		c.Leslie, c.LeslieSpeed = 0.35, 0.3
		c.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "level", Amount: -1, Unipolar: true}
		c.Mods[1] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "click", Amount: 0.4}
		c.Mods[2] = modmatrix.Slot{Src: modmatrix.Key, Dest: "tone", Amount: 0.25}
		c.Mods[3] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "vibratoDepth", Amount: 0.8}
		c.Mods[4] = modmatrix.Slot{Src: modmatrix.Random, Dest: "pitch", Amount: 0.004}
		c.Level = 1.95
	})
}

// OpeningWah is 886400000 through a resonant low pass that rests dark, 300 Hz, while LFO 1 (1.1 Hz) only opens it (unipolar, up to
// three octaves above), a slow wah that never closes below its setting. Slots: 1 LFO 1 unipolar to the cutoff; 2 the wheel to the
// resonance (the wah gets a voice); 3 the velocity to the cutoff (a harder key opens it); 4 the key to the cutoff (higher keys
// brighter, a little)
func OpeningWah() Config {
	return preset("886400000", func(c *Config) {
		c.Click, c.VibratoHz = 0.4, 1.1
		c.Filter = lowpass(300, 0.45, 0, 0.2, 1, 200, 0.9, 200)
		c.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "cutoff", Amount: 0.5, Unipolar: true}
		c.Mods[1] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "resonance", Amount: 0.6}
		c.Mods[2] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "cutoff", Amount: 0.2}
		c.Mods[3] = modmatrix.Slot{Src: modmatrix.Key, Dest: "cutoff", Amount: 0.1}
		c.Level = 1.81
	})
}

// TouchLead is a bright 008888400 lead that answers the hand: the harder the key, the more the preamp drives and the sharper the
// click; the higher the key, the brighter. Slots: 1 the velocity to the drive; 2 the velocity to the click; 3 the key to the tone;
// 4 the wheel to the vibrato depth (a singing vibrato under the thumb); 5 LFO 1 (6 Hz) to the pitch, a slight shimmer of a few
// cents
func TouchLead() Config {
	return preset("008888400", func(c *Config) {
		c.Click, c.VibratoHz, c.Tone = 0.15, 6, 0.55
		c.Leslie, c.LeslieSpeed = 0.5, 0.8
		c.Mods[0] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "drive", Amount: 0.8}
		c.Mods[1] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "click", Amount: 0.6}
		c.Mods[2] = modmatrix.Slot{Src: modmatrix.Key, Dest: "tone", Amount: 0.3}
		c.Mods[3] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "vibratoDepth", Amount: 1}
		c.Mods[4] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "pitch", Amount: 0.003}
		c.Level = 3.44
	})
}

// DriftChoir is a wide 806040302 choir that is never twice the same: every note is a few cents off its pitch and has its own
// click, and the rotors lean in with the wheel. Slots: 1 a random value per note to the pitch (up to 25 cents either way); 2 a
// random value per note to the click; 3 LFO 2 (0.3 Hz) to the leakage, the crosstalk between the wheels breathing; 4 the wheel to
// the Leslie speed; 5 the velocity to the level
func DriftChoir() Config {
	return preset("806040302", func(c *Config) {
		c.Vibrato, c.Click, c.ClickRand, c.LFO2Rate = C2, 0.3, 1, 0.3
		c.Leslie, c.LeslieSpeed = 0.7, 0.1
		c.Mods[0] = modmatrix.Slot{Src: modmatrix.Random, Dest: "pitch", Amount: 0.02}
		c.Mods[1] = modmatrix.Slot{Src: modmatrix.Random, Dest: "click", Amount: 0.3}
		c.Mods[2] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "leakage", Amount: 0.6}
		c.Mods[3] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "leslieSpeed", Amount: 0.9}
		c.Mods[4] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "level", Amount: 0.8}
		c.Level = 2.3
	})
}

// PunchPerc is 888000000 with the fast third percussion that the touch decides: the harder the key, the louder the percussion. As
// the note sounds the amplitude drives the preamp harder and it clears as the note dies. Slots: 1 the velocity to the percussion
// level; 2 the amplitude (AmpEnv) to the drive; 3 the key to the click; 4 the wheel to the Leslie speed
func PunchPerc() Config {
	return preset("888000000", func(c *Config) {
		c.Percussion, c.PercFast, c.PercSoft = PercThird, true, false
		c.Click, c.Tone = 0.3, 0.5
		c.Leslie, c.LeslieSpeed = 0.5, 0.2
		c.Mods[0] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "percLevel", Amount: 1}
		c.Mods[1] = modmatrix.Slot{Src: modmatrix.AmpEnv, Dest: "drive", Amount: 0.7}
		c.Mods[2] = modmatrix.Slot{Src: modmatrix.Key, Dest: "click", Amount: 0.5}
		c.Mods[3] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "leslieSpeed", Amount: 1}
		c.Level = 2.6
	})
}

// PedalSwell is 888880008 under a low pass that a slow envelope swings open, like a swell pedal pressed down over seconds, and the
// matrix follows the envelope: Slots: 1 the filter envelope to the tone (as the filter opens the preamp brightens); 2 the filter
// envelope to the Leslie amount (the cabinet comes in); 3 the wheel to the cutoff (the pedal by hand, up to three octaves); 4 the
// velocity to the resonance
func PedalSwell() Config {
	return preset("888880008", func(c *Config) {
		c.Vibrato, c.Tone, c.Drive = C3, 0.3, 0.25
		c.Filter = lowpass(250, 0.2, 2.5, 0.3, 1800, 1200, 0.9, 900)
		c.Leslie, c.LeslieSpeed = 0.2, 0.4
		c.Mods[0] = modmatrix.Slot{Src: modmatrix.FilterEnv, Dest: "tone", Amount: 0.5}
		c.Mods[1] = modmatrix.Slot{Src: modmatrix.FilterEnv, Dest: "leslie", Amount: 0.6}
		c.Mods[2] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "cutoff", Amount: 0.5}
		c.Mods[3] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "resonance", Amount: 0.5}
		c.Level = 1.92
	})
}

// KeyGrowl is a 16' and 8' bass that growls on the low keys and clears up the keyboard. Slots: 1 the key to the drive (negative:
// the lower the key, the harder the preamp drives); 2 the key to the cutoff (higher keys open); 3 LFO 2 (2.2 Hz) to the cutoff, a
// growling wobble; 4 the velocity to the click; 5 the wheel to the resonance
func KeyGrowl() Config {
	return preset("880000000", func(c *Config) {
		c.Drive, c.Click, c.LFO2Rate = 0.5, 0.6, 2.2
		c.Filter = lowpass(500, 0.35, 0, 0.1, 1, 200, 0.9, 150)
		c.Mods[0] = modmatrix.Slot{Src: modmatrix.Key, Dest: "drive", Amount: -0.5}
		c.Mods[1] = modmatrix.Slot{Src: modmatrix.Key, Dest: "cutoff", Amount: 0.3}
		c.Mods[2] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "cutoff", Amount: 0.25}
		c.Mods[3] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "click", Amount: 0.4}
		c.Mods[4] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "resonance", Amount: 0.5}
		c.Level = 2.64
	})
}

// CabledRotor is 888800000 in the Leslie whose settings wait for cables: Ext 1 sets the Leslie speed (here 0.6), Ext 2 the drive
// (0.3) and Ext 3 the vibrato depth (0.4), the starting points; they can be patched from an LFO or a stream. Slots: 1 Ext 1 to the
// Leslie speed; 2 Ext 2 to the drive; 3 Ext 3 to the vibrato depth; 4 the velocity to the tone; 5 a random value per note to the
// Leslie amount
func CabledRotor() Config {
	return preset("888800000", func(c *Config) {
		c.Click = 0.35
		c.Leslie, c.LeslieSpeed = 0.6, 0
		c.Ext = [modmatrix.Exts]float64{0.6, 0.3, 0.4, 0}
		c.Mods[0] = modmatrix.Slot{Src: modmatrix.Ext1, Dest: "leslieSpeed", Amount: 1}
		c.Mods[1] = modmatrix.Slot{Src: modmatrix.Ext2, Dest: "drive", Amount: 0.8}
		c.Mods[2] = modmatrix.Slot{Src: modmatrix.Ext3, Dest: "vibratoDepth", Amount: 1}
		c.Mods[3] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "tone", Amount: 0.3}
		c.Mods[4] = modmatrix.Slot{Src: modmatrix.Random, Dest: "leslie", Amount: 0.2}
		c.Level = 3.56
	})
}
