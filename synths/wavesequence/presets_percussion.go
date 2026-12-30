package wavesequence

// Bells, gongs and a steel pan: a bar whose partials ring over a long, RC shaped decay. The motion is the sequence's: a note is one strike, or a figure of them

func init() {
	register("tubularBells", func() Config { // a long tube: the strike, then a ring that opens and settles over six beats
		cfg := newConfig("metalBar", "mallet")
		cfg.Steps = join(stairs(0, 3, 0.4, 0.9, 0, 6, 1))
		cfg.Mode = OneShot
		cfg.Unison, cfg.Detune, cfg.Spread = 2, 5, 0.8
		cfg.Cutoff, cfg.KeyTrack = 6000, 0.5
		cfg.amp(3, 6000, 0.35, 2500)
		cfg.rc(true, false)
		return cfg
	})
	register("musicBoxBell", func() Config { // a music box: eight plucked bell tones, a figure that goes round
		cfg := newConfig("tine", "mallet")
		cfg.Steps = figure(0, 0.5, 2, 0.1, 12, 16, 19, 24, 19, 16, 12, 7)
		cfg.Unison, cfg.Detune = 2, 6
		cfg.Cutoff, cfg.KeyTrack = 6000, 0.5
		cfg.amp(3, 1200, 0.2, 600)
		cfg.rc(true, false)
		return cfg
	})
	register("gamelanPair", func() Config { // two sets of bars that interlock: three steps against five, the second an octave up
		cfg := newConfig("metalBar", "bell")
		cfg.Steps = figure(0, 0.5, 3, 0.2, 0, 7, 12)
		cfg.StepsB = figure(1, 0.4, 3, 0.2, 12, 5, 7, 10, 2)
		cfg.LevelB, cfg.Unison, cfg.Detune, cfg.Spread = 0.6, 2, 7, 0.9
		cfg.Cutoff, cfg.KeyTrack = 5500, 0.5
		cfg.amp(3, 1500, 0.4, 700)
		cfg.rc(true, false)
		return cfg
	})
	register("churchBell", func() Config { // a church bell: low, three bells a little apart in pitch that beat, a ring of nine seconds
		cfg := newConfig("bell", "metalBar")
		cfg.Steps = []Step{S(0, 0.5, -12, 16, 0)}
		cfg.Mode = OneShot
		cfg.Unison, cfg.Detune, cfg.Spread = 3, 9, 0.8
		cfg.Cutoff, cfg.KeyTrack = 3500, 0.5
		cfg.amp(4, 9000, 0.3, 4000)
		cfg.rc(true, false)
		return cfg
	})
	register("windChimes", func() Config { // wind chimes: tubes that sound when they happen to, high, pentatonic, two sequences of 13 and 7 steps
		cfg := newConfig("mallet", "tine")
		cfg.Steps = scatter(0, 13, 11, 0.3, 0.8, 2, 3, 0.2, 0.5, 0.5, 1, 12, 14, 16, 19, 21, 24)
		cfg.StepsB = scatter(1, 7, 12, 0.3, 0.7, 2, 3.5, 0.2, 0.45, 0.4, 0.8, 24, 26, 28, 31)
		cfg.LevelB, cfg.Cutoff, cfg.Unison, cfg.Detune, cfg.Spread = 0.6, 6500, 2, 5, 1
		cfg.amp(3, 3000, 0.5, 1500)
		cfg.rc(true, false)
		return cfg
	})
	register("celestaBells", func() Config { // a celesta: four hits an octave up, soft and loud in turn
		cfg := newConfig("tine", "mallet")
		cfg.Steps = levels(figure(0, 0.4, 1, 0.2, 12, 12, 12, 12), 1, 0.5, 0.7, 0.5)
		cfg.Unison, cfg.Detune = 2, 5
		cfg.Cutoff, cfg.KeyTrack = 5500, 0.5
		cfg.amp(3, 1600, 0.25, 800)
		cfg.rc(true, false)
		return cfg
	})
	register("templeGong", func() Config { // a gong that swells after the strike: the bar's partials come in over eight beats
		cfg := newConfig("metalBar", "fractal")
		cfg.Steps = stairs(0, 3, 0.3, 0.9, -12, 8, 1)
		cfg.Mode = OneShot
		cfg.Unison, cfg.Detune, cfg.Spread = 2, 8, 1
		cfg.Cutoff, cfg.KeyTrack = 4000, 0.4
		cfg.amp(60, 8000, 0.4, 5000)
		cfg.rc(true, false)
		return cfg
	})
	register("steelPan", func() Config { // a steel pan: a figure of notes on a bar that rings, 0, 7, 12, 7, 0, -5
		cfg := newConfig("metalBar", "mallet")
		cfg.Steps = figure(0, 0.5, 2, 0.3, 0, 7, 12, 7, 0, -5)
		cfg.Unison, cfg.Detune = 2, 6
		cfg.Cutoff, cfg.KeyTrack = 4500, 0.5
		cfg.amp(3, 1500, 0.3, 500)
		cfg.rc(true, false)
		return cfg
	})
}
