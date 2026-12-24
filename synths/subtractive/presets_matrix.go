package subtractive

import (
	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm/blocks/filters/ladder"
	"github.com/almerlucke/psalm/blocks/modmatrix"
	"github.com/almerlucke/psalm/blocks/oscillators/blosc"
)

// The presets of this file lean on the modulation matrix (three or more slots, from different sources: the velocity, the key,
// the wheel, a random value a note, the envelopes, the LFOs, a cabled value) and, where an analog voice would have it, on
// envelopes that follow an RC curve (rc: the amplitude and the filter envelope fall away fast and then linger).

// rc makes the envelopes of a config follow an RC curve
func rc(cfg *Config, amp, filter bool) {
	if amp {
		cfg.AmpEnv.Curve = adsr.Exponential
	}
	if filter {
		cfg.FilterEnv.Curve = adsr.Exponential
	}
}

func init() {
	for name, f := range map[string]func() Config{
		"rcSubPluck":   RCSubPluckPreset,
		"rcStab":       RCStabPreset,
		"elasticBass":  ElasticBassPreset,
		"breathPad":    BreathPadPreset,
		"driftBrass":   DriftBrassPreset,
		"rubberLead":   RubberLeadPreset,
		"talkBox":      TalkBoxPreset,
		"bellFM":       BellFMPreset,
		"gateTrance":   GateTrancePreset,
		"diveKick":     DiveKickPreset,
		"randomPluck":  RandomPluckPreset,
		"wheelSync":    WheelSyncPreset,
		"cabledAcid":   CabledAcidPreset,
		"rcPadSwell":   RCPadSwellPreset,
		"keyScaleHarp": KeyScaleHarpPreset,
	} {
		Presets[name] = f
	}
}

// RCSubPluckPreset is a round bass pluck on RC envelopes: the velocity and the key open the filter, a random hair of detune a note
func RCSubPluckPreset() Config {
	cfg := DefaultConfig()
	cfg.Osc1Waveform = blosc.Sawtooth
	cfg.Osc2Waveform = blosc.Rectangle
	cfg.Osc2Octave = -1
	cfg.Osc2Detune = 0.03
	cfg.PulseWidth = 0.5
	cfg.Osc1Level = 0.45
	cfg.Osc2Level = 0.4
	cfg.SubLevel = 0.3
	cfg.FilterType = FilterLadder
	cfg.LadderMode = ladder.LowPass24
	cfg.Cutoff = 260
	cfg.Resonance = 0.25
	cfg.FilterEnvAmount = 3.2
	cfg.KeyTrack = 0.3
	cfg.FilterEnv = adsrEnv(1, 240, 0.05, 120)
	cfg.AmpEnv = adsrEnv(1, 420, 0.3, 160)
	rc(&cfg, true, true)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "cutoff", Amount: 0.2}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Key, Dest: "cutoff", Amount: 0.1}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Random, Dest: "osc2Detune", Amount: 0.015}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.AmpEnv, Dest: "drive", Amount: 0.2}
	cfg.Level = 1.573 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// RCStabPreset is a chord stab: a pulse and a saw through a ladder that snaps shut on an RC curve, the pulse width follows the
// velocity and the wheel opens the filter further
func RCStabPreset() Config {
	cfg := DefaultConfig()
	cfg.Osc1Waveform = blosc.Rectangle
	cfg.Osc2Waveform = blosc.Sawtooth
	cfg.PulseWidth = 0.35
	cfg.Osc2Detune = 0.12
	cfg.Osc1Level = 0.4
	cfg.Osc2Level = 0.4
	cfg.Unison = 2
	cfg.UnisonDetune = 12
	cfg.FilterType = FilterLadder
	cfg.LadderMode = ladder.LowPass24
	cfg.Cutoff = 700
	cfg.Resonance = 0.2
	cfg.FilterEnvAmount = 2.6
	cfg.KeyTrack = 0.6
	cfg.FilterEnv = adsrEnv(2, 320, 0.0, 200)
	cfg.AmpEnv = adsrEnv(2, 520, 0.0, 240)
	rc(&cfg, true, true)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "pulseWidth", Amount: -0.5}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "resonance", Amount: 0.25}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "cutoff", Amount: 0.25}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Random, Dest: "unisonDetune", Amount: 0.2}
	cfg.Level = 1.6646 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// ElasticBassPreset is a rubbery square bass: the filter envelope pushes the pulse width, so the note starts thin and fills out
