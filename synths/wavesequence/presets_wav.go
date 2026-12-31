package wavesequence

import (
	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// Presets on the wav tables of assets/wavetables2048 (a name "wav:File.wav|fallback", see ResolveTable: where the files are not, the table after the
// bar plays instead, as another sound). They show the third envelope (a position that moves as the note goes: a strike, a bloom) and the motion lane
// of the second sequence. The positions of each are in the part of its table that is soft (measured: the harmonics of each frame)

func init() {
	register("icarusBellFigure", func() Config { // a figure on two bell tables, each note struck on a brighter frame that falls back
		cfg := newConfig("wav:Melda CustumWave3 IcarusBell.wav|bell", "wav:Add Bell.wav|metalBar")
		for i, s := range updown(pentaMaj, 12) {
			cfg.Steps = append(cfg.Steps, S(i%2, 0.15+0.05*float64(i), s+12, 1, 0.7))
		}
		cfg.Unison, cfg.Detune, cfg.Spread = 2, 6, 1
		cfg.Cutoff = 7000
		cfg.PosEnv = *adsr.NewSetting(1.0, 3.0, 0.0, 900.0, 1.0, 300.0)
		cfg.PosEnvAmount = 0.25
		cfg.route(0, modmatrix.StepPos, "cutoff", -0.3)
		cfg.amp(2, 2500, 0.4, 1800)
		cfg.rc(true, false)
		return cfg
	})
	register("foldSweepBass", func() Config { // a bass whose wave starts folded and closes in a quarter of a second, on every note
		cfg := newConfig("wav:OPFoldFMFB.wav|squareSweep")
		cfg.Steps = []Step{S(0, 0.1, 0, 2, 0.5), S(0, 0.1, 0, 2, 0.5), S(0, 0.1, 12, 2, 0.5), S(0, 0.1, 7, 2, 0.5)}
		cfg.PosEnv = *adsr.NewSetting(1.0, 2.0, 0.15, 260.0, 1.0, 200.0)
		cfg.PosEnvAmount = 0.3
		cfg.Cutoff, cfg.FilterEnvAmount, cfg.KeyTrack = 900, 1.5, 0.3
		cfg.fenv(1, 250, 0.3, 150)
		cfg.route(0, modmatrix.Velocity, "cutoff", 0.3) // a harder note opens the bass
		cfg.route(1, modmatrix.LFO2, "position", 0.12)  // and the fold drifts from one note to the next
		cfg.route(2, modmatrix.StepNum, "cutoff", 0.2)  // the higher steps are brighter
		cfg.LFO2Rate = 0.17
		cfg.Cutoff *= 0.6 // (the velocity route opens it by a third of its swing at the usual velocity)
		cfg.amp(3, 300, 0.9, 150)
		cfg.rc(true, true)
		return cfg
	})
	register("vsMorphPad", func() Config { // a pad of two sequences of different lengths, the lane of motion of the second moving the position and the filter
		cfg := newConfig("wav:VS Morph3.wav|pipe", "wav:DN Harm.wav|harmonium")
		cfg.Steps = stairs(0, 6, 0.1, 0.9, 0, 6, 1)
		cfg.StepsB = motion(stairs(1, 5, 0.2, 0.8, 12, 7, 1), 0, 0.6, 1, 0.4, 0.8)
		cfg.LevelB, cfg.Unison, cfg.Detune, cfg.Spread = 0.5, 4, 14, 1
		cfg.Cutoff = 3000
		cfg.route(0, modmatrix.MotionB, "position", 0.25)
		cfg.route(1, modmatrix.MotionB, "cutoff", 0.4)
		cfg.amp(1500, 800, 0.95, 2800)
		return cfg
	})
	register("harmBloomPad", func() Config { // a pad that blooms: the position opens through the note (the third envelope, slow) and ends brighter than it began
		cfg := newConfig("wav:DN Harm.wav|harmonium", "wav:Add Bell.wav|pipe")
		cfg.Steps = []Step{S(0, 0.2, 0, 8, 1), S(1, 0.3, 7, 8, 1), S(0, 0.5, 12, 8, 1), S(1, 0.4, 7, 8, 1)}
		cfg.Unison, cfg.Detune, cfg.Spread = 5, 16, 1
		cfg.Cutoff = 4500
		cfg.PosEnv = *adsr.NewSetting(1.0, 2500.0, 0.8, 1500.0, 1.0, 1200.0)
		cfg.PosEnvAmount = 0.5
		cfg.route(0, modmatrix.LFO1, "cutoff", 0.3)    // the filter breathes
		cfg.route(1, modmatrix.LFO2, "position", 0.15) // and the position wanders on top of the bloom
		cfg.route(2, modmatrix.PosEnv, "cutoff", 0.4)  // the bloom opens the filter with it
		cfg.route(3, modmatrix.Random, "detune", 0.15)
		cfg.LFO1Rate, cfg.LFO2Rate = 0.1, 0.07
		cfg.amp(1200, 800, 0.95, 2600)
		return cfg
	})
	register("pulsePhaseLead", func() Config { // a lead on a pulse table, each note biting for a moment and settling
		cfg := newConfig("wav:MS 20 Pulse2 PS1.wav|pwm", "pdSquare")
		for i, s := range []float64{0, 3, 5, 7, 10, 7, 5, 3} {
			cfg.Steps = append(cfg.Steps, S(0, 0.1+0.05*float64(i%4), s, 2, 0.8))
		}
		cfg.Unison, cfg.Detune, cfg.Spread = 3, 10, 0.8
		cfg.Cutoff = 4800
		cfg.PosEnv = *adsr.NewSetting(1.0, 3.0, 0.2, 350.0, 1.0, 250.0)
		cfg.PosEnvAmount = 0.3
		cfg.route(0, modmatrix.LFO1, "pitch", 0.004)     // a vibrato
		cfg.route(1, modmatrix.Velocity, "cutoff", 0.25) // a harder note is brighter
		cfg.route(2, modmatrix.StepNum, "position", 0.2) // and every step of the figure is on a further place of the table
		cfg.LFO1Rate = 5
		cfg.amp(8, 400, 0.85, 300)
		return cfg
	})
	register("terraBendPluck", func() Config { // a pluck that starts on a bright frame and settles to the soft end of its table
		cfg := newConfig("wav:Terra Bend+PD IcarusDenoise.wav|fmPiano")
		cfg.Steps = []Step{S(0, 0.9, 0, 2, 0.2), rest(1), S(0, 0.88, 7, 2, 0.2), rest(1), S(0, 0.92, 12, 2, 0.2), rest(2), S(0, 0.9, 5, 2, 0.2), rest(2)}
		cfg.PosEnv = *adsr.NewSetting(1.0, 14.0, 0.0, 500.0, 1.0, 300.0)
		cfg.PosEnvAmount = -0.3
		cfg.route(0, modmatrix.Velocity, "cutoff", 0.15)
		cfg.route(1, modmatrix.PosEnv, "cutoff", 0.25) // the strike is bright in the filter as well, and closes with the position
		cfg.route(2, modmatrix.Random, "position", 0.04)
		cfg.Cutoff = 2000
		cfg.amp(6, 700, 0.3, 500)
		cfg.rc(true, false)
		return cfg
	})
}
