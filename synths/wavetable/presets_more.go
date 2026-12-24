package wavetable

import (
	"math"
	"sync"

	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// More presets, grouped by family. The matrix is used the way a sound designer would: the filter
// envelope (also free to move other settings, it only needs its shape) bends the warp or opens the
// second oscillator at every note, the velocity brightens, the wheel moves the warp or the filter,
// slow LFOs make the pads evolve and a random value per note keeps arpeggios alive.
//
// A few presets bring a table of their own (an additive spectrum: drawbars, pipes, a reed, a choir)
// and ignore the table they are given; they say so

// env is an envelope: attack, decay, sustain level, release (milliseconds)
func env(attack, decay, sustain, release float64) adsr.Setting {
	return *adsr.NewSetting(1.0, attack, sustain, decay, 1.0, release)
}

// route fills slot i of the matrix
func route(cfg *Config, i int, src modmatrix.Source, dest string, amount float64) {
	cfg.Mods[i] = modmatrix.Slot{Src: src, Dest: dest, Amount: amount}
}

// harmonicMorph builds a table that morphs from the harmonics of one frame to those of another
func harmonicMorph(from, to []float64, frames int) *Table {
	return FromHarmonics(frames, 2048, func(position float64, amps []float64) {
		for k := range max(len(from), len(to)) {
			var a, b float64
			if k < len(from) {
				a = from[k]
			}
			if k < len(to) {
				b = to[k]
			}
			amps[k] = a + (b-a)*position
		}
	})
}

// the tables of the presets that bring their own, built once
var (
	tablesOnce                                                  sync.Once
	drawbarTable, pipesTable, reedTable, fluteTable, choirTable *Table
)

func ownTables() {
	tablesOnce.Do(func() {
		// drawbars 16' 5 1/3' 8' 4' 2 2/3' 2' 1 3/5' 1 1/3' 1': the harmonics 1 2 3 4 5 6 8 10 12 16 are
		// added, from a soft registration to the full organ
		bars := func(levels ...float64) []float64 {
			h := make([]float64, 17)
			for i, k := range []int{0, 1, 2, 3, 4, 5, 7, 9, 11, 15} {
				if i < len(levels) {
					h[k] = levels[i]
				}
			}
			return h
		}
		drawbarTable = harmonicMorph(bars(0.3, 0, 1, 0.3, 0, 0, 0, 0, 0), bars(1, 0.6, 1, 0.9, 0.6, 0.7, 0.5, 0.4, 0.5, 0.3), 16)
		principal := make([]float64, 24)
		flute := []float64{1, 0.25, 0.08, 0.02}
		for k := range principal {
			principal[k] = math.Pow(0.82, float64(k)) * (1 + 0.5*float64((k+1)%2))
		}
		pipesTable = harmonicMorph(flute, principal, 16)
		reed := make([]float64, 30)
		for k := 0; k < len(reed); k += 2 { // odd harmonics only: a clarinet
			reed[k] = 1 / float64(k+1) * math.Pow(0.93, float64(k))
		}
		reedTable = harmonicMorph([]float64{1, 0, 0.12, 0, 0.05}, reed, 12)
		fluteTable = harmonicMorph([]float64{1, 0.04, 0.02}, []float64{1, 0.35, 0.12, 0.06, 0.03, 0.02}, 8)
		// a choir: the harmonics under the formants of "ah" (800, 1150 Hz), "oh" (500, 800) and "oo" (300, 800),
		// for a voice at about 200 Hz
		formant := func(f1, f2 float64) []float64 {
			h := make([]float64, 40)
			for k := range h {
				f := 200 * float64(k+1)
				h[k] = (math.Exp(-math.Pow((f-f1)/180, 2)) + 0.6*math.Exp(-math.Pow((f-f2)/260, 2)) + 0.03) / float64(k+1)
			}
			return h
		}
		ah, oh, oo := formant(800, 1150), formant(500, 800), formant(300, 800)
		choirTable = FromHarmonics(12, 2048, func(position float64, amps []float64) {
			a, b, t := ah, oh, position*2
			if position > 0.5 {
				a, b, t = oh, oo, position*2-1
			}
			for k := range a {
				amps[k] = a[k] + (b[k]-a[k])*t
			}
		})
	})
}

// Basses

// SubBassPreset is a sine sub for the bottom of a mix on a phase distortion saw: a barely brighter wave over a pure sine an octave down,
// a soft lowpass and a short glide; the position only breathes (position envelope +0.15, the second LFO at 0.2 Hz unipolar, slot 1, +0.12),
// the touch brings a little more of the wave (slot 2, +0.25) and opens the filter (slot 3, +0.2), the key opens the filter for the
// high notes (slot 4, +0.2) and the wheel lifts the sub (slot 5, +0.2)
func SubBassPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.05
	cfg.PositionEnvAmount = 0.15
	cfg.PositionEnv = rcEnv(2, 250, 0.3, 150)
	cfg.SubLevel = 0.7
	cfg.LFO2Rate = 0.2
	cfg.Filter = LowPass
	cfg.Cutoff = 220
	cfg.Resonance = 0.1
	cfg.KeyTrack = 0.6
	cfg.Glide = 15
	cfg.AmpEnv = env(3, 150, 0.9, 120)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "position", Amount: 0.12, Unipolar: true}
	route(&cfg, 1, modmatrix.Velocity, "position", 0.25)
	route(&cfg, 2, modmatrix.Velocity, "cutoff", 0.2)
	route(&cfg, 3, modmatrix.Key, "cutoff", 0.2)
	route(&cfg, 4, modmatrix.Wheel, "subLevel", 0.2)
	cfg.Level = 0.3450 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// WobbleBassPreset is the dubstep wobble: a slow LFO sweeps the cutoff of a resonant lowpass over
// a pair of detuned oscillators (the same LFO moves the position a little), the wheel speeds the wobble up
func WobbleBassPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.55
	cfg.Unison = 2
	cfg.Detune = 8
	cfg.Spread = 0.3
	cfg.SubLevel = 0.4
	cfg.Filter = LowPass
	cfg.Cutoff = 450
	cfg.Resonance = 0.45
	cfg.KeyTrack = 0.3
	cfg.LFO1Rate = 2.5
	route(&cfg, 0, modmatrix.LFO1, "cutoff", 0.35)
	route(&cfg, 1, modmatrix.Wheel, "lfo1Rate", 0.5)
	route(&cfg, 2, modmatrix.LFO1, "position", 0.25) // the wave changes with the wobble
	cfg.Glide = 20
	cfg.AmpEnv = env(3, 100, 1, 120)
	cfg.Level = 0.4436 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// FMBassPreset is a clanking FM bass on an FM table: a sine whose phase is modulated by a sine at its own pitch, the filter envelope
// opening the modulation at every note (slot 1, +0.5), harder notes opening it more (slot 2, +0.2) and moving the position (slot 3, +0.3),
// the position envelope clanks (+0.35, falling) and the key keeps the high notes mellow (slot 4, key to cutoff, -0.2), the wheel brings the sub (slot 5, +0.3)
func FMBassPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.2
	cfg.PositionEnvAmount = 0.35
	cfg.PositionEnv = rcEnv(1, 280, 0.1, 150)
	cfg.WarpMode = WarpFMSine
	cfg.Oversample = 2 // the FM of the warp folds back at a high note
	cfg.Warp = 0.1
	cfg.SubLevel = 0.3
	cfg.Filter = LowPass
	cfg.Cutoff = 1500
	cfg.Resonance = 0.1
	cfg.FilterEnv = env(1, 300, 0.15, 150)
	route(&cfg, 0, modmatrix.FilterEnv, "warp", 0.5)
	route(&cfg, 1, modmatrix.Velocity, "warp", 0.2)
	route(&cfg, 2, modmatrix.Velocity, "position", 0.3)
	route(&cfg, 3, modmatrix.Key, "cutoff", -0.2)
	route(&cfg, 4, modmatrix.Wheel, "subLevel", 0.3)
	cfg.AmpEnv = env(2, 400, 0.8, 100)
	cfg.Level = 0.6545 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// SyncBassPreset is a hard sync bass on a table of FM'd saws: the frame is played faster and faster at every note (slot 1, filter envelope
