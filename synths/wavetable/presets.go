package wavetable

import (
	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// Presets take the table to play, the character comes from the settings so every preset works
// with any table. The position is where the preset starts, tables differ a lot in what they hold
// along their frames, so try moving it. Most presets are made for a table of their own (gen.For gives
// it, from gen.PresetTables): the Level is calibrated on that table and the moving position is heard
// best there, on another table the preset still plays but sounds different and louder or quieter

// Presets maps preset names to their constructors
var Presets = map[string]func(table *Table) Config{
	"pad":     PadPreset,
	"lead":    LeadPreset,
	"pluck":   PluckPreset,
	"bass":    BassPreset,
	"growl":   GrowlPreset,
	"sweep":   SweepPreset,
	"keys":    KeysPreset,
	"anthem":  AnthemPreset,
	"strings": StringsPreset,
	"vox":     VoxPreset,
	"brass":   BrassPreset,
	"organ":   OrganPreset,
	"reese":   ReesePreset,
	"acid":    AcidPreset,
	"stab":    StabPreset,
	"drone":   DronePreset,
	"glass":   GlassPreset,
	"riser":   RiserPreset,

	"subBass":      SubBassPreset,
	"wobbleBass":   WobbleBassPreset,
	"fmBass":       FMBassPreset,
	"syncBass":     SyncBassPreset,
	"hooverBass":   HooverBassPreset,
	"syncLead":     SyncLeadPreset,
	"mirrorLead":   MirrorLeadPreset,
	"fmLead":       FMLeadPreset,
	"superLead":    SuperLeadPreset,
	"thereminLead": ThereminLeadPreset,
	"glassPad":     GlassPadPreset,
	"evolvingPad":  EvolvingPadPreset,
	"voxPad":       VoxPadPreset,
	"ensemblePad":  EnsemblePadPreset,
	"darkPad":      DarkPadPreset,
	"shimmerPad":   ShimmerPadPreset,
	"choirPad":     ChoirPadPreset,
	"syncPluck":    SyncPluckPreset,
	"fmPluck":      FMPluckPreset,
	"harpPluck":    HarpPluckPreset,
	"marimba":      MarimbaPreset,
	"tineKeys":     TineKeysPreset,
	"clavKeys":     ClavKeysPreset,
	"musicBox":     MusicBoxPreset,
	"fmBell":       FMBellPreset,
	"tubularBell":  TubularBellPreset,
	"brassSection": BrassSectionPreset,
	"synthBrass":   SynthBrassPreset,
	"cello":        CelloPreset,
	"violin":       ViolinPreset,
	"drawbarOrgan": DrawbarOrganPreset,
	"churchOrgan":  ChurchOrganPreset,
	"percOrgan":    PercOrganPreset,
	"clarinet":     ClarinetPreset,
	"flute":        FlutePreset,
	"arpPluck":     ArpPluckPreset,
	"arpGlass":     ArpGlassPreset,
	"darkDrone":    DarkDronePreset,
	"tensionDrone": TensionDronePreset,
	"windFx":       WindFXPreset,
}

func preset(table *Table) Config {
	cfg := DefaultConfig()
	cfg.Table = table
	return cfg
}

// PadPreset is a wide, slow pad on a table of doubled phase distortion: the built-in position LFO (0.07 Hz) drifts around the start, the
// first LFO (0.13 Hz) only carries the position on (slot 1, unipolar, +0.35), the touch pushes it further (slot 2, +0.2), the wheel
// opens the filter (slot 3, +0.3), the key closes it for the high notes (slot 4, -0.2) and a random value a note detunes the stack a little
// (slot 5, +0.12)
func PadPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.25
	cfg.PositionLFORate = 0.07
	cfg.PositionLFODepth = 0.15
	cfg.Unison = 5
	cfg.Detune = 18
	cfg.Spread = 0.9
	cfg.Filter = LowPass
	cfg.Cutoff = 3000
	cfg.Resonance = 0.1
	cfg.KeyTrack = 0.3
	cfg.LFO1Rate = 0.13
	cfg.AmpEnv = *adsr.NewSetting(1.0, 900.0, 0.9, 500.0, 1.0, 1800.0)
	routeUni(&cfg, 0, modmatrix.LFO1, "position", 0.35)
	route(&cfg, 1, modmatrix.Velocity, "position", 0.2)
	route(&cfg, 2, modmatrix.Wheel, "cutoff", 0.3)
	route(&cfg, 3, modmatrix.Key, "cutoff", -0.2)
	route(&cfg, 4, modmatrix.Random, "detune", 0.12)
	cfg.Level = 0.5521 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// LeadPreset is a singing lead on a table of bent phase: the filter envelope also bends the position at every note (slot 1, filter
// envelope to position, +0.3) and the position envelope settles it, the wheel bends it further (slot 2, +0.4), the touch bends it (slot
// 3, +0.25) and opens the filter (slot 4, +0.2), a second LFO (4.3 Hz) breathes the position a little (slot 5, unipolar, +0.08) and the
// key brightens the high notes (slot 6, +0.2)
func LeadPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.25
	cfg.PositionEnvAmount = 0.2
	cfg.PositionEnv = env(1, 450, 0.3, 300)
	cfg.Unison = 3
	cfg.Detune = 12
	cfg.Spread = 0.5
	cfg.Filter = LowPass
	cfg.Cutoff = 2500
	cfg.Resonance = 0.25
	cfg.FilterEnvAmount = 1
	cfg.FilterEnv = *adsr.NewSetting(1.0, 10.0, 0.4, 400.0, 1.0, 300.0)
	cfg.VibratoRate = 5.5
	cfg.VibratoDepth = 0.12
	cfg.Glide = 60
	cfg.LFO2Rate = 4.3
	cfg.AmpEnv = *adsr.NewSetting(1.0, 10.0, 0.85, 200.0, 1.0, 250.0)
	route(&cfg, 0, modmatrix.FilterEnv, "position", 0.3)
	route(&cfg, 1, modmatrix.Wheel, "position", 0.4)
	route(&cfg, 2, modmatrix.Velocity, "position", 0.25)
	route(&cfg, 3, modmatrix.Velocity, "cutoff", 0.2)
	routeUni(&cfg, 4, modmatrix.LFO2, "position", 0.08)
	route(&cfg, 5, modmatrix.Key, "cutoff", 0.2)
	cfg.Level = 0.5110 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// PluckPreset is a bright pluck on a table of FM of a sawtooth: the position jumps up the table at every note and falls back on an RC
// envelope (position envelope, +0.6), while the filter closes; the touch pushes the start further (slot 1, +0.3) and opens the filter
// (slot 2, +0.25), the key closes the filter for the high notes (slot 3, -0.2), the wheel moves the position (slot 4, +0.3) and a random
// value a note moves the position of a thin second oscillator an octave up (slot 5, +0.5)
func PluckPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.1
	cfg.PositionEnvAmount = 0.6
	cfg.PositionEnv = rcEnv(1, 320, 0, 200)
	cfg.OscBLevel = 0.2
	cfg.OscBOctave = 1
	cfg.OscBPosition = 0.3
	cfg.Unison = 2
	cfg.Detune = 8
	cfg.Spread = 0.6
	cfg.Filter = LowPass
	cfg.Cutoff = 500
	cfg.Resonance = 0.2
	cfg.KeyTrack = 0.4
	cfg.FilterEnvAmount = 4
	cfg.FilterEnv = *adsr.NewSetting(1.0, 1.0, 0.0, 250.0, 1.0, 200.0)
	cfg.AmpEnv = *adsr.NewSetting(1.0, 2.0, 0.0, 700.0, 1.0, 200.0)
	route(&cfg, 0, modmatrix.Velocity, "position", 0.3)
	route(&cfg, 1, modmatrix.Velocity, "cutoff", 0.25)
	route(&cfg, 2, modmatrix.Key, "cutoff", -0.2)
	route(&cfg, 3, modmatrix.Wheel, "position", 0.3)
	route(&cfg, 4, modmatrix.Random, "oscBPosition", 0.5)
	cfg.Level = 0.9425 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// BassPreset is a solid bass on a phase distortion saw: a sine sub under one oscillator, a lowpass that snaps shut and a position that
// snaps with it (position envelope, +0.4, falling as the note settles); the touch pushes the position further (slot 1, velocity, +0.3)
// and opens the filter (slot 2, +0.2), the key opens the filter on the high notes (slot 3, +0.25), a random value for each note moves
// the position a little (slot 4, +0.1) and the wheel brings in the sub (slot 5, +0.3)
func BassPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.15
	cfg.PositionEnvAmount = 0.4
	cfg.PositionEnv = rcEnv(1, 220, 0.1, 150)
	cfg.SubLevel = 0.5
	cfg.Filter = LowPass
	cfg.Cutoff = 300
	cfg.Resonance = 0.3
	cfg.KeyTrack = 0.5
	cfg.FilterEnvAmount = 3
	cfg.FilterEnv = *adsr.NewSetting(1.0, 2.0, 0.1, 220.0, 1.0, 150.0)
	cfg.Glide = 20
	cfg.AmpEnv = *adsr.NewSetting(1.0, 3.0, 0.8, 200.0, 1.0, 100.0)
	route(&cfg, 0, modmatrix.Velocity, "position", 0.3)
	route(&cfg, 1, modmatrix.Velocity, "cutoff", 0.2)
	route(&cfg, 2, modmatrix.Key, "cutoff", 0.25)
	route(&cfg, 3, modmatrix.Random, "position", 0.1)
	route(&cfg, 4, modmatrix.Wheel, "subLevel", 0.3)
	cfg.Level = 0.3715 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// GrowlPreset is a moving bass on a table of FM'd saws: a fast LFO rocks the position (4 Hz, +-0.3), the first LFO (0.7 Hz, unipolar)
// carries it slowly on (slot 1, +0.4) and the wheel quickens that LFO (slot 2, +0.6); a random value for each note moves the position of
// oscillator B an octave down (slot 3, +0.5), the touch brings up the resonance (slot 4, +0.2) and the wheel opens the filter (slot 5, +0.3)
func GrowlPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.3
	cfg.PositionLFORate = 4
	cfg.PositionLFODepth = 0.3
	cfg.Unison = 2
	cfg.Detune = 10
	cfg.Spread = 0.4
	cfg.SubLevel = 0.4
	cfg.OscBLevel = 0.3
	cfg.OscBOctave = -1
	cfg.OscBPosition = 0.4
	cfg.LFO1Rate = 0.7
	cfg.Filter = LowPass
	cfg.Cutoff = 1800
	cfg.Resonance = 0.35
	cfg.Glide = 30
	cfg.AmpEnv = *adsr.NewSetting(1.0, 3.0, 0.9, 200.0, 1.0, 120.0)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "position", Amount: 0.4, Unipolar: true}
	route(&cfg, 1, modmatrix.Wheel, "lfo1Rate", 0.6)
	route(&cfg, 2, modmatrix.Random, "oscBPosition", 0.5)
	route(&cfg, 3, modmatrix.Velocity, "resonance", 0.2)
	route(&cfg, 4, modmatrix.Wheel, "cutoff", 0.3)
	cfg.Level = 0.3950 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// SweepPreset is an evolving texture on a table that walks one harmonic at a time: the position travels through the table over four
