package wavesequence

import (
	"github.com/almerlucke/genny/float/envelopes/adsr"
	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// Presets on the wav tables of the second batch (Karplus Strong, Prophet VS, Additive, Random Spectrum, Terra, Buchla 259). Each uses what the wave
// sequence has and the others do not: a second sequence with a lane of motion of its own, the third envelope that strikes or blooms the position, two
// tables that take turns. They are suggestions: they were made from the measured character of the tables (how bright each is at its places, how much
// it changes from frame to frame), and are kept if they sound right

func init() {
	register("stringBloom", func() Config { // strings that bloom: the position opens through each note, a pipe figure drifting against the string frames
		cfg := newConfig("wav:StringCp1.wav", "wav:Pipe1.wav")
		cfg.Steps = stairs(0, 4, 0.1, 0.8, 0, 8, 1)
		cfg.StepsB = motion(figure(1, 0.4, 6, 1, 12, 19, 16), 0, 0.5, 1)
		cfg.LevelB, cfg.Unison, cfg.Detune, cfg.Spread = 0.4, 4, 12, 1
		cfg.Cutoff = 3500
		cfg.PosEnv = *adsr.NewSetting(1.0, 1800.0, 0.8, 1200.0, 1.0, 900.0)
		cfg.PosEnvAmount = 0.35
		cfg.route(0, modmatrix.LFO1, "cutoff", 0.25)
		cfg.route(1, modmatrix.MotionB, "cutoff", 0.3) // the pipe figure opens the filter at its high notes
		cfg.route(2, modmatrix.Velocity, "cutoff", 0.2)
		cfg.route(3, modmatrix.PosEnv, "cutoff", 0.3)
		cfg.LFO1Rate = 0.09
		cfg.amp(900, 800, 0.95, 2400)
		return cfg
	})
	register("pipeBreathLead", func() Config { // a lead whose every note is a breath: the position opens and settles, a little vibrato behind it
		cfg := newConfig("wav:Pipe1.wav", "wav:StringCp1.wav")
		for i, s := range []float64{0, 3, 7, 10, 7, 3} {
			l := []float64{4, 2, 2, 4, 2, 2}[i]
			cfg.Steps = append(cfg.Steps, S(i%2, 0.2+0.08*float64(i), s+12, l, 0.8))
		}
		cfg.Unison, cfg.Detune, cfg.Spread = 2, 7, 0.8
		cfg.Cutoff = 4800
		cfg.PosEnv = *adsr.NewSetting(1.0, 140.0, 0.5, 600.0, 1.0, 400.0)
		cfg.PosEnvAmount = 0.35
		cfg.route(0, modmatrix.LFO1, "pitch", 0.003)
		cfg.route(1, modmatrix.Velocity, "cutoff", 0.25)
		cfg.route(2, modmatrix.StepNum, "position", 0.15)
		cfg.route(3, modmatrix.PosEnv, "cutoff", 0.3)
		cfg.LFO1Rate = 5.2
		cfg.amp(60, 500, 0.9, 500)
		return cfg
	})
	register("glassLattice", func() Config { // eight steps against five: two vector morph tables, each sequence with its own lane that moves the filter
		cfg := newConfig("wav:VS VMorph2.wav", "wav:VS VMorph5.wav")
		for i, s := range updown(pentaMaj, 12)[:8] {
			cfg.Steps = append(cfg.Steps, S(i%2, 0.1+0.1*float64(i), s, 1, 0.75))
		}
		cfg.StepsB = motion(figure(1, 0.5, 1.2, 0.75, 12, 19, 14, 24, 19), 0, 0.4, 0.8, 0.2, 1)
		cfg.LevelB, cfg.Unison, cfg.Detune, cfg.Spread = 0.7, 2, 6, 1
		cfg.Cutoff = 4800
		cfg.PosEnv = *adsr.NewSetting(1.0, 3.0, 0.0, 400.0, 1.0, 300.0)
		cfg.PosEnvAmount = 0.2
		cfg.route(0, modmatrix.MotionB, "cutoff", 0.35)
		cfg.route(1, modmatrix.StepPos, "cutoff", -0.3)
		cfg.route(2, modmatrix.LFO2, "levelB", 0.2)
		cfg.LFO2Rate = 0.08
		cfg.amp(2, 1500, 0.5, 1400)
		cfg.rc(true, false)
		return cfg
	})
	register("bellGarden", func() Config { // bells that ring through each other at moments that do not repeat (13 steps against 7), each struck on a brighter frame
		cfg := newConfig("wav:Add Synth5 IcarusBell.wav", "wav:Add Bell.wav")
		cfg.Steps = scatter(0, 13, 31, 0.1, 0.6, 2, 4, 0.8, 0.35, 0.5, 1, 12, 16, 19, 21, 24, 28)
		cfg.StepsB = scatter(1, 7, 32, 0.1, 0.5, 2.5, 5, 0.8, 0.3, 0.4, 0.8, 12, 19, 24, 28)
		cfg.LevelB, cfg.Unison, cfg.Detune, cfg.Spread = 0.6, 2, 5, 1
		cfg.Cutoff = 8000
		cfg.PosEnv = *adsr.NewSetting(1.0, 3.0, 0.0, 900.0, 1.0, 300.0)
		cfg.PosEnvAmount = 0.3
		cfg.route(0, modmatrix.LFO2, "levelB", 0.25)
		cfg.route(1, modmatrix.LFO1, "cutoff", 0.2)
		cfg.route(2, modmatrix.Random, "detune", 0.2)
		cfg.route(3, modmatrix.Velocity, "cutoff", 0.2)
		cfg.LFO1Rate, cfg.LFO2Rate = 0.07, 0.05
		cfg.amp(2, 3500, 0.4, 2200)
		cfg.rc(true, false)
		return cfg
	})
	register("colorWheel", func() Config { // a pad that is a different colour at every step: random spectra, nine steps against five, crossfaded
		cfg := newConfig("wav:RandomFFT3.wav", "wav:Terra Bend1.wav")
		pos := 0.0
		for i := range 9 {
			pos = float64(int(float64(i)*37)%100) / 100
			cfg.Steps = append(cfg.Steps, S(0, pos, 0, 4, 1))
		}
		cfg.Steps = motion(cfg.Steps, 0, 0.5, 1, 0.25, 0.75)
		cfg.StepsB = motion(stairs(1, 5, 0.1, 0.9, 12, 5, 1), 0, 0.3, 0.6, 1, 0.5)
		cfg.LevelB, cfg.Unison, cfg.Detune, cfg.Spread = 0.4, 3, 9, 1
		cfg.Cutoff = 3200
		cfg.PosEnv = *adsr.NewSetting(1.0, 1200.0, 0.8, 1000.0, 1.0, 800.0)
		cfg.PosEnvAmount = 0.2
		cfg.route(0, modmatrix.Motion, "cutoff", 0.35)
		cfg.route(1, modmatrix.MotionB, "position", 0.2)
		cfg.route(2, modmatrix.LFO1, "cutoff", 0.2)
		cfg.LFO1Rate = 0.1
		cfg.amp(1000, 800, 0.95, 2400)
		return cfg
	})
	register("metalPlate", func() Config { // a struck plate: a metallic table that starts bright and darkens as it rings, a few quiet echoes of another
		cfg := newConfig("wav:259E-G5.wav", "wav:Random Spectrum2.wav")
		cfg.Steps = []Step{S(0, 0.2, 0, 14, 0.9), S(0, 0.7, -12, 14, 0.9), rest(4)}
		cfg.StepsB = scatter(1, 5, 41, 0.1, 0.9, 3, 6, 0.7, 0.4, 0.3, 0.7, 12, 19, 24)
		cfg.Mode = OneShot
		cfg.LevelB, cfg.RateB, cfg.Unison, cfg.Detune, cfg.Spread = 0.25, 0.7, 2, 6, 1
		cfg.Cutoff, cfg.FilterEnvAmount = 2200, 1.5
		cfg.fenv(1, 1400, 0.1, 900)
		cfg.PosEnv = *adsr.NewSetting(1.0, 3.0, 0.0, 1800.0, 1.0, 600.0)
		cfg.PosEnvAmount = -0.3
		cfg.route(0, modmatrix.StepPos, "cutoff", -0.3)
		cfg.route(1, modmatrix.LFO2, "levelB", 0.2)
		cfg.route(2, modmatrix.Velocity, "cutoff", 0.25)
		cfg.LFO2Rate = 0.06
		cfg.amp(2, 6000, 0.3, 4000)
		cfg.rc(true, true)
		return cfg
	})
	register("dawnSub", func() Config { // a sub bass on a soft table that moves with the steps: every note opens on a brighter place and closes
		cfg := newConfig("wav:Add Synth2.wav")
		cfg.Steps = []Step{S(0, 0.1, 0, 4, 0.8), S(0, 0.3, 0, 4, 0.8), S(0, 0.5, 12, 4, 0.8), S(0, 0.2, 7, 4, 0.8)}
		cfg.Cutoff, cfg.KeyTrack, cfg.FilterEnvAmount = 700, 0.3, 1.2
		cfg.fenv(2, 300, 0.4, 200)
		cfg.PosEnv = *adsr.NewSetting(1.0, 2.0, 0.0, 320.0, 1.0, 200.0)
		cfg.PosEnvAmount = 0.3
		cfg.route(0, modmatrix.Velocity, "cutoff", 0.3)
		cfg.route(1, modmatrix.LFO2, "position", 0.1)
		cfg.route(2, modmatrix.StepNum, "position", 0.15)
		cfg.LFO2Rate = 0.13
		cfg.amp(4, 400, 0.9, 200)
		cfg.rc(true, true)
		return cfg
	})
	register("terraKeys", func() Config { // keys that play a gated figure on two digital tables, each hit struck on a brighter frame
		cfg := newConfig("wav:Terra CpxMod2.wav", "wav:Terra Bend1.wav")
		cfg.Steps = []Step{S(0, 0.1, 0, 2, 0.1), rest(1), S(1, 0.5, 7, 2, 0.1), rest(1), S(0, 0.3, 12, 2, 0.1), S(1, 0.7, 7, 1, 0.1), rest(1), S(0, 0.2, 5, 2, 0.1), rest(2)}
		cfg.Unison, cfg.Detune, cfg.Spread = 2, 8, 0.8
		cfg.Cutoff, cfg.FilterEnvAmount = 2200, 0.5
		cfg.fenv(12, 350, 0.3, 250)
		cfg.PosEnv = *adsr.NewSetting(1.0, 14.0, 0.0, 250.0, 1.0, 200.0)
		cfg.PosEnvAmount = 0.15
		cfg.route(0, modmatrix.Velocity, "cutoff", 0.15)
		cfg.route(1, modmatrix.StepPos, "cutoff", -0.25)
		cfg.route(2, modmatrix.Random, "position", 0.05)
		cfg.amp(6, 900, 0.3, 500)
		cfg.rc(true, true)
		return cfg
	})
	register("phasingPipes", func() Config { // one figure on two sequences, the second a little faster, its speed wobbling slowly: the pipe and the string drift apart
		cfg := newConfig("wav:Pipe1.wav", "wav:StringCp1.wav")
		for i, s := range []float64{0, 7, 12, 14, 12, 7, 2, 9} {
			cfg.Steps = append(cfg.Steps, S(i%2, 0.25+0.06*float64(i%4), s, 1.5, 1))
		}
		cfg.StepsB = append(cfg.StepsB, cfg.Steps...)
		cfg.LevelB, cfg.RateB, cfg.Unison, cfg.Detune, cfg.Spread = 0.9, 1.015, 2, 6, 1
		cfg.Cutoff = 5000
		cfg.PosEnv = *adsr.NewSetting(1.0, 500.0, 0.8, 800.0, 1.0, 500.0)
		cfg.PosEnvAmount = 0.2
		cfg.route(0, modmatrix.LFO2, "rateB", 0.005)
		cfg.route(1, modmatrix.LFO1, "cutoff", 0.2)
		cfg.route(2, modmatrix.Velocity, "cutoff", 0.2)
		cfg.LFO1Rate, cfg.LFO2Rate = 0.09, 0.05
		cfg.amp(90, 600, 0.9, 1200)
		return cfg
	})
	register("weaveStrings", func() Config { // three steps against four, a string against a bell, a lane of motion on each: the weave closes every thirty-six sixteenths
		cfg := newConfig("wav:StringCp1.wav", "wav:Add Synth5 IcarusBell.wav")
		cfg.Steps = motion([]Step{S(0, 0.3, 0, 3, 0.8), S(0, 0.5, 7, 3, 0.8), S(0, 0.4, 12, 3, 0.8)}, 0, 0.5, 1)
		cfg.StepsB = motion([]Step{S(1, 0.2, 12, 3, 0.8), S(1, 0.4, 19, 3, 0.8), S(1, 0.3, 16, 3, 0.8), S(1, 0.5, 24, 3, 0.8)}, 0, 0.3, 0.6, 1)
		cfg.LevelB, cfg.Unison, cfg.Detune, cfg.Spread = 0.8, 2, 7, 1
		cfg.Cutoff = 5000
		cfg.PosEnv = *adsr.NewSetting(1.0, 600.0, 0.8, 800.0, 1.0, 500.0)
		cfg.PosEnvAmount = 0.3
		cfg.route(0, modmatrix.Motion, "position", 0.2)
		cfg.route(1, modmatrix.MotionB, "cutoff", 0.3)
		cfg.route(2, modmatrix.Velocity, "cutoff", 0.2)
		cfg.amp(120, 500, 0.9, 1400)
		return cfg
	})
}