// to the warp, +0.55), the tearing sound of a sync sweep closed down by a lowpass; the touch opens the filter (slot 2, +0.2) and moves
// the position (slot 3, +0.25), the first LFO (0.5 Hz, unipolar) carries the position on (slot 4, +0.3) and the wheel sweeps the sync
// further (slot 5, +0.3); the position envelope also falls with the note (+0.3)
func SyncBassPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.3
	cfg.PositionEnvAmount = 0.3
	cfg.PositionEnv = rcEnv(1, 250, 0.2, 120)
	cfg.WarpMode = WarpSync
	cfg.Oversample = 1 // the corners and steps of the warp fold back at a high note
	cfg.SubLevel = 0.4
	cfg.LFO1Rate = 0.5
	cfg.Filter = LowPass
	cfg.Cutoff = 900
	cfg.Resonance = 0.3
	cfg.FilterEnv = env(1, 250, 0.3, 120)
	route(&cfg, 0, modmatrix.FilterEnv, "warp", 0.55)
	route(&cfg, 1, modmatrix.Velocity, "cutoff", 0.2)
	route(&cfg, 2, modmatrix.Velocity, "position", 0.25)
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "position", Amount: 0.3, Unipolar: true}
	route(&cfg, 4, modmatrix.Wheel, "warp", 0.3)
	cfg.AmpEnv = env(2, 200, 0.85, 100)
	cfg.Level = 0.6155 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// HooverBassPreset is the rave hoover on a stretched table: seven oscillators far apart, the phase bent, and a pitch that scoops down into
// the note (slot 1, filter envelope to pitch, +0.25); the second LFO moves the bend (slot 2, +0.1), the first (0.4 Hz, unipolar) carries
// the position on (slot 3, +0.3), the touch moves it further (slot 4, +0.2) and the wheel spreads the oscillators wider (slot 5, detune, +0.4)
func HooverBassPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.4
	cfg.Unison = 7
	cfg.Detune = 70
	cfg.Spread = 1
	cfg.WarpMode = WarpBendUp
	cfg.Oversample = 1 // the corners and steps of the warp fold back at a high note
	cfg.Warp = 0.5
	cfg.Filter = LowPass
	cfg.Cutoff = 2200
	cfg.Resonance = 0.3
	cfg.SubLevel = 0.3
	cfg.LFO1Rate = 0.4
	cfg.LFO2Rate = 0.3
	cfg.FilterEnv = env(1, 120, 0, 100)
	route(&cfg, 0, modmatrix.FilterEnv, "pitch", 0.25)
	route(&cfg, 1, modmatrix.LFO2, "warp", 0.1)
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "position", Amount: 0.3, Unipolar: true}
	route(&cfg, 3, modmatrix.Velocity, "position", 0.2)
	route(&cfg, 4, modmatrix.Wheel, "detune", 0.4)
	cfg.Glide = 90
	cfg.AmpEnv = env(8, 100, 0.9, 150)
	cfg.Level = 0.6894 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// Leads

// SyncLeadPreset is a screaming sync lead on the table of a phase distorted sawtooth (a second sync from the table made it shriek, 98% of it over 6 kHz with the wheel up): the wheel pushes the sync ratio up (slot 1, warp, +0.5), harder
// notes sync further (slot 2, +0.2) and read later in the table (slot 3, position, +0.2), the filter envelope tears the position open at
// every note (slot 4, +0.3), a random value a note moves it (slot 5, +0.1) and the key opens the filter for the high notes (slot 6, +0.2)
func SyncLeadPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.4
	cfg.Unison = 2
	cfg.Detune = 10
	cfg.WarpMode = WarpSync
	cfg.Oversample = 1 // the corners and steps of the warp fold back at a high note
	cfg.Warp = 0.15
	cfg.Filter = LowPass
	cfg.Cutoff = 4000
	cfg.Resonance = 0.2
	cfg.FilterEnv = env(1, 220, 0.2, 200)
	route(&cfg, 0, modmatrix.Wheel, "warp", 0.5)
	route(&cfg, 1, modmatrix.Velocity, "warp", 0.2)
	route(&cfg, 2, modmatrix.Velocity, "position", 0.2)
	route(&cfg, 3, modmatrix.FilterEnv, "position", 0.3)
	route(&cfg, 4, modmatrix.Random, "position", 0.1)
	route(&cfg, 5, modmatrix.Key, "cutoff", 0.2)
	cfg.VibratoRate = 5.5
	cfg.VibratoDepth = 0.1
	cfg.Glide = 40
	cfg.AmpEnv = env(8, 100, 0.85, 200)
	cfg.Level = 0.3722 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// MirrorLeadPreset is a hollow, folding lead on the table of a folding wave: the phase is played forward then backward, and a slow LFO
// moves how far (slot 1, warp, +0.25) and the position (slot 2, unipolar, +0.3); the touch folds the table further (slot 3, position,
// +0.25), the wheel turns the mirror up (slot 4, warp, +0.3), a random value a note moves the second oscillator (slot 5, position B,
// +0.4) which is mixed in a little an octave up
func MirrorLeadPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.3
	cfg.OscBLevel = 0.25
	cfg.OscBOctave = 1
	cfg.OscBPosition = 0.4
	cfg.Unison = 3
	cfg.Detune = 14
	cfg.Spread = 0.7
	cfg.WarpMode = WarpMirror
	cfg.Oversample = 1 // the corners and steps of the warp fold back at a high note
	cfg.Warp = 0.5
	cfg.Filter = LowPass
	cfg.Cutoff = 5000
	cfg.LFO1Rate = 0.8
	route(&cfg, 0, modmatrix.LFO1, "warp", 0.25)
	routeUni(&cfg, 1, modmatrix.LFO1, "position", 0.3)
	route(&cfg, 2, modmatrix.Velocity, "position", 0.25)
	route(&cfg, 3, modmatrix.Wheel, "warp", 0.3)
	route(&cfg, 4, modmatrix.Random, "oscBPosition", 0.4)
	cfg.VibratoRate = 5
	cfg.VibratoDepth = 0.08
	cfg.AmpEnv = env(10, 100, 0.85, 220)
	cfg.Level = 0.4303 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// FMLeadPreset is a glassy FM lead with body (a sine an octave down, three oscillators and a sub) on the table of ring modulated FM: a sine an octave up modulates the phase, a burst of modulation at