// seconds and back on release (position envelope), the first LFO (0.2 Hz) takes a second oscillator an octave up through the harmonics
// alongside (slot 1, position B, unipolar, +0.8), the touch starts the walk further on (slot 2, +0.15), the wheel opens the filter (slot
// 3, +0.4), a random value a note detunes the stack (slot 4, +0.12) and the key closes the filter for the high notes (slot 5, -0.2)
func SweepPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0
	cfg.PositionEnvAmount = 1
	cfg.PositionEnv = *adsr.NewSetting(1.0, 4000.0, 1.0, 10.0, 1.0, 3000.0)
	cfg.OscBLevel = 0.3
	cfg.OscBOctave = 1
	cfg.OscBPosition = 0
	cfg.Unison = 3
	cfg.Detune = 10
	cfg.Spread = 0.8
	cfg.Filter = LowPass
	cfg.Cutoff = 3500
	cfg.Resonance = 0.15
	cfg.KeyTrack = 0.3
	cfg.LFO1Rate = 0.2
	cfg.AmpEnv = *adsr.NewSetting(1.0, 600.0, 0.9, 500.0, 1.0, 2500.0)
	routeUni(&cfg, 0, modmatrix.LFO1, "oscBPosition", 0.8)
	route(&cfg, 1, modmatrix.Velocity, "position", 0.15)
	route(&cfg, 2, modmatrix.Wheel, "cutoff", 0.4)
	route(&cfg, 3, modmatrix.Random, "detune", 0.12)
	route(&cfg, 4, modmatrix.Key, "cutoff", -0.2)
	cfg.Level = 0.6420 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// KeysPreset is a bell like key on a table of three FM operators in a chain: a slightly detuned pair, no filter, a struck attack and a