// as it falls; the wheel brings in FM
func ElasticBassPreset() Config {
	cfg := DefaultConfig()
	cfg.Osc1Waveform = blosc.Rectangle
	cfg.Osc2Waveform = blosc.Sine
	cfg.Osc2Level = 0.5
	cfg.Osc2Octave = -1
	cfg.Osc2Detune = 0
	cfg.PulseWidth = 0.85
	cfg.Osc1Level = 0.55
	cfg.SubLevel = 0.2
	cfg.FilterType = FilterLadder
	cfg.LadderMode = ladder.LowPass12
	cfg.Cutoff = 420
	cfg.Resonance = 0.3
	cfg.FilterEnvAmount = 1.6
	cfg.KeyTrack = 0.5
	cfg.FilterEnv = adsrEnv(1, 260, 0.35, 140)
	cfg.AmpEnv = adsrEnv(1, 300, 0.7, 130)
	rc(&cfg, false, true)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.FilterEnv, Dest: "pulseWidth", Amount: -1}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "cutoff", Amount: 0.18}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "fmAmount", Amount: 0.4}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Key, Dest: "resonance", Amount: -0.15}
	cfg.Level = 0.5976 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// BreathPadPreset is a slow pad that breathes: a second LFO opens and closes the filter, every note gets its own detune and
// width, the wheel brings noise and brightness
func BreathPadPreset() Config {
	cfg := DefaultConfig()
	cfg.Osc1Waveform = blosc.Sawtooth
	cfg.Osc2Waveform = blosc.Triangle
	cfg.Osc2Detune = 0.1
	cfg.Osc1Level = 0.4
	cfg.Osc2Level = 0.35
	cfg.Unison = 3
	cfg.UnisonDetune = 16
	cfg.Drift = 4
	cfg.NoiseLevel = 0.02
	cfg.FilterType = FilterLadder
	cfg.LadderMode = ladder.LowPass24
	cfg.Cutoff = 520
	cfg.Resonance = 0.2
	cfg.FilterEnvAmount = 1.4
	cfg.KeyTrack = 0.6
	cfg.FilterEnv = adsrEnv(1800, 2500, 0.55, 2200)
	cfg.AmpEnv = adsrEnv(1400, 600, 0.9, 2600)
	rc(&cfg, false, true)
	cfg.LFO2 = LFOConfig{Waveform: LFOSine, Rate: 0.22}
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "cutoff", Amount: 0.16}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Random, Dest: "unisonDetune", Amount: 0.35}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Random, Dest: "osc2Detune", Amount: 0.02}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "noiseLevel", Amount: 0.12}
	cfg.Mods[4] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "cutoff", Amount: 0.2}
	cfg.Mods[5] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "level", Amount: 0.2}
	cfg.Level = 0.9256 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// DriftBrassPreset is a brass section that swells: the filter envelope on an RC curve, a note slightly out of tune every time, the