// the start of the note settles to a singing tone (slot 1, filter envelope to warp, +0.4, and to position, slot 2, +0.25); the touch
// pushes the warp (slot 3, +0.2), the wheel moves the position (slot 4, +0.4), a random value a note moves the position of the
// modulator (slot 5, +0.3) and the key lifts the burst for the high notes (slot 6, position, +0.15)
func FMLeadPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.15
	cfg.WarpMode = WarpFMB
	cfg.Oversample = 2 // the FM of the warp folds back at a high note
	cfg.Warp = 0.2
	cfg.OscBLevel = 0.45 // body: a sine an octave down, three oscillators and a sub
	cfg.OscBPosition = 0.05
	cfg.OscBOctave = -1
	cfg.Unison = 3
	cfg.Detune = 8
	cfg.Spread = 0.5
	cfg.SubLevel = 0.25
	cfg.FilterEnv = env(1, 400, 0.3, 200)
	route(&cfg, 0, modmatrix.FilterEnv, "warp", 0.4)
	route(&cfg, 1, modmatrix.FilterEnv, "position", 0.25)
	route(&cfg, 2, modmatrix.Velocity, "warp", 0.2)
	route(&cfg, 3, modmatrix.Wheel, "position", 0.4)
	route(&cfg, 4, modmatrix.Random, "oscBPosition", 0.3)
	route(&cfg, 5, modmatrix.Key, "position", 0.15)
	cfg.VibratoRate = 5.5
	cfg.VibratoDepth = 0.12
	cfg.Glide = 30
	cfg.AmpEnv = env(5, 100, 0.9, 200)
	cfg.Level = 0.4191 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// SuperLeadPreset is a supersaw lead on the table of pulse widths: seven oscillators spread wide and bright, for trance; the position
// is the width of the pulse, the touch carries it on (slot 1, +0.3), a slow first LFO (0.35 Hz) breathes it (slot 2, +0.12), the wheel
// takes the second oscillator an octave down along (slot 3, position B, +0.4), the filter envelope opens the filter at every note (slot
// 4, +0.2) and a random value a note moves the detune (slot 5, +0.15)
func SuperLeadPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.5
	cfg.OscBLevel = 0.4
	cfg.OscBOctave = -1
	cfg.OscBPosition = 0.6
	cfg.Unison = 7
	cfg.Detune = 45
	cfg.Spread = 1
	cfg.Filter = LowPass
	cfg.Cutoff = 12000
	cfg.Resonance = 0.15
	cfg.Glide = 30
	cfg.LFO1Rate = 0.35
	cfg.FilterEnv = env(1, 300, 0.3, 250)
	route(&cfg, 0, modmatrix.Velocity, "position", 0.3)
	route(&cfg, 1, modmatrix.LFO1, "position", 0.12)
	route(&cfg, 2, modmatrix.Wheel, "oscBPosition", 0.4)
	route(&cfg, 3, modmatrix.FilterEnv, "cutoff", 0.2)
	route(&cfg, 4, modmatrix.Random, "detune", 0.15)
	cfg.AmpEnv = env(6, 100, 0.9, 250)
	cfg.Level = 0.5105 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// ThereminLeadPreset is a theremin on a table that crossfades from a sine up through richer waves: a nearly pure tone, a late deep
// vibrato and a long glide; the wheel (the hand moving closer, slot 1, +0.4) and the touch (slot 2, +0.2) bring in more of the wave, a
// slow second LFO (0.3 Hz) moves it a little (slot 3, unipolar, +0.1), the key opens the filter (slot 4, +0.25) and a random value a note
// detunes the second oscillator (slot 5, +0.3)
func ThereminLeadPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.02
	cfg.OscBLevel = 0.15
	cfg.OscBOctave = 1
	cfg.OscBPosition = 0.05
	cfg.OscBDetune = 5
	cfg.Filter = LowPass
	cfg.Cutoff = 3000
	cfg.VibratoRate = 5.5
	cfg.VibratoDepth = 0.5
	cfg.Glide = 180
	cfg.LFO2Rate = 0.3
	cfg.AmpEnv = env(120, 100, 1, 250)
	route(&cfg, 0, modmatrix.Wheel, "position", 0.4)
	route(&cfg, 1, modmatrix.Velocity, "position", 0.2)
	routeUni(&cfg, 2, modmatrix.LFO2, "position", 0.1)
	route(&cfg, 3, modmatrix.Key, "cutoff", 0.25)
	route(&cfg, 4, modmatrix.Random, "oscBDetune", 0.3)
	cfg.Level = 0.3675 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// Pads

// GlassPadPreset is a pad of glass: a thin second oscillator two octaves up in a shimmering
// stack, whose timbre a slow LFO moves
func GlassPadPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.25
	cfg.Unison = 3
	cfg.Detune = 8
	cfg.Spread = 0.9
	cfg.OscBLevel = 0.45
	cfg.OscBOctave = 2
	cfg.OscBPosition = 0.1
	cfg.OscBUnison = 3
	cfg.OscBSpread = 12
	cfg.Filter = LowPass
	cfg.Cutoff = 7000
	cfg.LFO1Rate = 0.2
	route(&cfg, 0, modmatrix.LFO1, "oscBPosition", 0.3)
	cfg.AmpEnv = env(1200, 100, 1, 1800)
	cfg.Level = 0.4330 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// EvolvingPadPreset never stands still: one slow LFO travels the table, another slow one bends
// the phase, the wheel opens the filter further
func EvolvingPadPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.2
	cfg.Unison = 5
	cfg.Detune = 16
	cfg.Spread = 0.9
	cfg.WarpMode = WarpMirror
	cfg.Oversample = 1 // the corners and steps of the warp fold back at a high note
	cfg.Warp = 0.2
	cfg.Filter = LowPass
	cfg.Cutoff = 6000
	cfg.Resonance = 0.2
	cfg.LFO1Rate = 0.2
	cfg.LFO2Rate = 0.13
	route(&cfg, 0, modmatrix.LFO1, "position", 0.4)
	route(&cfg, 1, modmatrix.LFO2, "warp", 0.3)
	route(&cfg, 2, modmatrix.Wheel, "cutoff", 0.3)
	cfg.AmpEnv = env(1500, 100, 1, 2200)
	cfg.Level = 0.7146 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// VoxPadPreset is a vocal-ish pad on the table of vowels: a resonant bandpass that a slow LFO sweeps over the vowels of a wide stack
// (slot 1, cutoff, +0.12), the same LFO sings the vowels (slot 2, position, +0.3) while a second one (0.17 Hz) takes a second voice
// through them on its own (slot 3, position B, unipolar, +0.6); the wheel moves the vowel (slot 4, +0.3), the touch opens the formant
// (slot 5, +0.2), a random value a note picks the vowel for the second voice (slot 6, +0.2) and the key moves the formant (slot 7, +0.3)
func VoxPadPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.5
	cfg.OscBLevel = 0.3
	cfg.OscBPosition = 0.2
	cfg.OscBDetune = 6
	cfg.Unison = 4
	cfg.Detune = 12
	cfg.Spread = 0.8
	cfg.Filter = BandPass
	cfg.Cutoff = 900
	cfg.Resonance = 0.5
	cfg.KeyTrack = 0.5
	cfg.LFO1Rate = 0.25
	cfg.LFO2Rate = 0.17
	route(&cfg, 0, modmatrix.LFO1, "cutoff", 0.12)
	route(&cfg, 1, modmatrix.LFO1, "position", 0.3) // the vowel moves with the sweep
	routeUni(&cfg, 2, modmatrix.LFO2, "oscBPosition", 0.6)
	route(&cfg, 3, modmatrix.Wheel, "position", 0.3)
	route(&cfg, 4, modmatrix.Velocity, "cutoff", 0.2)
	route(&cfg, 5, modmatrix.Random, "oscBPosition", 0.2)
	route(&cfg, 6, modmatrix.Key, "cutoff", 0.3)
	cfg.AmpEnv = env(900, 100, 1, 1500)
	cfg.Level = 1.5028 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// EnsemblePadPreset is a string machine on a table of comb filtering: two stacks an octave apart, one detuned wide, a soft lowpass, a
