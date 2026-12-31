package wavesequence

import (
	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// Presets are sequences of waves that only a wave sequencer plays: a figure in one key, words of vowels, a table that morphs in steps, two sequences
// of different lengths that drift against each other, gates cut from waves and rests, the modulation that follows the steps. The tempo of the
// patch sets their speed (they are made for 100 to 130 bpm), and a note starts them again. Nothing here is a plain pad or lead: those are the other
// synths'. Levels are in presetlevels.go (calibrated: see synths/levels)
var Presets = map[string]func() Config{}

// register adds a preset (with its calibrated level)
func register(name string, f func() Config) {
	Presets[name] = func() Config {
		cfg := f()
		if !crisp[name] { // the steps of a sound go into each other (a ringing bell glides to the next tone, it does not jump)
			smoothSteps(cfg.Steps)
			smoothSteps(cfg.StepsB)
		}
		modulate(name, &cfg)
		if k, ok := soft[name]; ok {
			cfg.Cutoff *= k
		}
		if l, ok := calibrated[name]; ok {
			cfg.Level = l
		}
		return cfg
	}
}

// minFade is the least of a step that a sound that is not crisp crossfades (a fraction of the step)
const minFade = 0.7

// crisp are the presets whose steps are meant to be hard: the rhythm is the cut (chops, ratchets, drums, gates, a cricket's pulses, taps)
var crisp = map[string]bool{
	"tresilloChop": true, "offbeatChop": true, "stutterGlassChop": true, "echoOfWaves": true,
	"ratchetRise": true, "bouncingBall": true, "slowingClock": true,
	"eighthPulseBass": true, "clavStepKeys": true, "gateChordPad": true, "stutterPluck": true, "nightCrickets": true, "birdsong": true,
	"gentleRain": true, "waterDrops": true, "bitDustStairs": true, "terraKeys": true,
}

func smoothSteps(steps []Step) {
	for i := range steps {
		if steps[i].Fade < minFade {
			steps[i].Fade = minFade
		}
	}
}

// newConfig is a voice of the tables the specs name (see ResolveTable: generated tables, see gen.Names, or wav files with a fallback), with no steps yet, one oscillator and the low pass filter wide open
func newConfig(tables ...string) Config {
	cfg := DefaultConfig()
	cfg.Tables, cfg.TableNames, cfg.TableSpecs, cfg.Steps = nil, nil, nil, nil
	for _, n := range tables {
		t, err := ResolveTable(n)
		if err != nil {
			panic("wavesequence: preset table: " + err.Error())
		}
		cfg.Tables = append(cfg.Tables, t)
		cfg.TableNames = append(cfg.TableNames, TableLabel(n))
		cfg.TableSpecs = append(cfg.TableSpecs, n)
	}
	cfg.Cutoff, cfg.Resonance, cfg.KeyTrack = 12000, 0.1, 0.5
	cfg.Level = 0.5
	return cfg
}

// amp sets the amplitude envelope: attack, decay (ms), the level it falls to, release (ms)
func (c *Config) amp(attack, decay, sustain, release float64) {
	c.AmpEnv = *adsr.NewSetting(1.0, attack, sustain, decay, 1.0, release)
}

// rc makes the envelopes follow an RC curve, as analog ones do: the sound (and the filter) falls away fast and then lingers
func (c *Config) rc(amp, filter bool) {
	if amp {
		c.AmpEnv.Curve = adsr.Exponential
	}
	if filter {
		c.FilterEnv.Curve = adsr.Exponential
	}
}

// fenv sets the filter envelope the same way
func (c *Config) fenv(attack, decay, sustain, release float64) {
	c.FilterEnv = *adsr.NewSetting(1.0, attack, sustain, decay, 1.0, release)
}

// route fills a slot of the matrix
func (c *Config) route(i int, src modmatrix.Source, dest string, amount float64) {
	c.Mods[i] = modmatrix.Slot{Src: src, Dest: dest, Amount: amount}
}

// unipolarRoute is a route that takes a source that swings both ways as 0 to 1
func (c *Config) unipolarRoute(i int, src modmatrix.Source, dest string, amount float64) {
	c.Mods[i] = modmatrix.Slot{Src: src, Dest: dest, Amount: amount, Unipolar: true}
}

// figure is steps of one wave at one place, each at a pitch of the list, all as long as length (sixteenths) and fading by fade
func figure(table int, position, length, fade float64, semis ...float64) []Step {
	out := make([]Step, len(semis))
	for i, s := range semis {
		out[i] = S(table, position, s, length, fade)
	}
	return out
}

// stairs is n steps of one wave that go from position p0 to p1, at one pitch
func stairs(table int, n int, p0, p1, semi, length, fade float64) []Step {
	out := make([]Step, n)
	for i := range out {
		p := p0
		if n > 1 {
			p = p0 + (p1-p0)*float64(i)/float64(n-1)
		}
		out[i] = S(table, p, semi, length, fade)
	}
	return out
}

// rest is a step of silence
func rest(length float64) Step { return Step{Length: length} }

// levels sets the levels of the steps from a list that goes round (0 is a rest)
func levels(steps []Step, ls ...float64) []Step {
	for i := range steps {
		steps[i].Level = ls[i%len(ls)]
	}
	return steps
}

// motion sets the motion of the steps from a list that goes round
func motion(steps []Step, ms ...float64) []Step {
	for i := range steps {
		steps[i].Motion = ms[i%len(ms)]
	}
	return steps
}

// join makes one list of the lists
func join(lists ...[]Step) []Step {
	var out []Step
	for _, l := range lists {
		out = append(out, l...)
	}
	return out
}

// the scales the figures are made on, in semitones
var (
	minor7   = []float64{0, 3, 7, 10}
	major7   = []float64{0, 4, 7, 11}
	fifths   = []float64{0, 7, 12, 19}
	pentaMin = []float64{0, 3, 5, 7, 10}
	pentaMaj = []float64{0, 2, 4, 7, 9}
)

// up and down: a scale there and back (the top once)
func updown(s []float64, octave float64) []float64 {
	out := append([]float64{}, s...)
	out = append(out, octave)
	for i := len(s) - 1; i > 0; i-- {
		out = append(out, s[i])
	}
	return out
}

// plus adds a number of semitones to all of a list
func plus(s []float64, n float64) []float64 {
	out := make([]float64, len(s))
	for i, v := range s {
		out[i] = v + n
	}
	return out
}

// calibrated holds the levels measured for every preset: see presetlevels.go
var _ = calibrated