// velocity opens the filter and pushes the drive
func DriftBrassPreset() Config {
	cfg := DefaultConfig()
	cfg.Osc1Waveform = blosc.Sawtooth
	cfg.Osc2Waveform = blosc.Sawtooth
	cfg.Osc2Detune = 0.08
	cfg.Osc1Level = 0.45
	cfg.Osc2Level = 0.45
	cfg.Unison = 2
	cfg.UnisonDetune = 9
	cfg.Drive = 1.6
	cfg.FilterType = FilterLadder
	cfg.LadderMode = ladder.LowPass24
	cfg.Cutoff = 380
	cfg.Resonance = 0.18
	cfg.FilterEnvAmount = 2.8
	cfg.KeyTrack = 0.7
	cfg.FilterEnv = adsrEnv(90, 400, 0.5, 220)
	cfg.AmpEnv = adsrEnv(60, 300, 0.85, 200)
	rc(&cfg, false, true)
	cfg.LFO1 = LFOConfig{Waveform: LFOSine, Rate: 5.2, Delay: 350, Pitch: 0.12}
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "cutoff", Amount: 0.3}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "drive", Amount: 0.25}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Random, Dest: "pitch", Amount: 0.006}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "lfo1Rate", Amount: 0.2}
	cfg.Mods[4] = modmatrix.Slot{Src: modmatrix.Key, Dest: "cutoff", Amount: 0.12}
	cfg.Level = 0.5828 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// RubberLeadPreset is a lead that slides (a note played over another glides, a free voice jumps): the wheel bends it up and drives it, the first cabled value (InExt1 in the patcher) opens
// the filter, the velocity sharpens it
func RubberLeadPreset() Config {
	cfg := DefaultConfig()
	cfg.Osc1Waveform = blosc.Sawtooth
	cfg.Osc2Waveform = blosc.Rectangle
	cfg.PulseWidth = 0.4
	cfg.Osc2Detune = 0.06
	cfg.Osc1Level = 0.5
	cfg.Osc2Level = 0.35
	cfg.Drift = 3
	cfg.Glide = 70
	cfg.GlideLegato = true
	cfg.FilterType = FilterLadder
	cfg.LadderMode = ladder.LowPass24
	cfg.Cutoff = 650
	cfg.Resonance = 0.3
	cfg.FilterEnvAmount = 2
	cfg.KeyTrack = 0.7
	cfg.FilterEnv = adsrEnv(4, 380, 0.4, 260)
	cfg.AmpEnv = adsrEnv(4, 200, 0.85, 220)
	rc(&cfg, true, true)
	cfg.LFO1 = LFOConfig{Waveform: LFOTriangle, Rate: 5.5, Delay: 450, Pitch: 0.14}
	cfg.Ext[0] = 0.3
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "pitch", Amount: 0.083}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "drive", Amount: 0.3}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Ext1, Dest: "cutoff", Amount: 0.45}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "resonance", Amount: 0.25}
	cfg.Level = 0.7851 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// TalkBoxPreset is a voice that talks: saws through the formant filter, the wheel and a slow LFO move the vowel, every note starts
// on another one, the velocity sharpens the formants
func TalkBoxPreset() Config {
	cfg := DefaultConfig()
	cfg.Osc1Waveform = blosc.Sawtooth
	cfg.Osc2Waveform = blosc.Sawtooth
	cfg.Osc2Detune = 0.09
	cfg.Osc1Level = 1
	cfg.Osc2Level = 0.9
	cfg.Unison = 2
	cfg.UnisonDetune = 8
	cfg.FilterType = FilterFormant
	cfg.Vowel = 1.2
	cfg.Cutoff = 1000
	cfg.Resonance = 0.55
	cfg.FilterEnvAmount = 0
	cfg.KeyTrack = 0.5
	cfg.FilterEnv = adsrEnv(5, 300, 0.6, 200)
	cfg.AmpEnv = adsrEnv(12, 250, 0.85, 180)
	rc(&cfg, true, false)
	cfg.LFO2 = LFOConfig{Waveform: LFOSine, Rate: 0.7}
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "vowel", Amount: 0.6}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.LFO2, Dest: "vowel", Amount: 0.1}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Random, Dest: "vowel", Amount: 0.18}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "resonance", Amount: 0.25}
	cfg.Mods[4] = modmatrix.Slot{Src: modmatrix.Key, Dest: "vowel", Amount: 0.1}
	cfg.Level = 3.5956 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// BellFMPreset is a struck FM bell on an RC curve: the filter envelope drives the FM, so the note starts bright and rings pure;