// slow bow and a position that drifts (built-in LFO, 0.18 Hz) while the first LFO (0.09 Hz) takes the lower stack through the comb on
// its own (slot 1, position B, +0.4) and the second (0.13 Hz) carries the upper one on (slot 2, unipolar, +0.2); the touch pushes the
// comb (slot 3, +0.2), the wheel opens the filter (slot 4, +0.3) and a random value a note detunes the stack (slot 5, +0.1)
func EnsemblePadPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.3
	cfg.Unison = 6
	cfg.Detune = 22
	cfg.Spread = 0.9
	cfg.OscBLevel = 0.5
	cfg.OscBOctave = -1
	cfg.OscBPosition = 0.4
	cfg.OscBUnison = 3
	cfg.OscBSpread = 10
	cfg.Filter = LowPass
	cfg.Cutoff = 2400
	cfg.KeyTrack = 0.6
	cfg.PositionLFORate = 0.18 // the bow drifts through the table
	cfg.PositionLFODepth = 0.15
	cfg.LFO1Rate = 0.09
	cfg.LFO2Rate = 0.13
	cfg.VibratoRate = 5.2
	cfg.VibratoDepth = 0.05
	cfg.AmpEnv = env(500, 100, 1, 900)
	route(&cfg, 0, modmatrix.LFO1, "oscBPosition", 0.4)
	routeUni(&cfg, 1, modmatrix.LFO2, "position", 0.2)
	route(&cfg, 2, modmatrix.Velocity, "position", 0.2)
	route(&cfg, 3, modmatrix.Wheel, "cutoff", 0.3)
	route(&cfg, 4, modmatrix.Random, "detune", 0.1)
	cfg.Level = 0.5299 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// DarkPadPreset is a brooding pad on a table of square phase distortion: low, with a sub, the filter nearly shut and slowly breathing
// (the position too, slots 1 to 3); a slower second LFO (0.043 Hz) lets the position creep on (slot 4, unipolar, +0.4), the touch
// darkens or opens it (slot 5, +0.25) and the wheel brings the sub (slot 6, +0.3)
func DarkPadPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.1
	cfg.Unison = 5
	cfg.Detune = 10
	cfg.Spread = 0.8
	cfg.SubLevel = 0.4
	cfg.Filter = LowPass
	cfg.Cutoff = 700
	cfg.Resonance = 0.2
	cfg.KeyTrack = 0.3
	cfg.LFO1Rate = 0.06
	cfg.LFO2Rate = 0.043
	route(&cfg, 0, modmatrix.LFO1, "cutoff", 0.15)
	route(&cfg, 1, modmatrix.Velocity, "cutoff", 0.15)
	route(&cfg, 2, modmatrix.LFO1, "position", 0.12) // the timbre breathes with the filter
	routeUni(&cfg, 3, modmatrix.LFO2, "position", 0.4)
	route(&cfg, 4, modmatrix.Velocity, "position", 0.25)
	route(&cfg, 5, modmatrix.Wheel, "subLevel", 0.3)
	cfg.AmpEnv = env(2000, 100, 1, 2500)
	cfg.Level = 0.3924 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// ShimmerPadPreset floats above the note on a table that goes from odd to even harmonics: a second stack a twelfth up, fading in and
// out and changing colour with a slow LFO (slots 1 and 2), under a highpass that takes the weight away; a second LFO (0.11 Hz) takes the
// main stack through the table (slot 4, unipolar, +0.4), the touch moves it (slot 3, +0.15), the wheel lifts the highpass for more air
// (slot 5, +0.35) and a random value a note detunes the shimmer (slot 6, +0.3)
func ShimmerPadPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.1
	cfg.Unison = 3
	cfg.Detune = 10
	cfg.Spread = 0.8
	cfg.OscBLevel = 0.35
	cfg.OscBOctave = 1
	cfg.OscBSemi = 7
	cfg.OscBPosition = 0.15
	cfg.OscBUnison = 4
	cfg.OscBSpread = 25
	cfg.Filter = HighPass
	cfg.Cutoff = 300
	cfg.KeyTrack = 0.5
	cfg.LFO1Rate = 0.15
	cfg.LFO2Rate = 0.11
	route(&cfg, 0, modmatrix.LFO1, "oscBLevel", 0.25)
	route(&cfg, 1, modmatrix.LFO1, "oscBPosition", 0.3) // the shimmer changes colour as it swells
	route(&cfg, 2, modmatrix.Velocity, "position", 0.15)
	routeUni(&cfg, 3, modmatrix.LFO2, "position", 0.4)
	route(&cfg, 4, modmatrix.Wheel, "cutoff", 0.35)
	route(&cfg, 5, modmatrix.Random, "oscBDetune", 0.3)
	cfg.AmpEnv = env(1600, 100, 1, 2400)
	cfg.Level = 0.3897 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// ChoirPadPreset is a choir: its own table of vowels ("ah" to "oh" to "oo") sung by four voices, vowels moving slowly (slot 1, LFO,