// long decay that takes the table from its busy end towards the plain tone (position envelope, +0.35, RC); a hard touch starts further
// in (slot 1, +0.3), the key brings the high notes down the table sooner (slot 2, key to position, -0.25), the wheel brings in a thin
// second oscillator two octaves up (slot 3, level B, +0.4) whose position a random value a note moves (slot 4, +0.5)
func KeysPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.15
	cfg.PositionEnvAmount = +0.35
	cfg.PositionEnv = rcEnv(1, 1400, 0, 600)
	cfg.OscBLevel = 0
	cfg.OscBOctave = 2
	cfg.OscBPosition = 0.3
	cfg.Unison = 2
	cfg.Detune = 6
	cfg.Spread = 0.5
	cfg.AmpEnv = *adsr.NewSetting(1.0, 2.0, 0.0, 1800.0, 1.0, 500.0)
	route(&cfg, 0, modmatrix.Velocity, "position", 0.3)
	route(&cfg, 1, modmatrix.Key, "position", -0.25)
	route(&cfg, 2, modmatrix.Wheel, "oscBLevel", 0.4)
	route(&cfg, 3, modmatrix.Random, "oscBPosition", 0.5)
	cfg.Level = 0.4999 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// AnthemPreset is a huge stack on a table that saturates more with the position: seven oscillators wide apart, for chords that fill the
