package wavesequence

import "github.com/almerlucke/psalm/blocks/modmatrix"

// Phasing: one figure played by both sequences, the second a little faster or slower, so the two drift apart and come together again (Steve Reich's
// way). A slow LFO moves the speed of the second a little, so the drift itself goes back and forth

// phasing sets a figure on both sequences, the second at the speed rateB, and a slow LFO on that speed (depth, in octaves of speed over two, at lfoRate Hz)
func (c *Config) phasing(steps []Step, rateB, depth, lfoRate float64) {
	c.Steps = steps
	c.StepsB = append([]Step(nil), steps...)
	c.RateB = rateB
	c.route(1, modmatrix.LFO2, "rateB", depth)
	c.LFO2Rate = lfoRate
}

func init() {
	register("phasingBells", func() Config { // bars in a pentatonic figure, the second a little faster
		cfg := newConfig("metalBar", "bell")
		var st []Step
		for i, s := range []float64{12, 15, 19, 22, 19, 15, 24, 17} {
			st = append(st, S(i%2, 0.4+0.05*float64(i%4), s, 1, 0.7))
		}
		cfg.phasing(st, 1.01, 0.004, 0.06)
		cfg.LevelB, cfg.Unison, cfg.Detune, cfg.Spread = 0.9, 2, 5, 1
		cfg.Cutoff = 6500
		cfg.amp(3, 2500, 0.45, 1200)
		cfg.rc(true, false)
		return cfg
	})
	register("phasingPad", func() Config { // a slow chord figure, played twice, the second 2% faster
		cfg := newConfig("pipe", "chorusSaw")
		var st []Step
		for i, s := range []float64{0, 7, 12, 10, 7, 3} {
			st = append(st, S(i%2, 0.3+0.08*float64(i), s, 6, 1))
		}
		cfg.phasing(st, 1.02, 0.006, 0.05)
		cfg.LevelB, cfg.Unison, cfg.Detune, cfg.Spread = 0.8, 4, 14, 1
		cfg.Cutoff = 2200
		cfg.route(2, modmatrix.LFO1, "cutoff", 0.2)
		cfg.LFO1Rate = 0.12
		cfg.amp(900, 500, 0.95, 2200)
		return cfg
	})
	register("phasingMarimba", func() Config { // a marimba figure, the second a little slower
		cfg := newConfig("mallet", "tine")
		var st []Step
		for i, s := range []float64{0, 4, 7, 12, 7, 4, 9, 5} {
			st = append(st, S(0, 0.2+0.06*float64(i), s, 1, 0.7))
		}
		cfg.phasing(st, 0.9875, 0.004, 0.07)
		cfg.LevelB, cfg.Unison, cfg.Detune = 0.9, 2, 5
		cfg.Cutoff = 4000
		cfg.amp(2, 700, 0.1, 300)
		cfg.rc(true, false)
		return cfg
	})
	register("phasingGlass", func() Config { // glass tones, the second 3% faster: it phases quickly
		cfg := newConfig("pdDouble", "tine")
		var st []Step
		for i, s := range []float64{0, 5, 9, 12, 9, 5} {
			st = append(st, S(i%2, 0.3+0.1*float64(i%3), s, 1.5, 0.7))
		}
		cfg.phasing(st, 1.03, 0.006, 0.05)
		cfg.LevelB, cfg.Unison, cfg.Detune, cfg.Spread = 0.9, 3, 7, 1
		cfg.Cutoff = 5000
		cfg.amp(4, 1800, 0.5, 900)
		cfg.rc(true, false)
		return cfg
	})
	register("phasingBass", func() Config { // a low figure that shifts under itself
		cfg := newConfig("pwm", "pdSquare")
		var st []Step
		for i, s := range []float64{0, 0, 7, 0, 5, 0, 10, 7} {
			st = append(st, S(i%2, 0.4+0.05*float64(i%3), s, 2, 0.7))
		}
		cfg.phasing(st, 1.0125, 0.004, 0.06)
		cfg.LevelB, cfg.Cutoff, cfg.FilterEnvAmount = 0.7, 500, 1.5
		cfg.fenv(1, 200, 0.4, 150)
		cfg.amp(4, 300, 0.85, 150)
		cfg.rc(true, true)
		return cfg
	})
}