// the velocity adds more FM, the higher notes are softer
func BellFMPreset() Config {
	cfg := DefaultConfig()
	cfg.Osc1Waveform = blosc.Sine
	cfg.Osc2Waveform = blosc.Sine
	cfg.Osc2Octave = 1
	cfg.Osc2Detune = 0.35
	cfg.Osc1Level = 0.3
	cfg.Osc2Level = 0.5
	cfg.FMAmount = 0.4
	cfg.FilterType = FilterSVF
	cfg.FilterMode = LowPass
	cfg.Cutoff = 9000
	cfg.Resonance = 0.1
	cfg.FilterEnvAmount = 0
	cfg.KeyTrack = 0.3
	cfg.FilterEnv = adsrEnv(1, 1200, 0.0, 900)
	cfg.AmpEnv = adsrEnv(1, 2600, 0.0, 1400)
	rc(&cfg, true, true)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.FilterEnv, Dest: "fmAmount", Amount: 0.5}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "fmAmount", Amount: 0.2}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Key, Dest: "level", Amount: -0.25}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Random, Dest: "osc2Detune", Amount: 0.01}
	cfg.Level = 1.0211 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// GateTrancePreset is a gated trance pad: a square LFO chops the level, the wheel speeds the chop up, the velocity sets the level
// and the key brightens it
func GateTrancePreset() Config {
	cfg := DefaultConfig()
	cfg.Osc1Waveform = blosc.Sawtooth
	cfg.Osc2Waveform = blosc.Sawtooth
	cfg.Osc2Detune = 0.1
	cfg.Osc1Level = 0.4
	cfg.Osc2Level = 0.4
	cfg.Unison = 3
	cfg.UnisonDetune = 18
	cfg.FilterType = FilterLadder
	cfg.LadderMode = ladder.LowPass12
	cfg.Cutoff = 1500
	cfg.Resonance = 0.15
	cfg.FilterEnvAmount = 1
	cfg.KeyTrack = 0.7
	cfg.FilterEnv = adsrEnv(20, 600, 0.7, 300)
	cfg.AmpEnv = adsrEnv(15, 200, 1, 260)
	cfg.LFO1 = LFOConfig{Waveform: LFOSquare, Rate: 8, KeySync: true}
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "level", Amount: 0.4}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "lfo1Rate", Amount: 0.25}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "cutoff", Amount: 0.1}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Key, Dest: "cutoff", Amount: 0.15}
	cfg.Mods[4] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "level", Amount: 0.2}
	cfg.Level = 0.3891 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// DiveKickPreset is a kick whose pitch dive is the filter envelope through the matrix, on an RC curve: the velocity deepens the dive and
// adds drive, the wheel adds sub
func DiveKickPreset() Config {
	cfg := DefaultConfig()
	cfg.Osc1Waveform = blosc.Sine
	cfg.Osc2Level = 0
	cfg.Osc1Level = 0.8
	cfg.SubLevel = 0.1
	cfg.NoiseLevel = 0.01
	cfg.FilterType = FilterSVF
	cfg.FilterMode = LowPass
	cfg.Cutoff = 3000
	cfg.Resonance = 0.1
	cfg.FilterEnvAmount = 0
	cfg.KeyTrack = 0
	cfg.FilterEnv = adsrEnv(1, 90, 0, 40)
	cfg.AmpEnv = adsrEnv(1, 380, 0, 120)
	rc(&cfg, true, true)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.FilterEnv, Dest: "pitch", Amount: 0.9}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "pitch", Amount: 0.15}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "drive", Amount: 0.3}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.FilterEnv, Dest: "noiseLevel", Amount: 0.1}
	cfg.Mods[4] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "subLevel", Amount: 0.4}
	cfg.Level = 0.928 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// RandomPluckPreset is a sequencer pluck that never plays the same note twice: a sample and hold LFO and a random value a note move