// room; the first LFO (0.2 Hz) pushes the position on and the filter envelope with it (slots 1 and 2, +0.25 unipolar and +0.2), the
// touch digs in (slot 3, +0.25), the wheel opens the filter (slot 4, +0.35), the key closes it for the high notes (slot 5, -0.2) and a
// slow second LFO (0.09 Hz) spreads the detune (slot 6, unipolar, +0.2)
func AnthemPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.45
	cfg.Unison = 7
	cfg.Detune = 35
	cfg.Spread = 1
	cfg.Filter = LowPass
	cfg.Cutoff = 4000
	cfg.Resonance = 0.15
	cfg.FilterEnvAmount = 0.5
	cfg.FilterEnv = *adsr.NewSetting(1.0, 300.0, 0.5, 800.0, 1.0, 600.0)
	cfg.LFO1Rate = 0.2
	cfg.LFO2Rate = 0.09
	cfg.AmpEnv = *adsr.NewSetting(1.0, 30.0, 0.9, 300.0, 1.0, 700.0)
	routeUni(&cfg, 0, modmatrix.LFO1, "position", 0.25)
	route(&cfg, 1, modmatrix.FilterEnv, "position", 0.2)
	route(&cfg, 2, modmatrix.Velocity, "position", 0.25)
	route(&cfg, 3, modmatrix.Wheel, "cutoff", 0.35)
	route(&cfg, 4, modmatrix.Key, "cutoff", -0.2)
	routeUni(&cfg, 5, modmatrix.LFO2, "detune", 0.2)
	cfg.Level = 0.3148 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// StringsPreset is a string section on a table of a sawtooth with stretching partials: five gently detuned oscillators, a slow bow, a
