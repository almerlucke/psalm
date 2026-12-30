package wavesequence

import "github.com/almerlucke/psalm/blocks/modmatrix"

// Vowel loops: words made of the vowels of the vowel table (0 a, 0.25 e, 0.5 i, 0.75 o, 1 u), that go round with the tempo. And stairs: a table that
// morphs in steps, each step a wave of its own that crossfades to the next

func init() {
	register("choirWordLoop", func() Config {
		cfg := newConfig("vowels")
		for _, v := range []float64{0, 0.25, 0.75, 1, 0.5, 0.25} {
			cfg.Steps = append(cfg.Steps, S(0, v, 0, 4, 1))
		}
		cfg.Unison, cfg.Detune, cfg.Spread = 5, 18, 1
		cfg.Cutoff = 6500
		cfg.amp(350, 400, 0.95, 1600)
		return cfg
	})
	register("syllableSweep", func() Config {
		cfg := newConfig("vowels")
		cfg.Steps = stairs(0, 8, 0, 1, 0, 3, 0.9)
		cfg.Mode = OneShot
		cfg.Unison, cfg.Detune, cfg.Spread = 3, 10, 0.8
		cfg.Cutoff = 6000
		cfg.amp(60, 300, 0.95, 1500)
		return cfg
	})
	register("tideStairs", func() Config {
		cfg := newConfig("filter")
		cfg.Steps = stairs(0, 8, 0.05, 0.95, 0, 4, 0.35)
		cfg.Mode = PingPong
		cfg.Unison, cfg.Detune, cfg.Spread = 3, 14, 0.9
		cfg.Cutoff = 2800
		cfg.Resonance = 0.25
		cfg.route(0, modmatrix.StepNum, "cutoff", 0.35)
		cfg.amp(150, 300, 0.95, 1400)
		return cfg
	})
	register("foldStairs", func() Config {
		cfg := newConfig("fold", "foldBias")
		for i := range 6 {
			cfg.Steps = append(cfg.Steps, S(i%2, 0.1+0.16*float64(i), 0, 2, 0.5))
		}
		cfg.Unison, cfg.Detune = 2, 11
		cfg.Cutoff = 2200
		cfg.route(0, modmatrix.StepNum, "cutoff", 0.4)
		cfg.amp(20, 300, 0.9, 700)
		return cfg
	})
	register("bellSlowMorph", func() Config {
		cfg := newConfig("stackedFM")
		cfg.Steps = stairs(0, 6, 0.05, 0.95, 0, 8, 1)
		cfg.Unison, cfg.Detune, cfg.Spread = 3, 6, 1
		cfg.Cutoff = 5000
		cfg.amp(300, 300, 0.95, 2500)
		return cfg
	})
	register("combDescend", func() Config {
		cfg := newConfig("comb", "karplus")
		for i := range 8 {
			cfg.Steps = append(cfg.Steps, S(0, 0.95-0.12*float64(i), -float64(i)*0.5, 2, 0.4))
		}
		cfg.Mode = OneShot
		cfg.Unison, cfg.Detune = 2, 8
		cfg.Cutoff = 4000
		cfg.route(0, modmatrix.StepNum, "cutoff", -0.3)
		cfg.amp(5, 300, 0.9, 1500)
		return cfg
	})
	register("registrationStairs", func() Config {
		cfg := newConfig("drawbars")
		for _, p := range []float64{0.05, 0.2, 0.45, 0.7, 0.95, 0.7, 0.45, 0.2} {
			cfg.Steps = append(cfg.Steps, S(0, p, 0, 4, 0.08))
		}
		cfg.Unison, cfg.Detune = 2, 5
		cfg.Cutoff = 7000
		cfg.amp(8, 200, 0.95, 300)
		return cfg
	})
	register("bitDustStairs", func() Config {
		cfg := newConfig("bitCrush", "steps", "random")
		for i, p := range []float64{0.8, 0.1, 0.5, 0.95, 0.3, 0.65, 0.2, 0.85, 0.4} {
			cfg.Steps = append(cfg.Steps, S(i%3, p, float64((i*5)%12)-5, 1, 0.1))
		}
		cfg.Rate = 1.5
		cfg.Cutoff = 3500
		cfg.route(0, modmatrix.StepNum, "cutoff", 0.3)
		cfg.amp(2, 250, 0.9, 400)
		return cfg
	})
	register("wireStairs", func() Config {
		cfg := newConfig("harmonicWalk", "oddEven")
		for i := range 10 {
			cfg.Steps = append(cfg.Steps, S(i%2, 0.1+0.08*float64(i), 0, 1.5, 0.5))
		}
		cfg.Unison, cfg.Detune, cfg.Spread = 2, 9, 0.7
		cfg.Cutoff = 4200
		cfg.amp(30, 300, 0.9, 900)
		return cfg
	})
}