// the cutoff, the pulse width and the pitch a little
func RandomPluckPreset() Config {
	cfg := DefaultConfig()
	cfg.Osc1Waveform = blosc.Rectangle
	cfg.Osc2Waveform = blosc.Sawtooth
	cfg.PulseWidth = 0.4
	cfg.Osc2Detune = 0.05
	cfg.Osc1Level = 0.45
	cfg.Osc2Level = 0.3
	cfg.FilterType = FilterLadder
	cfg.LadderMode = ladder.LowPass24
	cfg.Cutoff = 520
	cfg.Resonance = 0.35
	cfg.FilterEnvAmount = 2.4
	cfg.KeyTrack = 0.5
	cfg.FilterEnv = adsrEnv(1, 190, 0.0, 120)
	cfg.AmpEnv = adsrEnv(1, 330, 0.0, 140)
	rc(&cfg, true, true)
	cfg.LFO1 = LFOConfig{Waveform: LFOSampleHold, Rate: 9}
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "cutoff", Amount: 0.15}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Random, Dest: "pulseWidth", Amount: 0.8}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Random, Dest: "pitch", Amount: 0.004}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "cutoff", Amount: 0.2}
	cfg.Level = 1.6901 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// WheelSyncPreset is a synced lead: the wheel sweeps the synced oscillator (the scream), the velocity brings it in too, the filter
// envelope adds a little, on RC envelopes
func WheelSyncPreset() Config {
	cfg := DefaultConfig()
	cfg.Osc1Waveform = blosc.Sawtooth
	cfg.Osc2Waveform = blosc.Sawtooth
	cfg.Sync = true
	cfg.Osc2Detune = 3
	cfg.Osc1Level = 0.15
	cfg.Osc2Level = 0.6
	cfg.Glide = 40
	cfg.FilterType = FilterLadder
	cfg.LadderMode = ladder.LowPass12
	cfg.Cutoff = 2400
	cfg.Resonance = 0.2
	cfg.FilterEnvAmount = 1
	cfg.KeyTrack = 0.8
	cfg.FilterEnv = adsrEnv(3, 300, 0.5, 200)
	cfg.AmpEnv = adsrEnv(3, 200, 0.85, 180)
	rc(&cfg, true, true)
	cfg.LFO1 = LFOConfig{Waveform: LFOSine, Rate: 5, Delay: 500, Pitch: 0.1}
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "osc2Detune", Amount: 0.9}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "osc2Detune", Amount: 0.25}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.FilterEnv, Dest: "osc2Detune", Amount: 0.15}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Key, Dest: "cutoff", Amount: 0.1}
	cfg.Level = 0.7198 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// CabledAcidPreset is an acid line made for cables: the cutoff, the resonance and the drive are moved by the three cabled values
// (InExt1 to InExt3), a script, an LFO or a sequence; the velocity accents
func CabledAcidPreset() Config {
	cfg := DefaultConfig()
	cfg.Osc1Waveform = blosc.Sawtooth
	cfg.Osc2Level = 0
	cfg.Osc1Level = 0.7
	cfg.SubLevel = 0.15
	cfg.Glide = 55
	cfg.GlideLegato = true
	cfg.FilterType = FilterLadder
	cfg.LadderMode = ladder.LowPass24
	cfg.FilterOversample = 2
	cfg.Cutoff = 380
	cfg.Resonance = 0.55
	cfg.FilterEnvAmount = 2.2
	cfg.KeyTrack = 0.5
	cfg.FilterEnv = adsrEnv(1, 210, 0.15, 90)
	cfg.AmpEnv = adsrEnv(1, 200, 0.8, 80)
	rc(&cfg, false, true)
	cfg.Ext = [modmatrix.Exts]float64{0.35, 0.3, 0.2, 0}
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Ext1, Dest: "cutoff", Amount: 0.6}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Ext2, Dest: "resonance", Amount: 0.35}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Ext3, Dest: "drive", Amount: 1}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "cutoff", Amount: 0.25}
	cfg.Mods[4] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "resonance", Amount: 0.15}
	cfg.Level = 0.7432 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// RCPadSwellPreset is a pad that swells in on an RC curve, the filter opening fast and then lingering, the wheel and a slow LFO move