// soft lowpass and a little vibrato; the position rests close to the plain sawtooth, the built-in LFO (0.15 Hz) and a slower first LFO
// (slot 1, unipolar, +0.2) lean it towards the metallic end, the bow's pressure does the same (slot 2, velocity, +0.25), the wheel opens
// the filter (slot 3, +0.35), the key moves the high notes towards the plain sawtooth (slot 4, -0.15) and a random value a note
// detunes the section (slot 5, +0.1)
func StringsPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.2
	cfg.PositionLFORate = 0.15
	cfg.PositionLFODepth = 0.08
	cfg.Unison = 5
	cfg.Detune = 12
	cfg.Spread = 0.8
	cfg.Filter = LowPass
	cfg.Cutoff = 2200
	cfg.Resonance = 0.1
	cfg.KeyTrack = 0.6
	cfg.VibratoRate = 5
	cfg.VibratoDepth = 0.06
	cfg.LFO1Rate = 0.09
	cfg.AmpEnv = *adsr.NewSetting(1.0, 350.0, 0.9, 300.0, 1.0, 700.0)
	routeUni(&cfg, 0, modmatrix.LFO1, "position", 0.2)
	route(&cfg, 1, modmatrix.Velocity, "position", 0.25)
	route(&cfg, 2, modmatrix.Wheel, "cutoff", 0.35)
	route(&cfg, 3, modmatrix.Key, "position", -0.15)
	route(&cfg, 4, modmatrix.Random, "detune", 0.1)
	cfg.Level = 0.8635 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// VoxPreset is a vocal like lead on the table of vowels: a resonant bandpass picks out a formant while the position drifts between the
// vowels (built-in LFO, 0.4 Hz), with vibrato; the position envelope opens the first vowel as the note starts, the wheel sings another
// (slot 1, +0.5), a random value a note picks the vowel (slot 2, +0.2), the touch brightens the formant (slot 3, cutoff, +0.25), the
// key moves the formant with the note (slot 4, +0.3) and a second LFO (3.1 Hz) shakes the vowel a little (slot 5, +0.06)
func VoxPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.4
	cfg.PositionEnvAmount = 0.2
	cfg.PositionEnv = env(1, 250, 0.4, 300)
	cfg.PositionLFORate = 0.4
	cfg.PositionLFODepth = 0.12
	cfg.Unison = 3
	cfg.Detune = 8
	cfg.Spread = 0.5
	cfg.Filter = BandPass
	cfg.Cutoff = 1100
	cfg.Resonance = 0.55
	cfg.KeyTrack = 0.2
	cfg.VibratoRate = 5.2
	cfg.VibratoDepth = 0.15
	cfg.Glide = 50
	cfg.LFO2Rate = 3.1
	cfg.AmpEnv = *adsr.NewSetting(1.0, 60.0, 0.85, 300.0, 1.0, 350.0)
	route(&cfg, 0, modmatrix.Wheel, "position", 0.5)
	route(&cfg, 1, modmatrix.Random, "position", 0.2)
	route(&cfg, 2, modmatrix.Velocity, "cutoff", 0.25)
	route(&cfg, 3, modmatrix.Key, "cutoff", 0.3)
	route(&cfg, 4, modmatrix.LFO2, "position", 0.06)
	cfg.Level = 1.7968 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// BrassPreset is a brass section on a table of FM: the filter swells open during the attack and settles back, like players digging in,
