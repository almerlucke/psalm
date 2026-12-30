package wavesequence

import "github.com/almerlucke/psalm/blocks/modmatrix"

// Figures: one key plays a whole pattern, a wave and a pitch on every step. Each step is plucked again by the filter closing over it (the place in the
// step moves the cutoff), so the steps are notes and not a held tone that changes

func init() {
	register("glassFigure", func() Config {
		cfg := newConfig("pdDouble", "ringFM")
		for i, s := range updown(plus(major7, 12), 24) {
			cfg.Steps = append(cfg.Steps, S(i%2, 0.1+0.1*float64(i), s, 1, 0.45))
		}
		cfg.Unison, cfg.Detune, cfg.Spread = 2, 9, 0.8
		cfg.Cutoff = 5000
		cfg.route(0, modmatrix.StepPos, "cutoff", -0.45)
		cfg.amp(2, 400, 0.9, 900)
		return cfg
	})
	register("ringCascade", func() Config {
		cfg := newConfig("ringFM", "bell")
		for i, s := range []float64{0, 7, 12, 16, 19, 24} {
			cfg.Steps = append(cfg.Steps, S(0, 0.15+0.15*float64(i), s, 1, 0.1))
		}
		cfg.Mode = PingPong
		cfg.Unison, cfg.Detune = 2, 6
		cfg.Cutoff = 6000
		cfg.route(0, modmatrix.StepPos, "cutoff", -0.5)
		cfg.route(1, modmatrix.StepNum, "cutoff", 0.25)
		cfg.amp(2, 300, 0.95, 1200)
		return cfg
	})
	register("stringFigure", func() Config {
		cfg := newConfig("karplus", "pdSaw")
		for i, s := range updown(pentaMin, 12) {
			cfg.Steps = append(cfg.Steps, S(0, 0.08+0.1*float64(i), s, 1, 0.12))
		}
		cfg.Cutoff = 4500
		cfg.route(0, modmatrix.StepPos, "cutoff", -0.6)
		cfg.amp(1, 300, 0.9, 600)
		return cfg
	})
	register("brokenMusicBox", func() Config {
		cfg := newConfig("fm", "pdDouble")
		cfg.Steps = []Step{S(1, 0.2, 12, 1, 0.1), rest(1), S(1, 0.3, 19, 1, 0.1), S(1, 0.4, 24, 1, 0.1), rest(1), S(1, 0.25, 16, 1, 0.1), rest(1), rest(1),
			S(1, 0.5, 12, 1, 0.1), S(1, 0.35, 7, 1, 0.1), rest(1), S(1, 0.6, 19, 1, 0.1), rest(1), rest(1), S(1, 0.45, 24, 2, 0.1)}
		cfg.Cutoff = 7000
		cfg.route(0, modmatrix.StepPos, "cutoff", -0.4)
		cfg.amp(1, 300, 0.9, 700)
		return cfg
	})
	register("fifthsFigure", func() Config {
		cfg := newConfig("pdSquare", "pdSaw")
		for i, s := range []float64{0, 7, 12, 19, 12, 7} {
			cfg.Steps = append(cfg.Steps, S(i%2, 0.3+0.05*float64(i), s, 1, 0.25))
		}
		cfg.Unison, cfg.Detune, cfg.Spread = 3, 14, 0.9
		cfg.Cutoff, cfg.FilterEnvAmount = 1800, 2
		cfg.fenv(2, 250, 0.3, 300)
		cfg.amp(2, 400, 0.9, 500)
		return cfg
	})
	register("foldLadder", func() Config {
		cfg := newConfig("fold", "oddEven")
		for i := range 8 {
			cfg.Steps = append(cfg.Steps, S(i%2, 0.1+0.1*float64(i), float64(2*i), 1, 0.3))
		}
		cfg.Mode = OneShot
		cfg.Cutoff = 3500
		cfg.route(0, modmatrix.StepNum, "cutoff", 0.45)
		cfg.amp(2, 200, 0.8, 1200)
		return cfg
	})
	register("downPour", func() Config {
		cfg := newConfig("ringFM", "resonance")
		for i := range 10 {
			cfg.Steps = append(cfg.Steps, S(i%2, 0.9-0.08*float64(i), 24-2.4*float64(i), 0.5, 0.55))
		}
		cfg.Mode = OneShot
		cfg.Unison, cfg.Detune, cfg.Spread = 2, 7, 1
		cfg.Cutoff = 8000
		cfg.route(0, modmatrix.StepPos, "cutoff", -0.4)
		cfg.amp(1, 300, 0.9, 1500)
		return cfg
	})
	register("tripletFigure", func() Config {
		cfg := newConfig("resonance", "pdPulse")
		for i, s := range []float64{0, 7, 12, 15, 12, 7, 3, 7, 12} {
			cfg.Steps = append(cfg.Steps, S(i%3/2, 0.2+0.06*float64(i), s, 4.0/3, 0.2))
		}
		cfg.Unison, cfg.Detune = 2, 8
		cfg.Cutoff = 5500
		cfg.route(0, modmatrix.StepPos, "cutoff", -0.5)
		cfg.amp(1, 300, 0.9, 700)
		return cfg
	})
	register("sparkleFigure", func() Config {
		cfg := newConfig("stretch", "comb")
		for i, s := range []float64{12, 19, 24, 28, 31, 28, 24, 19} {
			cfg.Steps = append(cfg.Steps, S(i%2, 0.2+0.08*float64(i), s, 1, 0.3))
		}
		cfg.Rate, cfg.Unison, cfg.Detune, cfg.Spread = 2, 3, 12, 1
		cfg.Cutoff = 10000
		cfg.route(0, modmatrix.StepPos, "cutoff", -0.3)
		cfg.amp(1, 200, 0.9, 500)
		return cfg
	})
	register("stairwellFigure", func() Config {
		cfg := newConfig("harmonicWalk", "resonance")
		for i, s := range updown(minor7, 12) {
			cfg.Steps = append(cfg.Steps, S(0, 0.05+0.12*float64(i), s, 2, 0.5))
		}
		cfg.Unison, cfg.Detune = 2, 10
		cfg.Cutoff = 3000
		cfg.route(0, modmatrix.Motion, "cutoff", 0.4)
		cfg.Steps = motion(cfg.Steps, 0, 0.3, 0.6, 1, 0.8, 0.5, 0.2)
		cfg.amp(8, 300, 0.9, 800)
		return cfg
	})
	register("chimeFigure", func() Config {
		cfg := newConfig("bell", "ringFM", "sawFM")
		pat := []struct {
			t       int
			p, s, l float64
		}{{0, .2, 0, 3}, {1, .5, 7, 1}, {0, .35, 12, 1}, {2, .4, 16, 3}, {1, .7, 12, 1}, {0, .5, 7, 1}}
		for _, p := range pat {
			cfg.Steps = append(cfg.Steps, S(p.t, p.p, p.s, p.l, 0.35))
		}
		cfg.Unison, cfg.Detune, cfg.Spread = 2, 5, 0.8
		cfg.Cutoff = 6500
		cfg.route(0, modmatrix.StepPos, "cutoff", -0.45)
		cfg.amp(2, 500, 0.9, 1400)
		return cfg
	})
}
