package vocal

import (
	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm/blocks/modmatrix"
	"github.com/almerlucke/psalm/blocks/voicefilter"
)

// The presets of this file lean on the modulation matrix. What the voice puts into it: the velocity, the key, the mod wheel, a random
// value per note, the envelope of the note (AmpEnv, and FilterEnv: the envelope of the filter when there is one), LFO1 (the sine of
// the vibrato, at VibratoRate, whatever its depth) and LFO2 (a sine at a fixed 2 Hz, only run when a slot takes it). The cutoff moves the
// filter after the formants (so the preset has one), detune and spread need more than one singer.

func init() {
	Presets["vowelBloom"] = VowelBloom
	Presets["driftingChoir"] = DriftingChoir
	Presets["breathingVowel"] = BreathingVowel
	Presets["gaspTremolo"] = GaspTremolo
	Presets["expressiveLead"] = ExpressiveLead
	Presets["formantPluck"] = FormantPluck
	Presets["cabledMorph"] = CabledMorph
	Presets["growlBass"] = GrowlBass
}

// vEnv is an envelope for the filter of a voice, times in milliseconds
func vEnv(attack, decay, sustain, release float64) adsr.Setting {
	return *adsr.NewSetting(1.0, attack, sustain, decay, 1.0, release)
}

// VowelBloom is a slow low pad on a closed "u" that opens as it swells: the amp envelope turns the vowel (slot 1, -1.8 steps at the
// peak, from the "u" to between "i" and "o"), the velocity brightens the voice (slot 2, +0.35), the mod wheel widens the vibrato (slot 3, up to 0.8 semitone) and the key
// takes air out of high notes and gives it to low ones (slot 4, -0.25 breath at the top of the keyboard, +0.25 at the bottom)
func VowelBloom() Config {
	cfg := Choir()
	cfg.Range, cfg.Vowel, cfg.Singers, cfg.Detune, cfg.Spread = Bass, 4, 2, 8, 0.9
	cfg.Attack, cfg.Release, cfg.VowelGlide = 1.6, 1.2, 0.5
	cfg.Brightness, cfg.VibratoDepth, cfg.Training = 0.55, 0.1, 0.5
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.AmpEnv, Dest: "vowel", Amount: -0.9}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "brightness", Amount: 0.7}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "vibratoDepth", Amount: 0.8}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Key, Dest: "breath", Amount: -0.5}
	cfg.Level = 1.86
	return cfg
}

// DriftingChoir is a drone of twelve singers that every note scatters differently: a random value per note spreads their tuning (slot 1,
// up to 24 cents more detune), tilts the vowel (slot 2, up to 0.4 step) and the width (slot 3, up to 0.3); the 2 Hz LFO2 sways the
// vowel (slot 4, +-0.25 step) and the mod wheel opens the width (slot 5, +0.5) and the detune (slot 6, up to 20 cents more)
func DriftingChoir() Config {
	cfg := Choir()
	cfg.Range, cfg.Vowel, cfg.Singers, cfg.Detune, cfg.Spread = Tenor, 3.5, 12, 8, 0.4
	cfg.Attack, cfg.Release, cfg.VowelGlide = 2.5, 2.5, 0.8
	cfg.Steady, cfg.VibratoDepth, cfg.Brightness = true, 0.05, 0.6
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Random, Dest: "detune", Amount: 0.6}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Random, Dest: "vowel", Amount: 0.2}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Random, Dest: "spread", Amount: 0.3}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "vowel", Amount: 0.125}
	cfg.Mods[4] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "spread", Amount: 0.5}
	cfg.Mods[5] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "detune", Amount: 0.5}
	cfg.Level = 2.57
	return cfg
}