// +0.25, and slot 2, wheel, +0.2); a second LFO (0.07 Hz) only carries the vowel on (slot 3, unipolar, +0.3), a random value a note picks
// the vowel a singer starts on (slot 4, +0.12), the touch opens the filter (slot 5, +0.25) and the key brightens the high voices (slot
// 6, +0.7). It ignores the table it is given
func ChoirPadPreset(*Table) Config {
	ownTables()
	cfg := preset(choirTable)
	cfg.Position = 0.1
	cfg.Unison = 4
	cfg.Detune = 10
	cfg.Spread = 0.8
	cfg.Filter = LowPass
	cfg.Cutoff = 3500
	cfg.KeyTrack = 0.5
	cfg.LFO1Rate = 0.12
	cfg.LFO2Rate = 0.07
	route(&cfg, 0, modmatrix.LFO1, "position", 0.25)
	route(&cfg, 1, modmatrix.Wheel, "position", 0.2)
	routeUni(&cfg, 2, modmatrix.LFO2, "position", 0.3)
	route(&cfg, 3, modmatrix.Random, "position", 0.12)
	route(&cfg, 4, modmatrix.Velocity, "cutoff", 0.25)
	route(&cfg, 5, modmatrix.Key, "cutoff", 0.7)
	cfg.VibratoRate = 5
	cfg.VibratoDepth = 0.1
	cfg.AmpEnv = env(700, 100, 1, 1200)
	cfg.Level = 0.6117 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// Plucks and keys

// SyncPluckPreset is a pluck on a phase distortion saw whose sync sweeps down at every note, from tearing to round (slot 1, filter envelope
// to the warp, +0.6); the position envelope falls with it (-0.5), the touch tears more (slot 2, +0.15), moves the position (slot 3, +0.3)
// and opens the filter (slot 4, +0.2), the key closes the filter for the high notes (slot 5, -0.2) and the wheel moves the position (slot 6, +0.3)
func SyncPluckPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.30
	cfg.PositionEnvAmount = +0.50
	cfg.PositionEnv = rcEnv(1, 350, 0, 150)
	cfg.WarpMode = WarpSync
	cfg.Oversample = 1 // the corners and steps of the warp fold back at a high note
	cfg.Unison = 2
	cfg.Detune = 8
	cfg.Spread = 0.5
	cfg.Filter = LowPass
	cfg.Cutoff = 5000
	cfg.KeyTrack = 0.5
	cfg.FilterEnv = rcEnv(1, 200, 0, 150)
	route(&cfg, 0, modmatrix.FilterEnv, "warp", 0.6)
	route(&cfg, 1, modmatrix.Velocity, "warp", 0.15)
	route(&cfg, 2, modmatrix.Velocity, "position", 0.3)
	route(&cfg, 3, modmatrix.Velocity, "cutoff", 0.2)
	route(&cfg, 4, modmatrix.Key, "cutoff", -0.2)
	route(&cfg, 5, modmatrix.Wheel, "position", 0.3)
	cfg.AmpEnv = rcEnv(1, 500, 0, 200)
	cfg.Level = 0.8024 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// FMPluckPreset is a plucked FM string on an FM table: the phase modulation bursts and dies with the note (slot 1, filter envelope to the
// warp, +0.45) and so does the position (position envelope, +0.6, RC), the touch moves the position further (slot 2, +0.3), a random value
// gives every note another oscillator B, an octave up (slot 3, position B, +0.5), the key closes the filter for the high notes (slot 4, -0.2)
// and the wheel opens it (slot 5, +0.3)
func FMPluckPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.1
	cfg.PositionEnvAmount = 0.6
	cfg.PositionEnv = rcEnv(1, 250, 0, 120)
	cfg.WarpMode = WarpFMSine
	cfg.Oversample = 2 // the FM of the warp folds back at a high note
	cfg.Unison = 2
	cfg.Detune = 6
	cfg.Spread = 0.5
	cfg.OscBLevel = 0.2
	cfg.OscBOctave = 1
	cfg.OscBPosition = 0.3
	cfg.Filter = LowPass
	cfg.Cutoff = 4000
	cfg.KeyTrack = 0.5
	cfg.FilterEnv = rcEnv(1, 150, 0, 120)
	route(&cfg, 0, modmatrix.FilterEnv, "warp", 0.45)
	route(&cfg, 1, modmatrix.Velocity, "position", 0.3)
	route(&cfg, 2, modmatrix.Random, "oscBPosition", 0.5)
	route(&cfg, 3, modmatrix.Key, "cutoff", -0.2)
	route(&cfg, 4, modmatrix.Wheel, "cutoff", 0.3)
	cfg.AmpEnv = rcEnv(1, 700, 0, 250)
	cfg.Level = 0.9222 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// HarpPluckPreset is a harp on the table of a plucked string: the position envelope runs through the table as the string dies (-0.7, RC) while
// a lowpass closes on the pluck, with a soft octave overtone; the touch starts further in (slot 1, +0.2) and opens the filter (slot 2, +0.2),
// the key lets the high strings die sooner (slot 3, key to position, +0.3), a random value gives every string a different overtone (slot 4,
// position B, +0.5) and the wheel brings the overtone (slot 5, +0.3)
func HarpPluckPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.75
	cfg.PositionEnvAmount = -0.70
	cfg.PositionEnv = rcEnv(1, 900, 0, 300)
	cfg.OscBLevel = 0.2
	cfg.OscBOctave = 1
	cfg.OscBPosition = 0.2
	cfg.Filter = LowPass
	cfg.Cutoff = 1800
	cfg.KeyTrack = 0.8
	cfg.FilterEnvAmount = 1.5
	cfg.FilterEnv = rcEnv(1, 300, 0, 200)
	route(&cfg, 0, modmatrix.Velocity, "position", 0.2)
	route(&cfg, 1, modmatrix.Velocity, "cutoff", 0.2)
	route(&cfg, 2, modmatrix.Key, "position", 0.3)
	route(&cfg, 3, modmatrix.Random, "oscBPosition", 0.5)
	route(&cfg, 4, modmatrix.Wheel, "oscBLevel", 0.3)
	cfg.AmpEnv = rcEnv(1, 1400, 0, 300)
	cfg.Level = 0.9908 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// MarimbaPreset is a marimba on a table of stacked FM: a sine with a short ring two octaves up that dies in a blink (slot 1, filter envelope
// to the level of oscillator B, +0.6), the position envelope gives the strike its knock (+0.3, RC), the touch moves the position (slot 2,
// +0.3), a random value for each bar moves the position of B (slot 3, +0.4), the key opens the filter (slot 4, +0.25) and the wheel
// makes the strike harder (slot 5, position, +0.3)
func MarimbaPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.02
	cfg.PositionEnvAmount = 0.3
	cfg.PositionEnv = rcEnv(1, 60, 0, 40)
	cfg.OscBLevel = 0.1
	cfg.OscBOctave = 2
	cfg.OscBPosition = 0
	cfg.FilterEnv = rcEnv(1, 70, 0, 50)
	route(&cfg, 0, modmatrix.FilterEnv, "oscBLevel", 0.6)
	route(&cfg, 1, modmatrix.Velocity, "position", 0.3)
	route(&cfg, 2, modmatrix.Random, "oscBPosition", 0.4)
	route(&cfg, 3, modmatrix.Key, "cutoff", 0.25)
	route(&cfg, 4, modmatrix.Wheel, "position", 0.3)
	cfg.Filter = LowPass
	cfg.Cutoff = 3000
	cfg.AmpEnv = rcEnv(1, 450, 0, 120)
	cfg.Level = 1.0203 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// TineKeysPreset is an electric piano on an FM table: a near sine whose phase an overtone three octaves up bends at the strike (slot 1,
// filter envelope to the warp, +0.3), the bark harder with the touch (slot 2, +0.3) which also moves the position (slot 3, +0.3), the
// position envelope falls as the tine rings out (+0.2, RC), the key moves the position for the high notes (slot 4, +0.2) and the
// second LFO (4.5 Hz) is the tremolo (slot 5, to the level, +0.1)
func TineKeysPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.05
	cfg.PositionEnvAmount = 0.2
	cfg.PositionEnv = rcEnv(1, 700, 0, 200)
	cfg.WarpMode = WarpFMB
	cfg.Oversample = 2 // the FM of the warp folds back at a high note
	cfg.OscBPosition = 0
	cfg.OscBOctave = 3
	cfg.Unison = 2
	cfg.Detune = 5
	cfg.Spread = 0.5
	cfg.LFO2Rate = 4.5
	cfg.FilterEnv = env(1, 400, 0, 200)
	route(&cfg, 0, modmatrix.FilterEnv, "warp", 0.3)
	route(&cfg, 1, modmatrix.Velocity, "warp", 0.3)
	route(&cfg, 2, modmatrix.Velocity, "position", 0.3)
	route(&cfg, 3, modmatrix.Key, "position", 0.2)
	route(&cfg, 4, modmatrix.LFO2, "level", 0.1)
	cfg.AmpEnv = env(1, 2200, 0, 300)
	cfg.Level = 0.4008 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// ClavKeysPreset is a clavinet on a phase distortion square: a bright wave with body (a pair of oscillators and a sub) and a snap (the position falls as the note settles, position
// envelope +0.5, RC), no sustain to speak of; the touch moves the position (slot 1, +0.3) and opens the filter (slot 2, +0.25), the key
// moves the position for the high notes (slot 3, +0.25), a random value gives oscillator B another position for each note (slot 4, +0.3)
// and the wheel brings up the resonance (slot 5, +0.2)
func ClavKeysPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.45
	cfg.PositionEnvAmount = +0.50 // the snap: the wave mellows as the string settles
	cfg.PositionEnv = rcEnv(1, 140, 0, 80)
	cfg.OscBLevel = 0.3
	cfg.OscBOctave = 1
	cfg.OscBPosition = 0.7
	cfg.Unison = 2 // body: a pair a few cents apart and a sine an octave down
	cfg.Detune = 5
	cfg.SubLevel = 0.3
	cfg.Filter = LowPass
	cfg.Cutoff = 3000
	cfg.Resonance = 0.3
	cfg.FilterEnvAmount = 1.5
	cfg.FilterEnv = env(1, 120, 0, 80)
	route(&cfg, 0, modmatrix.Velocity, "position", 0.3)
	route(&cfg, 1, modmatrix.Velocity, "cutoff", 0.25)
	route(&cfg, 2, modmatrix.Key, "position", 0.25)
	route(&cfg, 3, modmatrix.Random, "oscBPosition", 0.3)
	route(&cfg, 4, modmatrix.Wheel, "resonance", 0.2)
	cfg.AmpEnv = env(1, 250, 0.1, 80)
	cfg.Level = 0.6605 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// Bells

// MusicBoxPreset is a music box on a bell table: a sine with a thin tine three octaves and a fifth up, ringing short and high (slot 1,
// filter envelope to the level of the tine, +0.4); the position envelope takes the table from the strike to the pure ring (-0.4, RC), the
// touch moves the position (slot 2, +0.25), a random value for each tooth moves that of the tine (slot 3, +0.4), the key softens the high
// teeth (slot 4, to the level, -0.2) and the wheel moves the position (slot 5, +0.3)
func MusicBoxPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.40
	cfg.PositionEnvAmount = -0.40
	cfg.PositionEnv = rcEnv(1, 500, 0, 200)
	cfg.OscBLevel = 0.1
	cfg.OscBOctave = 3
	cfg.OscBSemi = 7
	cfg.FilterEnv = env(1, 300, 0, 150)
	route(&cfg, 0, modmatrix.FilterEnv, "oscBLevel", 0.4)
	route(&cfg, 1, modmatrix.Velocity, "position", 0.25)
	route(&cfg, 2, modmatrix.Random, "oscBPosition", 0.4)
	route(&cfg, 3, modmatrix.Key, "level", -0.2)
	route(&cfg, 4, modmatrix.Wheel, "position", 0.3)
	cfg.AmpEnv = env(1, 1500, 0, 400)
	cfg.Level = 0.8715 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// FMBellPreset is a DX style bell on a table of stacked FM: a sine modulated by a sine at 3.5 times its pitch, the modulation dying away so
// the bell turns pure as it rings (slot 1, filter envelope to the warp, +0.4, with the position envelope +0.3); the touch strikes
// harder (slot 2, warp, +0.2, and slot 3, position, +0.25), a random value moves the position of oscillator B for each bell (slot 4, +0.5)
// and the first LFO (0.6 Hz, unipolar) shimmers the position (slot 5, +0.15)
func FMBellPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.02
	cfg.PositionEnvAmount = 0.3
	cfg.PositionEnv = rcEnv(1, 1800, 0, 600)
	cfg.WarpMode = WarpFMB
	cfg.Oversample = 2 // the FM of the warp folds back at a high note
	cfg.OscBPosition = 0
	cfg.OscBOctave = 1
	cfg.OscBSemi = 9.68
	cfg.LFO1Rate = 0.6
	cfg.FilterEnv = env(1, 1500, 0, 500)
	route(&cfg, 0, modmatrix.FilterEnv, "warp", 0.4)
	route(&cfg, 1, modmatrix.Velocity, "warp", 0.2)
	route(&cfg, 2, modmatrix.Velocity, "position", 0.25)
	route(&cfg, 3, modmatrix.Random, "oscBPosition", 0.5)
	cfg.Mods[4] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "position", Amount: 0.15, Unipolar: true}
	cfg.AmpEnv = env(1, 3500, 0, 1500)
	cfg.Level = 0.5627 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// TubularBellPreset is a tubular bell on a bell table: a stack of sines with a strike partial at about 2.8 times the pitch, a long ring