// and the position swells with it (position envelope, +0.25); the touch digs in further (slot 1, position, +0.3, and slot 2, cutoff,
// +0.2), the wheel adds bite (slot 3, +0.3), a random value a note detunes the players (slot 4, +0.15) and the key closes the
// filter for the high notes (slot 5, -0.15)
func BrassPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.35
	cfg.PositionEnvAmount = 0.25
	cfg.PositionEnv = env(90, 400, 0.5, 250)
	cfg.Unison = 3
	cfg.Detune = 10
	cfg.Spread = 0.6
	cfg.Filter = LowPass
	cfg.Cutoff = 600
	cfg.Resonance = 0.15
	cfg.KeyTrack = 0.7
	cfg.FilterEnvAmount = 2.5
	cfg.FilterEnv = *adsr.NewSetting(1.0, 90.0, 0.5, 400.0, 1.0, 250.0)
	cfg.VibratoRate = 4.5
	cfg.VibratoDepth = 0.05
	cfg.AmpEnv = *adsr.NewSetting(1.0, 50.0, 0.85, 300.0, 1.0, 250.0)
	route(&cfg, 0, modmatrix.Velocity, "position", 0.3)
	route(&cfg, 1, modmatrix.Velocity, "cutoff", 0.2)
	route(&cfg, 2, modmatrix.Wheel, "position", 0.3)
	route(&cfg, 3, modmatrix.Random, "detune", 0.15)
	route(&cfg, 4, modmatrix.Key, "cutoff", -0.15)
	cfg.Level = 0.3951 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// OrganPreset is a steady organ on a table of drawbars: one oscillator with a sub, no filter, full sustain and a fast release; the wheel
// pulls the drawbars out (slot 1, position, +0.6), the touch pulls a few (slot 2, +0.15), the key lets the high notes sound fewer of
// them (slot 3, -0.2) and a fast first LFO (6.6 Hz) is the rotary speaker, a wobble in the pitch and the position (slots 4 and 5,
// +0.012 and unipolar +0.05)
func OrganPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.2
	cfg.SubLevel = 0.3
	cfg.LFO1Rate = 6.6
	cfg.AmpEnv = *adsr.NewSetting(1.0, 8.0, 1.0, 10.0, 1.0, 60.0)
	route(&cfg, 0, modmatrix.Wheel, "position", 0.6)
	route(&cfg, 1, modmatrix.Velocity, "position", 0.15)
	route(&cfg, 2, modmatrix.Key, "position", -0.2)
	route(&cfg, 3, modmatrix.LFO1, "pitch", 0.012)
	routeUni(&cfg, 4, modmatrix.LFO1, "position", 0.05)
	cfg.Level = 0.4602 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// ReesePreset is a reese bass on a stretched table: two oscillators detuned far apart so they beat and phase, kept narrow, with a sine sub
// under a dark lowpass; the first LFO (0.15 Hz, unipolar) carries the position slowly on (slot 1, +0.5) and the second (0.23 Hz, unipolar)
// that of oscillator B, an octave down (slot 2, +0.6), the touch opens the filter (slot 3, +0.25), the wheel widens the detune (slot 4, +0.4)
// and a random value for each note starts the position elsewhere (slot 5, +0.2)
func ReesePreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.3
	cfg.PositionLFORate = 0.2
	cfg.PositionLFODepth = 0.1
	cfg.Unison = 2
	cfg.Detune = 28
	cfg.Spread = 0.2
	cfg.SubLevel = 0.5
	cfg.OscBLevel = 0.35
	cfg.OscBOctave = -1
	cfg.OscBDetune = 12
	cfg.OscBPosition = 0.2
	cfg.LFO1Rate = 0.15
	cfg.LFO2Rate = 0.23
	cfg.Filter = LowPass
	cfg.Cutoff = 700
	cfg.Resonance = 0.2
	cfg.KeyTrack = 0.3
	cfg.Glide = 40
	cfg.AmpEnv = *adsr.NewSetting(1.0, 5.0, 0.9, 200.0, 1.0, 150.0)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "position", Amount: 0.5, Unipolar: true}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "oscBPosition", Amount: 0.6, Unipolar: true}
	route(&cfg, 2, modmatrix.Velocity, "cutoff", 0.25)
	route(&cfg, 3, modmatrix.Wheel, "detune", 0.4)
	route(&cfg, 4, modmatrix.Random, "position", 0.2)
	cfg.Level = 0.5234 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// AcidPreset is a squelchy bass line: a resonant lowpass that snaps open at every note and glide
