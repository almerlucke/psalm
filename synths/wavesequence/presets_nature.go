package wavesequence

import (
	"math/rand/v2"

	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// Nature: stars, clouds, water, rain, wind, thunder, birds and crickets. What a wave sequence does well for them is that nothing in them repeats the
// same way twice: two sequences of lengths that have no common factor (13 and 7 steps) run against each other, so the pattern comes round only after
// ninety one steps, and each step is a different wave, a different level, a rest or a sound

// scatter makes n steps that look unplanned (the same every time: they come from a seed): the positions between pLo and pHi, the lengths between
// lenLo and lenHi (sixteenths), the levels between lvLo and lvHi, rests with the chance restProb, and the pitches taken from semis
func scatter(table int, n int, seed uint64, pLo, pHi, lenLo, lenHi, fade, restProb, lvLo, lvHi float64, semis ...float64) []Step {
	r := rand.New(rand.NewPCG(seed, seed*7+1))
	out := make([]Step, n)
	for i := range out {
		l := lenLo + (lenHi-lenLo)*r.Float64()
		if r.Float64() < restProb {
			out[i] = rest(l)
			continue
		}
		out[i] = S(table, pLo+(pHi-pLo)*r.Float64(), semis[r.IntN(len(semis))], l, fade)
		out[i].Level = lvLo + (lvHi-lvLo)*r.Float64()
	}
	return out
}

func init() {
	register("starfield", func() Config { // twinkles high up: bars that ring and fade at pitches and moments that don't repeat
		cfg := newConfig("mallet", "metalBar")
		cfg.Steps = scatter(0, 13, 1, 0.3, 0.9, 1, 3, 0.3, 0.4, 0.4, 1, 19, 24, 26, 31, 36, 38)
		cfg.StepsB = scatter(1, 7, 2, 0.5, 1, 1, 2.5, 0.3, 0.35, 0.4, 0.8, 31, 36, 43)
		cfg.LevelB, cfg.Rate, cfg.Unison, cfg.Detune, cfg.Spread = 0.5, 0.7, 2, 4, 1
		cfg.Cutoff = 7000
		cfg.amp(300, 1000, 0.9, 2000)
		return cfg
	})
	register("shootingStar", func() Config { // a chirp that goes up through its table, once, and is gone
		cfg := newConfig("chirp")
		cfg.Steps = join(stairs(0, 6, 0.05, 1, 12, 1, 1), []Step{rest(8)})
		cfg.Mode = OneShot
		cfg.Cutoff, cfg.KeyTrack = 6000, 0.4
		cfg.amp(3, 1600, 0, 800)
		cfg.rc(true, false)
		return cfg
	})
	register("driftingClouds", func() Config { // clouds: puffs that open and close the filter a step at a time, and a second layer that slides in and out and drifts in speed
		cfg := newConfig("chorusSaw", "harmonium", "pipe")
		cfg.Steps = motion(stairs(0, 4, 0.1, 0.7, 0, 12, 1), 0.2, 0.9, 0.5, 1)
		cfg.StepsB = stairs(1, 3, 0.2, 0.8, 12, 9, 1)
		cfg.LevelB, cfg.RateB, cfg.Unison, cfg.Detune, cfg.Spread = 0.3, 1.03, 5, 18, 1
		cfg.Cutoff = 1100
		cfg.route(0, modmatrix.Motion, "cutoff", 0.4) // each step is a puff: dark, bright, half, full
		cfg.route(1, modmatrix.LFO1, "levelB", 0.3)   // the upper layer comes and goes
		cfg.route(2, modmatrix.LFO2, "rateB", 0.04)   // and drifts against the lower one
		cfg.route(3, modmatrix.StepNum, "position", 0.08)
		cfg.LFO1Rate, cfg.LFO2Rate = 0.09, 0.06
		cfg.amp(1800, 800, 0.95, 3000)
		return cfg
	})
	register("waterDrops", func() Config { // drops: short rising chirps at high pitches, irregular, with a deeper plop now and then
		cfg := newConfig("chirp")
		cfg.Steps = scatter(0, 13, 3, 0.15, 0.5, 0.5, 1, 0.5, 0.55, 0.5, 1, 12, 16, 19, 24)
		cfg.StepsB = scatter(0, 7, 4, 0.2, 0.4, 0.75, 1.25, 0.5, 0.5, 0.4, 0.7, 0, 7, 12)
		cfg.LevelB, cfg.Cutoff = 0.6, 4500
		cfg.amp(3, 2500, 0.8, 800)
		return cfg
	})
	register("brook", func() Config { // a stream: a wah that burbles, and a thin string of notes an octave up that glints over it
		cfg := newConfig("wah", "bowPoint")
		cfg.Steps = scatter(0, 16, 5, 0.1, 0.9, 0.4, 0.7, 1, 0, 0.7, 1, 0)
		cfg.StepsB = scatter(1, 7, 6, 0.1, 0.5, 0.6, 1, 1, 0.2, 0.5, 1, 12, 19)
		cfg.LevelB, cfg.Unison, cfg.Detune, cfg.Spread = 0.25, 2, 9, 1
		cfg.Cutoff = 2200
		cfg.amp(400, 800, 0.95, 1500)
		return cfg
	})
	register("gentleRain", func() Config { // rain: a thousand small taps, soft and high, never the same twice
		cfg := newConfig("tine", "mallet")
		cfg.Steps = scatter(0, 16, 7, 0.1, 0.6, 0.2, 0.4, 0.5, 0.25, 0.2, 0.8, 19, 24, 28, 31)
		cfg.StepsB = scatter(1, 7, 8, 0.1, 0.5, 0.3, 0.5, 0.5, 0.3, 0.3, 0.7, 31, 36)
		cfg.LevelB, cfg.Cutoff = 0.5, 5000
		cfg.amp(200, 600, 0.95, 1000)
		return cfg
	})
	register("windInTrees", func() Config { // wind: a tilted noise that swells and dies in gusts, a wah that whistles in the gusts, the speed of it all breathing
		cfg := newConfig("noiseTilt", "wah")
		cfg.Steps = stairs(0, 4, 0.6, 0.95, 0, 6, 1)
		cfg.Mode = PingPong
		cfg.StepsB = stairs(1, 3, 0.1, 0.5, 0, 11, 1)
		cfg.LevelB, cfg.Unison, cfg.Detune, cfg.Spread, cfg.Resonance = 0.3, 4, 20, 1, 0.2
		cfg.Cutoff = 2400
		cfg.route(0, modmatrix.LFO1, "cutoff", 0.4)    // the gusts: the filter goes two and a half octaves either way
		cfg.route(1, modmatrix.LFO2, "levelB", 0.35)   // the whistle comes and goes
		cfg.route(2, modmatrix.LFO2, "resonance", 0.3) // and rings when it does
		cfg.route(3, modmatrix.LFO1, "rate", 0.08)     // the steps hurry and slow in the gusts
		cfg.route(4, modmatrix.Random, "cutoff", 0.25) // every note a different wind
		cfg.LFO1Rate, cfg.LFO2Rate = 0.13, 0.19
		cfg.amp(1500, 800, 0.95, 2500)
		return cfg
	})
	register("distantThunder", func() Config { // thunder far off: a rumble two octaves down that swells, rolls and dies away
		cfg := newConfig("fractal", "automaton")
		cfg.Steps = []Step{S(0, 0.3, -24, 6, 1), S(0, 0.7, -24, 8, 1), S(1, 0.4, -24, 12, 1), rest(8)}
		cfg.Mode = OneShot
		cfg.Unison, cfg.Detune, cfg.Spread = 3, 30, 1
		cfg.Cutoff = 350
		cfg.amp(900, 3500, 0.3, 3000)
		cfg.rc(true, false)
		return cfg
	})
	register("birdsong", func() Config { // tweets: short chirps up and down, with rests, and another bird, higher and slower, answering
		cfg := newConfig("chirp", "tine")
		cfg.Steps = []Step{S(0, 0.3, 19, 0.5, 0.3), S(0, 0.6, 24, 0.5, 0.3), S(0, 0.4, 22, 0.5, 0.3), rest(1), S(0, 0.7, 26, 0.5, 0.3), S(0, 0.5, 24, 0.5, 0.3), rest(2.5)}
		cfg.StepsB = []Step{S(1, 0.3, 31, 1, 0.3), rest(2), S(1, 0.4, 34, 1, 0.3), rest(3), S(1, 0.3, 29, 1, 0.3)}
		cfg.LevelB, cfg.Cutoff, cfg.Unison, cfg.Detune = 0.45, 6500, 2, 8
		cfg.amp(5, 800, 0.9, 300)
		return cfg
	})
	register("nightCrickets", func() Config { // crickets: pulses of a high pure tone, in threes with a gap, two choirs a little out of step
		cfg := newConfig("tine")
		cfg.Steps = levels(figure(0, 0.15, 0.25, 0.2, make([]float64, 12)...), 1, 1, 1, 0)
		cfg.StepsB = levels(figure(0, 0.2, 0.25, 0.2, make([]float64, 8)...), 1, 1, 1, 0)
		cfg.Steps = join(cfg.Steps)
		for i := range cfg.Steps {
			cfg.Steps[i].Semitones = 36
		}
		for i := range cfg.StepsB {
			cfg.StepsB[i].Semitones = 38
		}
		cfg.LevelB, cfg.RateB, cfg.Cutoff, cfg.Unison, cfg.Detune = 0.7, 1.015, 6000, 2, 12
		cfg.amp(300, 800, 0.9, 800)
		return cfg
	})
}