// (slot 1, filter envelope to the level of the strike, +0.5); the position envelope takes the table from the strike to the hum (-0.4,
// RC), the touch moves the position (slot 2, +0.2), a random value for each bell moves that of the strike (slot 3, +0.4), the key
// takes the high bells down (slot 4, level, -0.2) and the second LFO (0.3 Hz, unipolar) moves the position of the strike (slot 5, +0.3)
func TubularBellPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.42
	cfg.PositionEnvAmount = -0.40
	cfg.PositionEnv = rcEnv(1, 2500, 0, 1000)
	cfg.Unison = 2
	cfg.Detune = 4
	cfg.OscBLevel = 0.3
	cfg.OscBOctave = 1
	cfg.OscBSemi = 6.2
	cfg.OscBPosition = 0.05
	cfg.OscBUnison = 3
	cfg.OscBSpread = 6
	cfg.LFO2Rate = 0.3
	cfg.FilterEnv = env(1, 1200, 0, 600)
	route(&cfg, 0, modmatrix.FilterEnv, "oscBLevel", 0.5)
	route(&cfg, 1, modmatrix.Velocity, "position", 0.2)
	route(&cfg, 2, modmatrix.Random, "oscBPosition", 0.4)
	route(&cfg, 3, modmatrix.Key, "level", -0.2)
	cfg.Mods[4] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "oscBPosition", Amount: 0.3, Unipolar: true}
	cfg.AmpEnv = env(1, 5000, 0, 2500)
	cfg.Level = 0.7839 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// Brass and strings

// BrassSectionPreset is a big brass section on a table of FM from a sawtooth: two stacks a few cents apart, the filter swelling into each
// note and the position with it (position envelope, +0.25); the touch digs in (slot 1, cutoff, +0.2, and slot 2, position, +0.3), the
// wheel brings the bite of the second stack (slot 3, position B, +0.4), a random value a note detunes it (slot 4, +0.25) and the key
// closes the filter for the high notes (slot 5, -0.15)
func BrassSectionPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.3
	cfg.PositionEnvAmount = 0.25
	cfg.PositionEnv = env(120, 500, 0.5, 250)
	cfg.Unison = 5
	cfg.Detune = 16
	cfg.Spread = 0.7
	cfg.OscBLevel = 0.5
	cfg.OscBPosition = 0.35
	cfg.OscBDetune = 7
	cfg.Filter = LowPass
	cfg.Cutoff = 500
	cfg.Resonance = 0.15
	cfg.KeyTrack = 0.8
	cfg.FilterEnvAmount = 3.5
	cfg.FilterEnv = env(120, 500, 0.5, 250)
	route(&cfg, 0, modmatrix.Velocity, "cutoff", 0.2)
	route(&cfg, 1, modmatrix.Velocity, "position", 0.3)
	route(&cfg, 2, modmatrix.Wheel, "oscBPosition", 0.4)
	route(&cfg, 3, modmatrix.Random, "oscBDetune", 0.25)
	route(&cfg, 4, modmatrix.Key, "cutoff", -0.15)
	cfg.AmpEnv = env(60, 100, 0.9, 250)
	cfg.Level = 0.4511 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// SynthBrassPreset is the Jupiter brass on a table of a resonance that sweeps up: a bent saw with a squealing filter swell, solo; the