// BreathingVowel is a voice that breathes on a slow cycle, one way: LFO1 (0.35 Hz, the vibrato's sine, taken as unipolar) only turns
// the vowel from the "o" it rests on towards the "u" (slot 1, up to 1.2 steps) and only adds air (slot 2, up to 0.3 breath), never below where they
// are set; the velocity brightens (slot 3, +0.2) and the key moves the vowel (slot 4, +-0.3 step)
func BreathingVowel() Config {
	cfg := Solo()
	cfg.Range, cfg.Vowel, cfg.VowelGlide = Tenor, 3, 0.1
	cfg.VibratoRate, cfg.VibratoDepth, cfg.Brightness, cfg.Breath = 0.35, 0.05, 0.3, 0.05
	cfg.Attack, cfg.Release = 0.4, 0.8
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "vowel", Amount: 0.6, Unipolar: true}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "breath", Amount: 0.6, Unipolar: true}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "brightness", Amount: 0.4}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Key, Dest: "vowel", Amount: 0.15}
	cfg.Level = 1
	return cfg
}

// GaspTremolo is a choir "a" that gasps at 2 Hz and only dips: LFO2 (2 Hz, unipolar) takes the level down from where it is set (slot 1,
// by up to 0.9 of it) and lets a little whisper in at each dip (slot 2, up to 0.25); the mod wheel turns the vowel from the "a" towards the "e" (slot 3, +1 step), the
// velocity brightens (slot 4, +0.25) and the key narrows the width of high notes (slot 5, -0.4)
func GaspTremolo() Config {
	cfg := Choir()
	cfg.Range, cfg.Vowel, cfg.Singers, cfg.Detune, cfg.Spread = Alto, 0, 5, 12, 0.7
	cfg.Attack, cfg.Release, cfg.Brightness = 0.15, 0.5, 0.45
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "level", Amount: -0.9, Unipolar: true}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "whisper", Amount: 0.25, Unipolar: true}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "vowel", Amount: 0.5}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "brightness", Amount: 0.5}
	cfg.Mods[4] = modmatrix.Slot{Src: modmatrix.Key, Dest: "spread", Amount: -0.4}
	cfg.Level = 1.38
	return cfg
}

// ExpressiveLead is a soprano lead played with the hand: the velocity moves the vowel on (slot 1, +1 step at full) and brightens it (slot 2,
// +0.3), the mod wheel brings in a wide vibrato (slot 3, up to a semitone) and opens a low pass filter (slot 4, +2 octaves), the key
// closes the same filter on low notes (slot 5, +-1 octave) and a random value per note tilts the pitch a few cents (slot 6, +-0.084 semitone)
func ExpressiveLead() Config {
	cfg := Solo()
	cfg.Range, cfg.Vowel, cfg.VowelGlide = Soprano, 0.6, 0.08
	cfg.Brightness, cfg.VibratoDepth, cfg.VibratoDelay, cfg.NaturalVibrato = 0.45, 0.05, 0.1, 0.4
	cfg.Training = 0.3
	cfg.Attack, cfg.Release = 0.03, 0.25
	cfg.Filter = voicefilter.Config{Type: voicefilter.LowPass, Cutoff: 500, Resonance: 0.15, EnvAmount: 0, KeyTrack: 1, Env: vEnv(5, 200, 1, 200)}
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "vowel", Amount: 0.5}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "brightness", Amount: 0.6}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "vibratoDepth", Amount: 1}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "cutoff", Amount: 0.5}
	cfg.Mods[4] = modmatrix.Slot{Src: modmatrix.Key, Dest: "cutoff", Amount: 0.25}
	cfg.Mods[5] = modmatrix.Slot{Src: modmatrix.Random, Dest: "pitch", Amount: 0.007}
	cfg.Level = 1.7
	return cfg
}