// between notes
func AcidPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.7
	cfg.Filter = LowPass
	cfg.Cutoff = 250
	cfg.Resonance = 0.8
	cfg.KeyTrack = 0.4
	cfg.FilterEnvAmount = 4
	cfg.FilterEnv = *adsr.NewSetting(1.0, 1.0, 0.0, 180.0, 1.0, 100.0)
	cfg.Glide = 60
	cfg.AmpEnv = *adsr.NewSetting(1.0, 2.0, 0.7, 200.0, 1.0, 60.0)
	cfg.Level = 0.299 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// StabPreset is a short chord stab on a table of hard sync: four wide oscillators and a filter that closes fast, and the
// filter envelope takes the sync out of the position as it does (slot 1, +0.4); the touch pushes it (slot 2, +0.2) and opens the filter
// (slot 3, +0.25), a random value a note moves it (slot 4, +0.15), the wheel brings a second oscillator an octave up (slot 5, +0.4) and
// the key closes the filter for the high notes (slot 6, -0.15)
func StabPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.35
	cfg.OscBLevel = 0
	cfg.OscBOctave = 1
	cfg.OscBPosition = 0.6
	cfg.Unison = 4
	cfg.Detune = 22
	cfg.Spread = 0.9
	cfg.Filter = LowPass
	cfg.Cutoff = 800
	cfg.Resonance = 0.25
	cfg.FilterEnvAmount = 3
	cfg.FilterEnv = *adsr.NewSetting(1.0, 1.0, 0.0, 200.0, 1.0, 100.0)
	cfg.AmpEnv = *adsr.NewSetting(1.0, 2.0, 0.0, 350.0, 1.0, 150.0)
	route(&cfg, 0, modmatrix.FilterEnv, "position", 0.4)
	route(&cfg, 1, modmatrix.Velocity, "position", 0.2)
	route(&cfg, 2, modmatrix.Velocity, "cutoff", 0.25)
	route(&cfg, 3, modmatrix.Random, "position", 0.15)
	route(&cfg, 4, modmatrix.Wheel, "oscBLevel", 0.4)
	route(&cfg, 5, modmatrix.Key, "cutoff", -0.15)
	cfg.Level = 0.975 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// DronePreset is a slowly breathing drone on a table that crossfades between waves (sine, triangle, sawtooth, square): seven close
// oscillators, a very slow sweep through half the table (built-in LFO, 0.03 Hz) and a long fade in and out; a second oscillator an
// octave down wanders the table on its own (the second LFO, 0.083 Hz, slot 1, position B, unipolar, +0.8), the first LFO (0.047 Hz)
// carries the main position on (slot 2, unipolar, +0.3), a random value a note moves it (slot 3, +0.2), the wheel opens the filter
// (slot 4, +0.3) and the touch brings the sub (slot 5, +0.3)
func DronePreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.4
	cfg.PositionLFORate = 0.03
	cfg.PositionLFODepth = 0.35
	cfg.OscBLevel = 0.35
	cfg.OscBOctave = -1
	cfg.OscBPosition = 0.1
	cfg.Unison = 7
	cfg.Detune = 8
	cfg.Spread = 1
	cfg.SubLevel = 0.3
	cfg.Filter = LowPass
	cfg.Cutoff = 1500
	cfg.Resonance = 0.2
	cfg.KeyTrack = 0.2
	cfg.LFO1Rate = 0.047
	cfg.LFO2Rate = 0.083
	cfg.AmpEnv = *adsr.NewSetting(1.0, 3000.0, 1.0, 10.0, 1.0, 4000.0)
	routeUni(&cfg, 0, modmatrix.LFO2, "oscBPosition", 0.8)
	routeUni(&cfg, 1, modmatrix.LFO1, "position", 0.3)
	route(&cfg, 2, modmatrix.Random, "position", 0.2)
	route(&cfg, 3, modmatrix.Wheel, "cutoff", 0.3)
	route(&cfg, 4, modmatrix.Velocity, "subLevel", 0.3)
	cfg.Level = 0.4355 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// GlassPreset is a thin, airy bell on a table of three FM operators in a chain: a highpass removes the body, the table runs from the busy