// position swells with the filter (position envelope, +0.35); the touch digs in (slot 1, position, +0.2, and slot 2, cutoff, +0.2), the
// wheel bends the saw further (slot 3, warp, +0.5), a random value a note detunes the pair (slot 4, +0.1) and the key opens the filter
// for the high notes (slot 5, +0.5)
func SynthBrassPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.3
	cfg.PositionEnvAmount = 0.35
	cfg.PositionEnv = env(80, 350, 0.45, 200)
	cfg.Unison = 2
	cfg.Detune = 9
	cfg.WarpMode = WarpBendUp
	cfg.Oversample = 1 // the corners and steps of the warp fold back at a high note
	cfg.Warp = 0.2
	cfg.Filter = LowPass
	cfg.Cutoff = 450
	cfg.Resonance = 0.3
	cfg.KeyTrack = 0.7
	cfg.FilterEnvAmount = 3.5
	cfg.FilterEnv = env(80, 350, 0.45, 200)
	cfg.VibratoRate = 5
	cfg.VibratoDepth = 0.06
	route(&cfg, 0, modmatrix.Velocity, "position", 0.2)
	route(&cfg, 1, modmatrix.Velocity, "cutoff", 0.2)
	route(&cfg, 2, modmatrix.Wheel, "warp", 0.5)
	route(&cfg, 3, modmatrix.Random, "detune", 0.1)
	route(&cfg, 4, modmatrix.Key, "cutoff", 0.5)
	cfg.AmpEnv = env(40, 100, 0.9, 200)
	cfg.Level = 0.7010 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// CelloPreset is a solo cello on the table of FM of a sawtooth: a warm saw with its octave under, the bow's rasp is the FM, which the
// position envelope throws in at the start of each note (position envelope, +0.3) and which settles; the touch presses the bow (slot 1,
// position, +0.25), the wheel opens the filter with the vibrato (slot 2, +0.3), a slow first LFO (0.2 Hz) lets the grit wander (slot 3,
// +0.1) and a random value a note moves the position of the octave (slot 4, +0.3); a slow bow and a heavy vibrato
func CelloPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.12
	cfg.PositionEnvAmount = 0.3
	cfg.PositionEnv = env(30, 350, 0.3, 300)
	cfg.Unison = 3
	cfg.Detune = 7
	cfg.Spread = 0.4
	cfg.OscBLevel = 0.5
	cfg.OscBOctave = -1
	cfg.OscBPosition = 0.6
	cfg.Filter = LowPass
	cfg.Cutoff = 1200
	cfg.KeyTrack = 0.7
	cfg.FilterEnvAmount = 0.8
	cfg.FilterEnv = env(250, 400, 0.6, 300)
	cfg.LFO1Rate = 0.2
	cfg.VibratoRate = 5
	cfg.VibratoDepth = 0.12
	route(&cfg, 0, modmatrix.Velocity, "position", 0.25)
	route(&cfg, 1, modmatrix.Wheel, "cutoff", 0.3)
	route(&cfg, 2, modmatrix.LFO1, "position", 0.1)
	route(&cfg, 3, modmatrix.Random, "oscBPosition", 0.3)
	cfg.AmpEnv = env(250, 100, 0.95, 300)
	cfg.Level = 0.5646 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// ViolinPreset is a solo violin on the table of phase distortion of a sawtooth: bright, a quick vibrato following the wheel in the
// filter and a bow that bites (the position envelope, +0.25, bends the table at the start of each note); the touch bends it further
// (slot 1, +0.3), the wheel opens the filter (slot 2, +0.35), a fast first LFO (5.4 Hz) shimmers the position with the vibrato (slot 3,
// +0.06), a random value a note detunes the pair (slot 4, +0.15) and the key brightens the high notes (slot 5, cutoff, +0.2)
func ViolinPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.45
	cfg.PositionEnvAmount = 0.25
	cfg.PositionEnv = env(1, 200, 0.4, 250)
	cfg.Unison = 2
	cfg.Detune = 6
	cfg.Spread = 0.4
	cfg.Filter = LowPass
	cfg.Cutoff = 3500
	cfg.KeyTrack = 1
	cfg.VibratoRate = 5.8
	cfg.VibratoDepth = 0.2
	cfg.LFO1Rate = 5.4
	cfg.FilterEnvAmount = 1
	cfg.FilterEnv = env(1, 150, 0.5, 200)
	route(&cfg, 0, modmatrix.Velocity, "position", 0.3)
	route(&cfg, 1, modmatrix.Wheel, "cutoff", 0.35)
	route(&cfg, 2, modmatrix.LFO1, "position", 0.06)
	route(&cfg, 3, modmatrix.Random, "detune", 0.15)
	route(&cfg, 4, modmatrix.Key, "cutoff", 0.2)
	cfg.AmpEnv = env(90, 100, 0.95, 250)
	cfg.Level = 0.3570 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// Organs and winds

