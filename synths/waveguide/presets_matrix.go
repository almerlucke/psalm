package waveguide

import (
	"github.com/almerlucke/psalm/blocks/modmatrix"
	"github.com/almerlucke/psalm/blocks/voicefilter"
)

// The presets of this file lean on the modulation matrix. A slot moves a setting by its amount times the span of the
// destination (see Dests): the decay by octaves, the pitch by semitones, the cutoff by octaves, the others by the
// setting itself. The sources that move here are the velocity, the key, the wheel, the random value of the note, the
// envelope that the string or the breath has (AmpEnv, FilterEnv), the vibrato sine (LFO1, at VibratoRate), the plain
// LFO (LFO2, at LFO2Rate) and the cabled values (Ext 1 to 4).

func init() {
	for name, f := range matrixPresets {
		Presets[name] = f
	}
}

var matrixPresets = map[string]func() Config{
	"touchGuitar": TouchGuitar,
	"duskLute":    DuskLute,
	"slackBass":   SlackBass,
	"wahPick":     WahPick,
	"swellBow":    SwellBow,
	"surgeFlute":  SurgeFlute,
	"cabledDrum":  CabledDrum,
	"cabledReed":  CabledReed,
}

// modU puts a unipolar source to a destination in a slot of the matrix: the source is taken as 0 to 1
func modU(c *Config, slot int, src modmatrix.Source, dest string, amount float64) {
	c.Mods[slot] = modmatrix.Slot{Src: src, Dest: dest, Amount: amount, Unipolar: true}
}

// TouchGuitar is a nylon guitar that is all in the hand: a harder touch (Velocity to brightness, +0.8) is brighter, a
// higher note (Key to decay, -0.7) rings shorter, every note is plucked at another place (Random to pick position,
// +1) and the wheel (to body, +0.4) pulls the sound into the box
func TouchGuitar() Config {
	c := plucked(2.2, 0.2, 0.3, 0.12, 0.25, HarpBody, 0.25, 1)
	c.Inharmonicity, c.PluckWidth, c.Plectrum = 8e-5, 0.04, 0.35
	c.Polarization, c.BodyCoupling = 0.3, 0.5
	mod(&c, 0, modmatrix.Velocity, "brightness", 0.8)
	mod(&c, 1, modmatrix.Key, "decay", -0.7)
	mod(&c, 2, modmatrix.Random, "pickPosition", 1)
	mod(&c, 3, modmatrix.Wheel, "bodyMix", 0.4)
	return lvl(c, 1.13)
}

// DuskLute is a lute that dips in and out of the light: the plain LFO (LFO2 at 4.5 Hz, unipolar, to level, -0.55) only
// takes the level down from where it rests, so the string is never louder than its pluck; the wheel (to decay, +0.5)
// lets the strings ring on, the velocity (to brightness, +0.5) opens the pluck and the key (to decay, -0.8)
// lets the low strings ring longer than the high
func DuskLute() Config {
	c := plucked(1.6, 0.2, 0.3, 0.1, 0.2, ViolinBody, 0.6, 1)
	c.Inharmonicity, c.PluckWidth, c.Plectrum = 1e-4, 0.03, 0.5
	c.Polarization, c.BodyCoupling, c.Sympathetic = 0.65, 0.6, 0.15
	c.LFO2Rate = 4.5
	modU(&c, 0, modmatrix.LFO2, "level", -0.55)
	mod(&c, 1, modmatrix.Wheel, "decay", 0.5)
	mod(&c, 2, modmatrix.Velocity, "brightness", 0.5)
	mod(&c, 3, modmatrix.Key, "decay", -0.8)
	return lvl(c, 1.45)
}

// SlackBass is a bass string that goes slack as it dies: the energy it has left (AmpEnv to pitch, +0.25, three
// semitones sharp at the pluck and settling to the note) makes the thump of a loose string; a harder touch
// (Velocity to brightness, +0.5) is brighter, a lower note (Key to decay, -0.8) rings longer and the wheel
// (to body, +0.5) opens the box
func SlackBass() Config {
	c := plucked(2.4, 0.3, 0.35, 0.12, 0.2, BassBody, 0.5, 1)
	c.Inharmonicity, c.PluckWidth, c.Plectrum = 5e-5, 0.05, 0.4
	c.Polarization, c.BodyCoupling = 0.4, 0.5
	mod(&c, 0, modmatrix.AmpEnv, "pitch", 0.25)
	mod(&c, 1, modmatrix.Velocity, "brightness", 0.5)
	mod(&c, 2, modmatrix.Key, "decay", -0.8)
	mod(&c, 3, modmatrix.Wheel, "bodyMix", 0.5)
	return lvl(c, 1.33)
}