// FormantPluck is a short "ya" that closes as it dies: the filter envelope opens the cutoff (slot 1, +2 octaves at the peak) and the
// vowel (slot 2, +1.2 steps), the amp envelope starts the pitch a semitone flat (slot 3, -0.96) and lets it slide up into tune as the note dies, the velocity
// brightens (slot 4, +0.3) and a random value per note varies the vowel (slot 5, +-0.3 step)
func FormantPluck() Config {
	cfg := Solo()
	cfg.Range, cfg.Vowel, cfg.VowelGlide = Auto, 2, 0.03
	cfg.Brightness, cfg.VibratoDepth, cfg.Breath, cfg.Steady = 0.6, 0, 0.02, true
	cfg.Attack, cfg.Release = 0.005, 0.12
	cfg.Filter = voicefilter.Config{Type: voicefilter.LowPass, Cutoff: 800, Resonance: 0.25, EnvAmount: 0, KeyTrack: 1, Env: vEnv(2, 160, 0.05, 100)}
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.FilterEnv, Dest: "cutoff", Amount: 0.5}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.FilterEnv, Dest: "vowel", Amount: 0.6}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.AmpEnv, Dest: "pitch", Amount: -0.08}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "brightness", Amount: 0.6}
	cfg.Mods[4] = modmatrix.Slot{Src: modmatrix.Random, Dest: "vowel", Amount: 0.15}
	cfg.Level = 1.74
	return cfg
}

// CabledMorph is a held voice played by four cabled values: Ext 1 turns the vowel (slot 1, up to 2 steps), Ext 2 takes the voice into
// a whisper (slot 2), Ext 3 adds air (slot 3, up to 0.3) and Ext 4 widens the choir (slot 4); the velocity brightens (slot 5, +0.25).
// It rests with Ext 1 and 3 a little open
func CabledMorph() Config {
	cfg := Choir()
	cfg.Range, cfg.Vowel, cfg.Singers, cfg.Detune, cfg.Spread = Alto, 1, 4, 14, 0.2
	cfg.Attack, cfg.Release, cfg.VowelGlide, cfg.Brightness = 0.5, 1, 0.2, 0.4
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Ext1, Dest: "vowel", Amount: 1}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Ext2, Dest: "whisper", Amount: 0.8}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Ext3, Dest: "breath", Amount: 0.6}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Ext4, Dest: "spread", Amount: 0.8}
	cfg.Mods[4] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "brightness", Amount: 0.5}
	cfg.Ext = [modmatrix.Exts]float64{0.3, 0, 0.2, 0.5}
	cfg.Level = 2.09
	return cfg
}

// GrowlBass is a low, pressed voice that wobbles: LFO1 (3 Hz, the vibrato's sine) swings a low pass filter (slot 1, +-1 octave) and
// the vowel (slot 2, +-0.4 step), the mod wheel roughens it with a whisper (slot 3, up to 0.35) and drops the pitch (slot 4, down 3.6 semitones), the velocity brightens (slot 5, +0.3) and the key opens the filter on high notes (slot 6, +-1.5 octave)
func GrowlBass() Config {
	cfg := Solo()
	cfg.Range, cfg.Vowel, cfg.VowelGlide, cfg.FormantShift = Bass, 0.5, 0.1, 0.85
	cfg.Source, cfg.Rd, cfg.Brightness, cfg.Breath = 1, 0.5, 0.55, 0.03
	cfg.VibratoRate, cfg.VibratoDepth = 3, 0.02
	cfg.Attack, cfg.Release = 0.04, 0.2
	cfg.Filter = voicefilter.Config{Type: voicefilter.Ladder24, Cutoff: 700, Resonance: 0.35, EnvAmount: 0, KeyTrack: 0, Env: vEnv(5, 200, 1, 200)}
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "cutoff", Amount: 0.25}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "vowel", Amount: 0.2}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "whisper", Amount: 0.35}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "pitch", Amount: -0.3}
	cfg.Mods[4] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "brightness", Amount: 0.6}
	cfg.Mods[5] = modmatrix.Slot{Src: modmatrix.Key, Dest: "cutoff", Amount: 0.375}
	cfg.Level = 2.51
	return cfg
}