// strike to the plain tone as the glass dies (position envelope, +0.4, RC); a hard strike starts further back (slot 1, +0.3), a random value a note
// gives a thin second oscillator an octave and a fifth up another colour (slot 2, position B, +0.5), the key moves the high notes
// along sooner (slot 3, -0.25) and the wheel lifts the highpass (slot 4, cutoff, +0.3)
func GlassPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0.05
	cfg.PositionEnvAmount = +0.40
	cfg.PositionEnv = rcEnv(1, 1500, 0, 600)
	cfg.OscBLevel = 0.25
	cfg.OscBOctave = 1
	cfg.OscBSemi = 7
	cfg.OscBPosition = 0.3
	cfg.Unison = 3
	cfg.Detune = 5
	cfg.Spread = 0.8
	cfg.Filter = HighPass
	cfg.Cutoff = 700
	cfg.Resonance = 0.2
	cfg.KeyTrack = 1
	cfg.AmpEnv = *adsr.NewSetting(1.0, 1.0, 0.0, 2200.0, 1.0, 800.0)
	route(&cfg, 0, modmatrix.Velocity, "position", 0.3)
	route(&cfg, 1, modmatrix.Random, "oscBPosition", 0.5)
	route(&cfg, 2, modmatrix.Key, "position", -0.25)
	route(&cfg, 3, modmatrix.Wheel, "cutoff", 0.3)
	cfg.Level = 0.5704 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// RiserPreset builds tension on a table of phase distortion that bends more and more: over six seconds the position climbs through the table while the
// filter opens and the stack spreads (the filter envelope detunes it, slot 1, +0.5, and brings the resonance up, slot 2, +0.3), hold a
// note to ride it up; the touch starts it further on (slot 3, +0.2), the wheel opens the filter (slot 4, +0.4), and a fast first LFO
// (7 Hz) flutters the position (slot 5, unipolar, +0.1)
func RiserPreset(table *Table) Config {
	cfg := preset(table)
	cfg.Position = 0
	cfg.PositionEnvAmount = 1
	cfg.PositionEnv = *adsr.NewSetting(1.0, 6000.0, 1.0, 10.0, 1.0, 500.0)
	cfg.Unison = 5
	cfg.Detune = 15
	cfg.Spread = 1
	cfg.Filter = LowPass
	cfg.Cutoff = 300
	cfg.Resonance = 0.3
	cfg.KeyTrack = 0
	cfg.FilterEnvAmount = 5
	cfg.FilterEnv = *adsr.NewSetting(1.0, 6000.0, 1.0, 10.0, 1.0, 500.0)
	cfg.LFO1Rate = 7
	cfg.AmpEnv = *adsr.NewSetting(1.0, 2000.0, 1.0, 10.0, 1.0, 600.0)
	route(&cfg, 0, modmatrix.FilterEnv, "detune", 0.5)
	route(&cfg, 1, modmatrix.FilterEnv, "resonance", 0.3)
	route(&cfg, 2, modmatrix.Velocity, "position", 0.2)
	route(&cfg, 3, modmatrix.Wheel, "cutoff", 0.4)
	routeUni(&cfg, 4, modmatrix.LFO1, "position", 0.1)
	cfg.Level = 0.5199 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}