// WahPick is a steel string through a resonant low pass that a pick opens and a wah closes: the filter envelope
// (FilterEnv to cutoff, +0.35) opens it at the pluck and lets it fall, the plain LFO (LFO2 at 2.5 Hz, unipolar, to
// cutoff, +0.4) only opens it further, a harder touch (Velocity to cutoff, +0.25) opens it too and the wheel (to
// decay, +0.6) lets it ring on
func WahPick() Config {
	c := plucked(3, 0.15, 0.6, 0.1, 0.3, GuitarBody, 0.3, 1)
	c.Inharmonicity, c.PluckWidth, c.Plectrum = 1.2e-4, 0.025, 0.9
	c.Polarization, c.BodyCoupling = 0.4, 0.4
	c.Filter = voicefilter.Config{Type: voicefilter.LowPass, Cutoff: 500, Resonance: 0.55}
	c.LFO2Rate = 2.5
	mod(&c, 0, modmatrix.FilterEnv, "cutoff", 0.35)
	modU(&c, 1, modmatrix.LFO2, "cutoff", 0.4)
	mod(&c, 2, modmatrix.Velocity, "cutoff", 0.25)
	mod(&c, 3, modmatrix.Wheel, "decay", 0.6)
	return lvl(c, 1)
}

// SwellBow is a cello bow that grows into the string: as the bow speeds up (AmpEnv to body, +0.3) more of the box
// speaks, the bow leans in harder with the touch (Velocity to bow force, +0.3), sits nearer the bridge on a higher note
// (Key to bow position, -0.4) and the wheel (to bow speed, +0.5) draws it faster
func SwellBow() Config {
	c := rubbed(bowed(0.5, 0.15, 0.7, 0.5, 5, 0.1, 0.5, CelloBody, 0.3, 1), 0.1)
	mod(&c, 0, modmatrix.AmpEnv, "bodyMix", 0.3)
	mod(&c, 1, modmatrix.Velocity, "bowForce", 0.3)
	mod(&c, 2, modmatrix.Key, "bowPosition", -0.4)
	mod(&c, 3, modmatrix.Wheel, "bowSpeed", 0.5)
	return lvl(c, 3.0)
}

// SurgeFlute is a flute that breathes in waves: the vibrato sine (LFO1 at 3.5 Hz, unipolar, to breath, +0.25) only
// pushes the breath up from where it rests, so the tone surges; the wheel (to embouchure, +0.5) reaches over the
// edge for the edge of the next register, the key (to embouchure, -0.3) eases the high notes and the velocity (to
// breath, +0.2) is how hard the note is blown
func SurgeFlute() Config {
	c := blown(false, 0.5, 0.45, 0.25, 0.25, 0.12, 0.3, 3.5, 0, 0, 1)
	modU(&c, 0, modmatrix.LFO1, "breath", 0.25)
	mod(&c, 1, modmatrix.Wheel, "embouchure", 0.5)
	mod(&c, 2, modmatrix.Key, "embouchure", -0.3)
	mod(&c, 3, modmatrix.Velocity, "breath", 0.2)
	return lvl(c, 0.3)
}

// CabledDrum is a tom with its settings on cables: Ext 1 (to decay, +0.8) is how long it rings, Ext 2 (to damping,
// +1) how fast the high modes die; the rest of the skin follows the stick: the velocity (to decay, +0.3) rings
// longer on a hard hit and the skin's own ring (AmpEnv to pitch, +0.2) falls from a sharp start as it dies
func CabledDrum() Config {
	c := drum(0.7, 0.35, 0.35, 0.5, 0.4, 0, 0.1, 1)
	c.Ext = [modmatrix.Exts]float64{0.5, 0.4, 0, 0}
	mod(&c, 0, modmatrix.Ext1, "decay", 0.8)
	mod(&c, 1, modmatrix.Ext2, "damping", 1)
	mod(&c, 2, modmatrix.Velocity, "decay", 0.3)
	mod(&c, 3, modmatrix.AmpEnv, "pitch", 0.2)
	return lvl(c, 0.68)
}

// CabledReed is a clarinet played from outside: Ext 1 (to breath, +0.4) is the pressure of the breath, Ext 2 (to
// embouchure, +0.4) the stiffness of the reed and Ext 3 (to level, -0.5) a fade; the random value of the note (to
// breath, +0.4) never blows it quite the same and the wheel (to embouchure, +0.2) tightens the lip
func CabledReed() Config {
	c := blown(true, 0.6, 0.15, 0.4, 0.7, 0.04, 0.2, 0, 0, 0, 1)
	c.Ext = [modmatrix.Exts]float64{0.6, 0.5, 0.2, 0}
	mod(&c, 0, modmatrix.Ext1, "breath", 0.4)
	mod(&c, 1, modmatrix.Ext2, "embouchure", 0.4)
	mod(&c, 2, modmatrix.Ext3, "level", -0.5)
	mod(&c, 3, modmatrix.Random, "breath", 0.4)
	mod(&c, 4, modmatrix.Wheel, "embouchure", 0.2)
	return lvl(c, 0.61)
}
