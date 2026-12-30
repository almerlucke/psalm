package wavesequence

import (
	"math"

	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// Time: two sequences of different lengths that drift against each other, gates cut from waves and rests, steps that get shorter or longer, steps so
// fast that the sequence is the timbre, and the matrix following the steps

func init() {
	// polymeter: the first sequence of 3 steps, the second of 4 (they meet again every 12 steps)
	register("threeAgainstFour", func() Config {
		cfg := newConfig("pdSaw", "bell")
		cfg.Steps = []Step{S(0, 0.3, 0, 2, 0.2), S(0, 0.5, 7, 2, 0.2), S(0, 0.4, 12, 2, 0.2)}
		cfg.StepsB = []Step{S(1, 0.2, 12, 2, 0.15), S(1, 0.4, 19, 2, 0.15), S(1, 0.3, 24, 2, 0.15), S(1, 0.6, 16, 2, 0.15)}
		cfg.LevelB, cfg.Unison, cfg.Detune, cfg.Spread = 0.8, 2, 8, 0.8
		cfg.Cutoff = 4500
		cfg.route(0, modmatrix.StepPos, "cutoff", -0.45)
		cfg.amp(3, 300, 0.95, 1000)
		return cfg
	})
	register("fiveSevenBells", func() Config {
		cfg := newConfig("stackedFM", "ringFM")
		for i, s := range pentaMin {
			cfg.Steps = append(cfg.Steps, S(0, 0.15+0.12*float64(i), s+12, 1, 0.3))
		}
		for i, s := range []float64{0, 3, 7, 10, 14, 17, 19} {
			cfg.StepsB = append(cfg.StepsB, S(1, 0.2+0.09*float64(i), s+12, 1, 0.3))
		}
		cfg.LevelB, cfg.Unison, cfg.Detune, cfg.Spread = 0.7, 2, 6, 1
		cfg.Cutoff = 6500
		cfg.route(0, modmatrix.StepPos, "cutoff", -0.4)
		cfg.amp(1, 300, 0.95, 1800)
		return cfg
	})
	register("driftingVowels", func() Config {
		cfg := newConfig("vowels")
		for _, v := range []float64{0, 0.5, 0.25} {
			cfg.Steps = append(cfg.Steps, S(0, v, 0, 4, 1))
		}
		for _, v := range []float64{0.75, 0.1, 0.9, 0.4} {
			cfg.StepsB = append(cfg.StepsB, S(0, v, 12, 3, 1))
		}
		cfg.LevelB, cfg.Unison, cfg.Detune, cfg.Spread = 0.6, 4, 14, 1
		cfg.Cutoff = 5500
		cfg.amp(400, 300, 0.95, 1800)
		return cfg
	})
	// phasing (Steve Reich): the same figure twice, the second a little faster, so it slips ahead of the first and comes round again
	register("phasingFigure", func() Config {
		cfg := newConfig("fm", "bell")
		for i, s := range []float64{0, 7, 12, 7, 3, 10, 15, 10} {
			cfg.Steps = append(cfg.Steps, S(i%2, 0.2+0.07*float64(i), s, 1, 0.15))
		}
		cfg.StepsB = append(cfg.StepsB, cfg.Steps...)
		cfg.LevelB, cfg.RateB, cfg.Unison, cfg.Detune, cfg.Spread = 1, 1.0125, 2, 6, 1
		cfg.Cutoff = 5500
		cfg.route(0, modmatrix.StepPos, "cutoff", -0.5)
		cfg.amp(1, 300, 0.95, 1400)
		return cfg
	})
	register("phasingMallet", func() Config {
		cfg := newConfig("karplus", "pdSquare")
		for i, s := range []float64{0, 4, 7, 11, 12, 11, 7, 4} {
			cfg.Steps = append(cfg.Steps, S(0, 0.15+0.09*float64(i), s, 1, 0.1))
		}
		cfg.StepsB = append(cfg.StepsB, cfg.Steps...)
		cfg.LevelB, cfg.RateB, cfg.Unison, cfg.Detune = 0.9, 0.9875, 2, 5
		cfg.Cutoff = 4200
		cfg.route(0, modmatrix.StepPos, "cutoff", -0.6)
		cfg.amp(1, 300, 0.9, 700)
		return cfg
	})
	register("threeAgainstTwoPulse", func() Config {
		cfg := newConfig("pdSquare", "pwm")
		cfg.Steps = []Step{S(0, 0.3, 0, 2, 0.1), S(0, 0.6, 7, 2, 0.1)}
		cfg.StepsB = []Step{S(1, 0.5, 12, 2, 0.1), S(1, 0.2, 15, 2, 0.1)}
		cfg.RateB, cfg.LevelB, cfg.Unison, cfg.Detune = 1.5, 0.8, 2, 10
		cfg.Cutoff = 3500
		cfg.route(0, modmatrix.StepPos, "cutoff", -0.5)
		cfg.amp(2, 250, 0.9, 400)
		return cfg
	})
	register("lowAndHighMorph", func() Config {
		cfg := newConfig("harmonicWalk", "bell")
		cfg.Steps = stairs(0, 4, 0.1, 0.9, -12, 8, 1)
		cfg.StepsB = join(figure(1, 0.3, 1, 0.3, 12, 19, 24, 19, 16), figure(1, 0.5, 1, 0.3, 12, 7, 12))
		cfg.LevelB, cfg.Unison, cfg.Detune, cfg.Spread = 0.7, 3, 9, 1
		cfg.Cutoff = 4000
		cfg.amp(60, 300, 0.95, 1600)
		return cfg
	})
	register("clockworkBells", func() Config {
		cfg := newConfig("resonance", "ringFM")
		cfg.Steps = figure(0, 0.4, 3, 0.1, 0, 12, 7)
		cfg.StepsB = figure(1, 0.5, 1, 0.1, 19, 24)
		cfg.RateB, cfg.LevelB, cfg.Unison, cfg.Detune = 1, 0.7, 2, 5
		cfg.Cutoff = 7000
		cfg.route(0, modmatrix.StepPos, "cutoff", -0.4)
		cfg.amp(1, 300, 0.95, 1600)
		return cfg
	})
	// gates cut from waves and rests
	register("tresilloChop", func() Config {
		cfg := newConfig("pdSquare", "pwm", "sync")
		cfg.Steps = []Step{S(0, 0.5, 0, 3, 0.05), S(1, 0.4, 0, 3, 0.05), S(2, 0.5, 12, 2, 0.05), rest(2), S(1, 0.7, 7, 3, 0.05), S(0, 0.3, 0, 3, 0.05)}
		cfg.Unison, cfg.Detune, cfg.Spread = 2, 12, 0.8
		cfg.Cutoff = 2800
		cfg.Resonance = 0.2
		cfg.route(0, modmatrix.StepPos, "cutoff", -0.4)
		cfg.amp(2, 200, 0.9, 120)
		return cfg
	})
	register("offbeatChop", func() Config {
		cfg := newConfig("saturate", "oddEven")
		for i := range 4 {
			cfg.Steps = append(cfg.Steps, rest(2), S(i%2, 0.3+0.12*float64(i), []float64{0, 0, 7, 3}[i], 2, 0.05))
		}
		cfg.Unison, cfg.Detune, cfg.Spread = 3, 15, 0.9
		cfg.Cutoff = 2200
		cfg.route(0, modmatrix.StepPos, "cutoff", -0.5)
		cfg.amp(1, 160, 0.9, 140)
		return cfg
	})
	register("stutterGlassChop", func() Config {
		cfg := newConfig("pdDouble", "ringFM")
		cfg.Steps = levels(figure(0, 0.5, 0.5, 0.05, 0, 0, 0, 12, 12, 7, 7, 7), 1, 0.7, 1, 1, 0, 1, 0.6, 1)
		for i := range cfg.Steps {
			cfg.Steps[i].Table = i / 4 % 2
			cfg.Steps[i].Position = 0.2 + 0.08*float64(i)
		}
		cfg.Unison, cfg.Detune = 2, 7
		cfg.Cutoff = 7000
		cfg.amp(1, 200, 0.9, 300)
		return cfg
	})
	register("echoOfWaves", func() Config {
		cfg := newConfig("bell", "ringFM", "fm", "stretch")
		for i, l := range []float64{1, 0.62, 0.4, 0.25, 0.15, 0.09} {
			s := S(i%4, 0.25+0.12*float64(i), []float64{0, 0, 7, 7, 12, 12}[i], 3, 0.4)
			s.Level = l
			cfg.Steps = append(cfg.Steps, s)
		}
		cfg.Steps = append(cfg.Steps, rest(8))
		cfg.Mode = OneShot
		cfg.Unison, cfg.Detune, cfg.Spread = 2, 6, 1
		cfg.Cutoff = 6500
		cfg.amp(1, 400, 1, 700)
		return cfg
	})
	// steps that get shorter and longer
	register("ratchetRise", func() Config {
		cfg := newConfig("pdSaw", "sync")
		for i, l := range []float64{4, 3, 2, 1.5, 1, 0.75, 0.5, 0.25, 0.25, 0.25, 0.25, 0.25} {
			cfg.Steps = append(cfg.Steps, S(i%2, 0.3+0.05*float64(i), float64(i), l, 0.05))
		}
		cfg.Mode = OneShot
		cfg.Unison, cfg.Detune = 2, 9
		cfg.Cutoff = 2500
		cfg.route(0, modmatrix.StepNum, "cutoff", 0.5)
		cfg.amp(2, 200, 0.9, 500)
		return cfg
	})
	register("bouncingBall", func() Config {
		cfg := newConfig("karplus", "bell")
		l := 4.0
		for i := range 8 {
			cfg.Steps = append(cfg.Steps, S(0, 0.15+0.06*float64(i), -float64(i)*1.2, l, 0.05), rest(l*0.25))
			l *= 0.68
		}
		cfg.Mode = OneShot
		cfg.Cutoff = 3500
		cfg.route(0, modmatrix.StepPos, "cutoff", -0.6)
		cfg.amp(1, 300, 0.9, 400)
		return cfg
	})
	register("slowingClock", func() Config {
		cfg := newConfig("stackedFM", "fm")
		l := 0.5
		for i := range 8 {
			cfg.Steps = append(cfg.Steps, S(i%2, 0.4+0.04*float64(i), 12-float64(i)*0.5, l, 0.1), rest(0.25))
			l *= 1.5
		}
		cfg.Mode = OneShot
		cfg.Cutoff = 6000
		cfg.route(0, modmatrix.StepPos, "cutoff", -0.45)
		cfg.amp(1, 300, 0.9, 900)
		return cfg
	})
	// the sequence is the timbre
	// the matrix follows the steps
	register("contourFigure", func() Config {
		cfg := newConfig("bell", "modulo")
		for i := range 8 {
			cfg.Steps = append(cfg.Steps, S(i%2, 0.2+0.08*float64(i), pentaMin[i%5], 1, 0.3))
		}
		cfg.route(0, modmatrix.StepNum, "pitch", 0.5) // the steps climb an octave on top of what they play
		cfg.route(1, modmatrix.StepPos, "cutoff", -0.45)
		cfg.Cutoff = 5000
		cfg.Unison, cfg.Detune = 2, 8
		cfg.amp(1, 300, 0.9, 800)
		return cfg
	})
	register("wanderFigure", func() Config {
		cfg := newConfig("fm", "bell", "oddEven")
		for i := range 6 {
			cfg.Steps = append(cfg.Steps, S(i%3, 0.3+0.1*float64(i), updown(minor7, 12)[i], 1, 0.3))
		}
		cfg.unipolarRoute(0, modmatrix.Random, "position", 0.5) // every note takes the table another way
		cfg.unipolarRoute(1, modmatrix.Random, "pitch", 0.25)
		cfg.route(2, modmatrix.StepPos, "cutoff", -0.45)
		cfg.Cutoff = 5000
		cfg.Unison, cfg.Detune = 2, 7
		cfg.amp(1, 300, 0.9, 800)
		return cfg
	})
	register("pulsingMotion", func() Config {
		cfg := newConfig("pdSaw", "pdSquare")
		cfg.Steps = motion(figure(0, 0.4, 2, 0.4, 0, 0, 7, 0, 12, 7), 0.1, 1, 0.4, 0.9, 0.2, 0.7)
		cfg.Steps[2].Table, cfg.Steps[4].Table = 1, 1
		cfg.route(0, modmatrix.Motion, "cutoff", 0.5)
		cfg.route(1, modmatrix.Motion, "detune", 0.3)
		cfg.Cutoff, cfg.Resonance = 900, 0.3
		cfg.Unison, cfg.Detune, cfg.Spread = 3, 8, 0.9
		cfg.amp(5, 300, 0.9, 500)
		return cfg
	})
	_ = math.Pi
}