// the pulse width, the key makes the high notes brighter and quieter
func RCPadSwellPreset() Config {
	cfg := DefaultConfig()
	cfg.Osc1Waveform = blosc.Rectangle
	cfg.Osc2Waveform = blosc.Sawtooth
	cfg.PulseWidth = 0.5
	cfg.Osc2Detune = 0.13
	cfg.Osc1Level = 0.35
	cfg.Osc2Level = 0.4
	cfg.Unison = 2
	cfg.UnisonDetune = 14
	cfg.Drift = 5
	cfg.FilterType = FilterLadder
	cfg.LadderMode = ladder.LowPass24
	cfg.Cutoff = 430
	cfg.Resonance = 0.22
	cfg.FilterEnvAmount = 2.4
	cfg.KeyTrack = 0.55
	cfg.FilterEnv = adsrEnv(900, 1800, 0.35, 1800)
	cfg.AmpEnv = adsrEnv(700, 500, 0.9, 2000)
	rc(&cfg, false, true)
	cfg.LFO1 = LFOConfig{Waveform: LFOTriangle, Rate: 0.18}
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.LFO1, Dest: "pulseWidth", Amount: 0.7}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Wheel, Dest: "pulseWidth", Amount: -0.5}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Key, Dest: "cutoff", Amount: 0.2}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Key, Dest: "level", Amount: -0.15}
	cfg.Mods[4] = modmatrix.Slot{Src: modmatrix.AmpEnv, Dest: "resonance", Amount: 0.15}
	cfg.Level = 0.8271 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}

// KeyScaleHarpPreset is a plucked harp whose tone follows the key: the low notes are dark, the high ones bright
// (the key moves the cutoff and the resonance), a random hair of detune; RC envelopes
func KeyScaleHarpPreset() Config {
	cfg := DefaultConfig()
	cfg.Osc1Waveform = blosc.Triangle
	cfg.Osc2Waveform = blosc.Sawtooth
	cfg.Osc2Detune = 0.04
	cfg.Osc1Level = 0.55
	cfg.Osc2Level = 0.2
	cfg.FilterType = FilterSVF
	cfg.FilterMode = LowPass
	cfg.Cutoff = 1500
	cfg.Resonance = 0.12
	cfg.FilterEnvAmount = 1.6
	cfg.KeyTrack = 0.4
	cfg.FilterEnv = adsrEnv(1, 700, 0, 400)
	cfg.AmpEnv = adsrEnv(1, 1500, 0, 600)
	rc(&cfg, true, true)
	cfg.Mods[0] = modmatrix.Slot{Src: modmatrix.Key, Dest: "cutoff", Amount: 0.35}
	cfg.Mods[1] = modmatrix.Slot{Src: modmatrix.Key, Dest: "resonance", Amount: 0.2}
	cfg.Mods[2] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "cutoff", Amount: 0.25}
	cfg.Mods[3] = modmatrix.Slot{Src: modmatrix.Random, Dest: "osc2Detune", Amount: 0.01}
	cfg.Mods[4] = modmatrix.Slot{Src: modmatrix.Velocity, Dest: "osc2Level", Amount: 0.3}
	cfg.Level = 1.0256 // calibrated: -12 LUFS (or a -1 dB peak) at amplitude 1
	return cfg
}
