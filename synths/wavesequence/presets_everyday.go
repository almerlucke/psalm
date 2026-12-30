package wavesequence

import "github.com/almerlucke/psalm/blocks/modmatrix"

// Everyday sounds with a wave sequence inside: a bass that has a groove in its timbre, a pad that morphs, a key that breathes, a lead that sweeps. The
// motion is the sequence's (steps that crossfade in full, or a gate of levels), the pitch stays where the key is (an arpeggio excepted), and the
// filters are low and round: these are sounds to play, not figures

func init() {
	register("growlBass", func() Config { // a bass whose timbre has a rhythm: eight sixteenths, plain to rough, crossfaded
		cfg := newConfig("fm")
		for _, p := range []float64{0.1, 0.45, 0.2, 0.65, 0.15, 0.5, 0.3, 0.7} {
			cfg.Steps = append(cfg.Steps, S(0, p, 0, 1, 0.6))
		}
		cfg.Cutoff, cfg.FilterEnvAmount, cfg.KeyTrack = 650, 1.5, 0.3
		cfg.fenv(1, 220, 0.3, 150)
		cfg.amp(5, 300, 0.9, 120)
		cfg.rc(true, true)
		return cfg
	})
	register("octaveSubBass", func() Config { // a sub in eighths that hops an octave and a fifth, the wave a little brighter on the hops
		cfg := newConfig("squareSweep")
		cfg.Steps = []Step{S(0, 0.08, 0, 2, 0.3), S(0, 0.04, 0, 2, 0.3), S(0, 0.2, 12, 2, 0.3), S(0, 0.04, 0, 2, 0.3), S(0, 0.08, 0, 2, 0.3), S(0, 0.04, 7, 2, 0.3), S(0, 0.2, 12, 2, 0.3), S(0, 0.04, 0, 2, 0.3)}
		cfg.Cutoff, cfg.KeyTrack = 450, 0.2
		cfg.amp(5, 400, 1, 200)
		return cfg
	})
	register("vowelWobbleBass", func() Config { // the wobble is a formant moving through vowels in steps of a triplet
		cfg := newConfig("vowels", "pdSaw")
		for _, v := range []float64{0, 0.5, 0.25, 0.75, 0.1, 0.6} {
			cfg.Steps = append(cfg.Steps, S(0, v, 0, 4.0/3, 0.9))
		}
		cfg.Unison, cfg.Detune, cfg.Spread = 2, 10, 0.5
		cfg.Cutoff, cfg.KeyTrack = 900, 0.3
		cfg.amp(3, 300, 0.95, 150)
		return cfg
	})
	register("reeseDriftBass", func() Config { // a reese that swells every beat, and a second sequence that slowly changes its wave
		cfg := newConfig("pdSaw", "chorusSaw")
		cfg.Steps = []Step{S(0, 0.3, 0, 4, 1), S(0, 0.6, 0, 4, 1), S(0, 0.4, 0, 4, 1), S(0, 0.7, 0, 4, 1)}
		cfg.StepsB = stairs(1, 3, 0.2, 0.9, 0, 12, 1)
		cfg.LevelB, cfg.Unison, cfg.Detune, cfg.Spread = 0.45, 4, 24, 0.6
		cfg.Cutoff, cfg.Resonance, cfg.KeyTrack = 600, 0.1, 0.3
		cfg.amp(8, 300, 0.95, 250)
		return cfg
	})
	register("eighthPulseBass", func() Config { // a pulse bass in eighths: the rests and the waves are the groove
		cfg := newConfig("pwm", "pdSquare")
		cfg.Steps = []Step{S(0, 0.4, 0, 2, 0.3), S(0, 0.4, 0, 2, 0.3), S(1, 0.55, 12, 2, 0.3), rest(2), S(0, 0.4, 0, 2, 0.3), S(1, 0.3, 7, 2, 0.3), rest(2), S(0, 0.45, 10, 2, 0.3)}
		cfg.Cutoff, cfg.FilterEnvAmount = 450, 2
		cfg.fenv(1, 120, 0.1, 100)
		cfg.amp(4, 150, 0.9, 80)
		cfg.rc(true, true)
		return cfg
	})
	register("arpBass", func() Config { // a bass note that is a little arpeggio: 0, 12, 7, 12 in eighths
		cfg := newConfig("bowPoint")
		cfg.Steps = figure(0, 0.2, 2, 0.2, 0, 12, 7, 12)
		cfg.Cutoff, cfg.FilterEnvAmount, cfg.KeyTrack = 700, 2, 0.3
		cfg.fenv(1, 240, 0.4, 150)
		cfg.amp(3, 400, 0.85, 150)
		cfg.rc(true, true)
		return cfg
	})
	register("squareHopBass", func() Config { // a round square bass that hops: down a fourth, up an octave, in eighths
		cfg := newConfig("reed")
		cfg.Steps = []Step{S(0, 0.2, 0, 2, 0.4), S(0, 0.2, 0, 2, 0.4), S(0, 0.6, -5, 2, 0.4), S(0, 0.2, 0, 2, 0.4), S(0, 0.7, 12, 2, 0.4), S(0, 0.2, 0, 2, 0.4), S(0, 0.2, -5, 2, 0.4), S(0, 0.5, 0, 2, 0.4)}
		cfg.Cutoff, cfg.KeyTrack = 800, 0.3
		cfg.amp(5, 250, 0.9, 120)
		return cfg
	})
	register("driftingStringPad", func() Config { // a string pad whose wave moves in steps, two sequences against each other
		cfg := newConfig("bowPoint", "chorusSaw")
		cfg.Steps = stairs(0, 3, 0.1, 0.6, 0, 8, 1)
		cfg.StepsB = stairs(1, 4, 0.1, 0.7, 0, 6, 1)
		cfg.LevelB, cfg.Unison, cfg.Detune, cfg.Spread = 0.5, 5, 16, 1
		cfg.Cutoff = 2200
		cfg.amp(900, 500, 0.95, 1800)
		return cfg
	})
	register("glassStepPad", func() Config { // a glass pad that walks its frames up and back, a second sequence an octave up under it
		cfg := newConfig("pdDouble", "mallet")
		cfg.Steps = join(stairs(0, 4, 0.1, 0.7, 0, 4, 1), stairs(0, 2, 0.7, 0.3, 0, 4, 1))
		cfg.StepsB = []Step{S(1, 0.4, 12, 12, 1), S(1, 0.8, 7, 12, 1)}
		cfg.LevelB, cfg.Unison, cfg.Detune, cfg.Spread = 0.3, 3, 8, 1
		cfg.Cutoff = 4500
		cfg.amp(700, 500, 0.95, 2000)
		return cfg
	})
	register("choirStepPad", func() Config { // a choir pad that moves through the vowels, four beats to a vowel
		cfg := newConfig("vowels")
		for _, v := range []float64{0, 0.25, 0.5, 0.75, 0.5, 0.25} {
			cfg.Steps = append(cfg.Steps, S(0, v, 0, 16, 1))
		}
		cfg.Unison, cfg.Detune, cfg.Spread = 5, 14, 1
		cfg.Cutoff, cfg.KeyTrack = 3000, 0.4
		cfg.amp(800, 500, 0.95, 2000)
		return cfg
	})
	register("breathingMotionPad", func() Config { // the motion lane opens and closes the filter and the detune in steps, a beat and a half a step
		cfg := newConfig("pipe", "harmonium")
		cfg.Steps = motion(stairs(0, 4, 0.2, 0.8, 0, 6, 1), 0.1, 0.9, 0.3, 1)
		cfg.StepsB = []Step{S(1, 0.1, 12, 5, 1), S(1, 0.4, 12, 5, 1), S(1, 0.2, 7, 5, 1)}
		cfg.LevelB = 0.25
		cfg.route(0, modmatrix.Motion, "cutoff", 0.4)
		cfg.route(1, modmatrix.Motion, "detune", 0.3)
		cfg.Cutoff, cfg.Resonance = 1600, 0.1
		cfg.Unison, cfg.Detune, cfg.Spread = 5, 8, 1
		cfg.amp(1100, 500, 0.95, 2200)
		return cfg
	})
	register("gateChordPad", func() Config { // a pad chopped into sixteenths by the levels of its steps: no LFO or envelope does the gate
		cfg := newConfig("octaves")
		cfg.Steps = levels(figure(0, 0.35, 1, 0.3, make([]float64, 16)...), 1, 0, 0.6, 0, 1, 0.3, 0.6, 0.3)
		cfg.Unison, cfg.Detune, cfg.Spread = 4, 12, 1
		cfg.Cutoff = 2500
		cfg.amp(30, 300, 0.95, 400)
		return cfg
	})
	register("sweepPad", func() Config { // a pad whose wave sweeps up and back through eight places of the fm table, half a bar a step
		cfg := newConfig("wah")
		cfg.Steps = stairs(0, 8, 0.1, 0.8, 0, 4, 1)
		cfg.Mode = PingPong
		cfg.Unison, cfg.Detune, cfg.Spread = 3, 10, 0.9
		cfg.Cutoff = 1800
		cfg.amp(600, 500, 0.95, 1500)
		return cfg
	})
	register("bowedStringsBody", func() Config { // a bowed note whose body breathes between two string waves
		cfg := newConfig("noiseTilt", "selfFeedback", "harmonicWalk")
		cfg.Steps = stairs(1, 4, 0.2, 0.5, 0, 3, 1)
		cfg.Mode = PingPong
		cfg.Unison, cfg.Detune, cfg.Spread = 3, 9, 0.8
		cfg.Cutoff, cfg.KeyTrack = 2800, 0.4
		cfg.amp(60, 300, 0.95, 500)
		return cfg
	})
	register("pingPongLead", func() Config { // a lead that sweeps up and back through five places of the fold table, crossfaded
		cfg := newConfig("pdBend")
		cfg.Steps = stairs(0, 5, 0.15, 0.6, 0, 2, 1)
		cfg.Mode = PingPong
		cfg.Unison, cfg.Detune, cfg.Spread = 2, 11, 0.7
		cfg.Cutoff = 3500
		cfg.route(0, modmatrix.LFO1, "pitch", 0.012) // a slow vibrato
		cfg.LFO1Rate = 5.2
		cfg.amp(8, 200, 0.9, 250)
		return cfg
	})
	register("growlLead", func() Config { // a lead whose timbre goes to and fro in eighths, plain to rough
		cfg := newConfig("triFold")
		for _, p := range []float64{0.15, 0.55, 0.3, 0.7} {
			cfg.Steps = append(cfg.Steps, S(0, p, 0, 2, 0.7))
		}
		cfg.Unison, cfg.Detune, cfg.Spread = 2, 9, 0.6
		cfg.Cutoff = 3000
		cfg.route(0, modmatrix.LFO1, "pitch", 0.01)
		cfg.LFO1Rate = 5.2
		cfg.amp(8, 200, 0.9, 250)
		return cfg
	})
	register("syncSweepLead", func() Config { // the sync sweeps once at every note
		cfg := newConfig("sync", "pdSaw")
		cfg.Steps = join(stairs(0, 5, 0.6, 0.15, 0, 1, 0.9), []Step{S(1, 0.3, 0, 4, 0)})
		cfg.Mode = OneShot
		cfg.Unison, cfg.Detune = 2, 8
		cfg.Cutoff = 3500
		cfg.route(0, modmatrix.LFO1, "pitch", 0.01)
		cfg.LFO1Rate = 5.5
		cfg.amp(6, 200, 0.9, 200)
		return cfg
	})
	register("oohAahLead", func() Config { // a lead that opens from ooh to aah in the first beat of every note
		cfg := newConfig("vowels", "pdSaw")
		cfg.Steps = []Step{S(0, 0.95, 0, 2, 1), S(0, 0.6, 0, 2, 1), S(0, 0.05, 0, 4, 0)}
		cfg.Mode = OneShot
		cfg.Unison, cfg.Detune, cfg.Spread = 2, 7, 0.6
		cfg.Cutoff = 3500
		cfg.route(0, modmatrix.LFO1, "pitch", 0.012)
		cfg.LFO1Rate = 5
		cfg.amp(25, 200, 0.95, 350)
		return cfg
	})
	register("tineEPianoKeys", func() Config { // an electric piano whose tine breathes in eighths while the note dies away
		cfg := newConfig("tine", "fmPiano")
		cfg.Steps = []Step{S(0, 0.55, 0, 2, 1), S(1, 0.3, 0, 2, 1), S(0, 0.35, 0, 2, 1), S(1, 0.5, 0, 2, 1)}
		cfg.Unison, cfg.Detune = 2, 6
		cfg.Cutoff, cfg.FilterEnvAmount, cfg.KeyTrack = 2400, 1.5, 0.6
		cfg.fenv(1, 600, 0.3, 300)
		cfg.amp(5, 2200, 0.25, 500)
		cfg.rc(true, true)
		return cfg
	})
	register("harpPluckSeq", func() Config { // a harp arpeggio inside one note: 0, 7, 12, 16, 12, 7, plucked again by the filter
		cfg := newConfig("karplus")
		cfg.Steps = figure(0, 0.3, 2, 0.15, 0, 7, 12, 16, 12, 7)
		cfg.Cutoff, cfg.KeyTrack = 6500, 0.6
		cfg.amp(5, 3200, 0.45, 500)
		cfg.rc(true, false)
		return cfg
	})
	register("clavStepKeys", func() Config { // a clavinet that chops itself: eight sixteenths, the levels a funk pattern
		cfg := newConfig("hpSweep", "pdPulse")
		for i := range 8 {
			cfg.Steps = append(cfg.Steps, S(i%2, 0.85-0.2*float64(i%2), 0, 1, 0.3))
		}
		cfg.Steps = levels(cfg.Steps, 1, 0.35, 0.7, 0.35)
		cfg.Cutoff, cfg.FilterEnvAmount, cfg.KeyTrack = 2800, 1.5, 0.6
		cfg.fenv(1, 250, 0.4, 80)
		cfg.amp(3, 400, 0.75, 80) // (the gate of the levels makes it staccato: an envelope that dies away would hide the pattern)
		cfg.rc(true, true)
		return cfg
	})
	register("tableTurnsKeys", func() Config { // keys whose wave goes from the walsh table to ring fm and back, a beat each, crossfaded
		cfg := newConfig("golden", "fmPiano")
		cfg.Steps = []Step{S(0, 0.4, 0, 4, 1), S(1, 0.35, 0, 4, 1)}
		cfg.Unison, cfg.Detune = 2, 7
		cfg.Cutoff, cfg.KeyTrack = 2200, 0.5
		cfg.amp(25, 400, 0.85, 500)
		return cfg
	})
	register("rotaryOrganStep", func() Config { // an organ whose registration turns round in eighths, like a rotary speaker
		cfg := newConfig("noiseTilt", "drawbars")
		cfg.Steps = []Step{S(1, 0.3, 0, 2, 1), S(1, 0.7, 0, 2, 1), S(1, 0.5, 0, 2, 1), S(1, 0.9, 0, 2, 1)}
		cfg.Unison, cfg.Detune = 2, 5
		cfg.Cutoff, cfg.KeyTrack = 4500, 0.5
		cfg.amp(8, 200, 1, 80)
		return cfg
	})
	register("biteBrassSwell", func() Config { // a brass note whose wave swells and relaxes a beat at a time while the filter opens
		cfg := newConfig("fold", "saturate")
		cfg.Steps = []Step{S(1, 0.3, 0, 4, 1), S(1, 0.6, 0, 4, 1), S(1, 0.4, 0, 4, 1), S(1, 0.7, 0, 4, 1)}
		cfg.Unison, cfg.Detune, cfg.Spread = 3, 7, 0.7
		cfg.Cutoff, cfg.FilterEnvAmount, cfg.KeyTrack = 1200, 2, 0.5
		cfg.fenv(90, 400, 0.5, 250)
		cfg.amp(30, 200, 0.95, 280)
		return cfg
	})
	register("echoBellKeys", func() Config { // a bell that comes back: an octave up, a fifth, an octave, each softer, then silence
		cfg := newConfig("metalBar", "bell")
		cfg.Steps = join(levels(figure(0, 0.4, 2, 0.3, 0, 12, 7, 12), 1, 0.5, 0.35, 0.2), []Step{rest(8)})
		cfg.Mode = OneShot
		cfg.Unison, cfg.Detune, cfg.Spread = 2, 5, 0.8
		cfg.Cutoff, cfg.KeyTrack = 7000, 0.6
		cfg.amp(5, 4000, 0.5, 1500)
		cfg.rc(true, false)
		return cfg
	})
	register("stutterPluck", func() Config { // a plucked string that stutters 3 + 3 + 2 and rests, in one note
		cfg := newConfig("mallet")
		cfg.Steps = []Step{S(0, 0.3, 0, 2, 0.1), rest(1), S(0, 0.6, 0, 2, 0.1), rest(1), S(0, 0.4, 7, 2, 0.1), rest(4)}
		cfg.Cutoff, cfg.KeyTrack = 1800, 0.6
		cfg.amp(3, 1400, 0.25, 200)
		cfg.rc(true, false)
		return cfg
	})
}