// DrawbarOrganPreset is a drawbar organ with a key click: its own table, from a soft registration
// to the full organ, the click a quick flick towards the full registration, and the slight
// wobble of a rotating speaker. It ignores the table it is given
func DrawbarOrganPreset(*Table) Config {
	ownTables()
	cfg := preset(drawbarTable)
	cfg.Position = 0.5
	cfg.PositionEnvAmount = 0.4
	cfg.PositionEnv = env(1, 60, 0, 50)
	cfg.SubLevel = 0.2
	cfg.VibratoRate = 6.2
	cfg.VibratoDepth = 0.05
	cfg.AmpEnv = env(4, 100, 1, 50)
	cfg.Level = 0.6183 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// ChurchOrganPreset is a pipe organ: its own table from a flute to a full principal chorus, a
// 16' pedal under, a breath of attack and a long release. It ignores the table it is given
func ChurchOrganPreset(*Table) Config {
	ownTables()
	cfg := preset(pipesTable)
	cfg.Position = 0.7
	cfg.Unison = 2
	cfg.Detune = 5
	cfg.Spread = 0.6
	cfg.OscBLevel = 0.5
	cfg.OscBOctave = -1
	cfg.OscBPosition = 0.2
	cfg.Filter = LowPass
	cfg.Cutoff = 6000
	cfg.AmpEnv = env(60, 100, 1, 400)
	cfg.Level = 0.6491 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// PercOrganPreset is a rock organ: the drawbars out and a decaying third harmonic percussion that
// bites at every note. It ignores the table it is given
func PercOrganPreset(*Table) Config {
	ownTables()
	cfg := preset(drawbarTable)
	cfg.Position = 0.85
	cfg.OscBLevel = 0.05
	cfg.OscBOctave = 1
	cfg.OscBSemi = 7
	cfg.OscBPosition = 0.2
	cfg.FilterEnv = env(1, 250, 0, 100)
	route(&cfg, 0, modmatrix.FilterEnv, "oscBLevel", 0.5)
	cfg.AmpEnv = env(2, 100, 1, 40)
	cfg.Level = 0.6465 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// ClarinetPreset is a clarinet: its own table of odd harmonics, darkest in the low register and
// brighter as it is blown harder. It ignores the table it is given
func ClarinetPreset(*Table) Config {
	ownTables()
	cfg := preset(reedTable)
	cfg.Position = 0.3
	route(&cfg, 0, modmatrix.Velocity, "position", 0.4)
	cfg.Filter = LowPass
	cfg.Cutoff = 2500
	cfg.KeyTrack = 0.8
	cfg.VibratoRate = 5
	cfg.VibratoDepth = 0.05
	cfg.AmpEnv = env(50, 100, 0.9, 120)
	cfg.Level = 0.3176 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// FlutePreset is a breathy flute: its own, nearly pure table, a puff of the second harmonic and
// the phase wobbled by a sine for air. It ignores the table it is given
func FlutePreset(*Table) Config {
	ownTables()
	cfg := preset(fluteTable)
	cfg.Position = 0.2
	cfg.PositionEnvAmount = 0.3
	cfg.PositionEnv = env(1, 150, 0, 100)
	cfg.WarpMode = WarpFMSine
	cfg.Oversample = 2 // the FM of the warp folds back at a high note
	cfg.Warp = 0.04
	cfg.VibratoRate = 5.3
	cfg.VibratoDepth = 0.08
	cfg.AmpEnv = env(80, 100, 0.95, 150)
	cfg.Level = 0.3590 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// Arps

// ArpPluckPreset is for arpeggios: short, the filter and the fold of the phase snapping closed, and
// a new random brightness at every note
func ArpPluckPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.5
	cfg.Unison = 2
	cfg.Detune = 10
	cfg.WarpMode = WarpMirror
	cfg.Oversample = 1 // the corners and steps of the warp fold back at a high note
	cfg.Filter = LowPass
	cfg.Cutoff = 800
	cfg.Resonance = 0.25
	cfg.FilterEnvAmount = 3
	cfg.FilterEnv = env(1, 140, 0, 80)
	route(&cfg, 0, modmatrix.FilterEnv, "warp", 0.3)
	route(&cfg, 1, modmatrix.Random, "position", 0.25)
	cfg.AmpEnv = env(1, 220, 0, 80)
	cfg.Level = 1.1347 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// ArpGlassPreset is a glassy arpeggio voice on a table of stacked FM: a bright FM ping with a different amount of bite at every note (slot 1,
// filter envelope to the warp, +0.25; slot 2, a random value, +0.15); the position envelope takes the ping from bright to round (+0.3, RC),
// the touch moves the position (slot 3, +0.25), the key moves it for the high notes (slot 4, +0.3) and the wheel opens the filter (slot 5, +0.3)
func ArpGlassPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.15
	cfg.PositionEnvAmount = 0.3
	cfg.PositionEnv = rcEnv(1, 250, 0, 100)
	cfg.WarpMode = WarpFMSine
	cfg.Oversample = 2 // the FM of the warp folds back at a high note
	cfg.Warp = 0.05
	cfg.Filter = LowPass
	cfg.Cutoff = 5000
	cfg.FilterEnv = env(1, 200, 0, 100)
	route(&cfg, 0, modmatrix.FilterEnv, "warp", 0.25)
	route(&cfg, 1, modmatrix.Random, "warp", 0.15)
	route(&cfg, 2, modmatrix.Velocity, "position", 0.25)
	route(&cfg, 3, modmatrix.Key, "position", 0.3)
	route(&cfg, 4, modmatrix.Wheel, "cutoff", 0.3)
	cfg.AmpEnv = env(1, 350, 0, 150)
	cfg.Level = 0.9351 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// Drones

// DarkDronePreset is a cavern on the table of a plucked string dying away: seven slow oscillators, a sub, a second stack an octave down,
// the filter breathing almost shut (slot 1); the position rests at the soft end and a very slow first LFO (0.04 Hz) lets the harsher
// frames in (slot 2, position, unipolar, -0.4), the second LFO (0.027 Hz) does the same for the lower stack (slot 3, position B,
// unipolar, -0.5), a random value a note moves it (slot 4, +0.15) and the wheel opens the filter (slot 5, +0.3)
func DarkDronePreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.9
	cfg.Unison = 7
	cfg.Detune = 14
	cfg.Spread = 1
	cfg.SubLevel = 0.6
	cfg.OscBLevel = 0.4
	cfg.OscBOctave = -1
	cfg.OscBPosition = 0.85
	cfg.Filter = LowPass
	cfg.Cutoff = 400
	cfg.Resonance = 0.2
	cfg.KeyTrack = 0.2
	cfg.LFO1Rate = 0.04
	cfg.LFO2Rate = 0.027
	route(&cfg, 0, modmatrix.LFO1, "cutoff", 0.1)
	routeUni(&cfg, 1, modmatrix.LFO1, "position", -0.4)
	routeUni(&cfg, 2, modmatrix.LFO2, "oscBPosition", -0.5)
	route(&cfg, 3, modmatrix.Random, "position", 0.15)
	route(&cfg, 4, modmatrix.Wheel, "cutoff", 0.3)
	cfg.AmpEnv = env(4000, 100, 1, 5000)
	cfg.Level = 1.0531 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// TensionDronePreset is uneasy on a table of folding with an offset: a second oscillator a tritone away, the phase folding slowly (slot
// 1, second LFO, warp, +0.3) and the first LFO (0.05 Hz) carries the position on (slot 2, unipolar, +0.4) while the second takes the
// tritone through the table (slot 3, position B, unipolar, +0.5); the wheel tightens the fold (slot 4, warp, +0.3), the touch moves the
// position (slot 5, +0.2) and a random value a note detunes the tritone (slot 6, +0.3)
func TensionDronePreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.3
	cfg.Unison = 3
	cfg.Detune = 20
	cfg.Spread = 0.9
	cfg.OscBLevel = 0.7
	cfg.OscBSemi = 6
	cfg.OscBPosition = 0.5
	cfg.WarpMode = WarpMirror
	cfg.Oversample = 1 // the corners and steps of the warp fold back at a high note
	cfg.Warp = 0.2
	cfg.Filter = LowPass
	cfg.Cutoff = 1800
	cfg.LFO1Rate = 0.05
	cfg.LFO2Rate = 0.07
	route(&cfg, 0, modmatrix.LFO2, "warp", 0.3)
	routeUni(&cfg, 1, modmatrix.LFO1, "position", 0.4)
	routeUni(&cfg, 2, modmatrix.LFO2, "oscBPosition", 0.5)
	route(&cfg, 3, modmatrix.Wheel, "warp", 0.3)
	route(&cfg, 4, modmatrix.Velocity, "position", 0.2)
	route(&cfg, 5, modmatrix.Random, "oscBDetune", 0.3)
	cfg.AmpEnv = env(3000, 100, 1, 4000)
	cfg.Level = 0.9792 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// Effects

// WindFXPreset is wind on a table that saturates more with the position: heavy phase modulation turns seven oscillators to noise, a
// bandpass wanders over it (slot 1) and the first LFO (0.2 Hz) swells the position, from clean to saturated (slot 2, +0.35); a second
// LFO (0.13 Hz) gusts (slot 3, unipolar, level, -0.3); the wheel opens the band (slot 4, cutoff, +0.4), the touch opens it too (slot 5,
// +0.25) and a random value a note picks the colour (slot 6, position, +0.2)
func WindFXPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.5
	cfg.WarpMode = WarpFMSine
	cfg.Warp = 0.95
	cfg.Unison = 7
	cfg.Detune = 100
	cfg.Spread = 1
	cfg.Filter = BandPass
	cfg.Cutoff = 800
	cfg.Resonance = 0.3
	cfg.KeyTrack = 0.2
	cfg.LFO1Rate = 0.2
	cfg.LFO2Rate = 0.13
	route(&cfg, 0, modmatrix.LFO1, "cutoff", 0.3)
	route(&cfg, 1, modmatrix.LFO1, "position", 0.35)
	routeUni(&cfg, 2, modmatrix.LFO2, "level", -0.3)
	route(&cfg, 3, modmatrix.Wheel, "cutoff", 0.4)
	route(&cfg, 4, modmatrix.Velocity, "cutoff", 0.25)
	route(&cfg, 5, modmatrix.Random, "position", 0.2)
	cfg.AmpEnv = env(2500, 100, 1, 3000)
	cfg.Level = 1.4305 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}
