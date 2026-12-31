package wavesequence

import (
	"math"

	"github.com/almerlucke/psalm/blocks/modmatrix"
)

// The matrix of the presets. Most of the presets were made with the sequence only, and sound the same from one second to the next; this is what moves
// them: slow LFOs on the filter and the place in the tables, a velocity that opens the filter, a random value a note that makes every note a little
// different, and, for the second sequence, what only this synth has: its level and its speed on slow LFOs. It is added when a preset is made (see
// register), to the slots the preset has not used

// add puts a route in the first slot that is free, and says whether there was one
func (c *Config) add(src modmatrix.Source, dest string, amount float64) bool {
	for i := range c.Mods {
		if c.Mods[i].Src == modmatrix.None {
			c.Mods[i] = modmatrix.Slot{Src: src, Dest: dest, Amount: amount}
			return true
		}
	}
	return false
}

// uses is whether a slot has the source
func (c *Config) uses(src modmatrix.Source) bool {
	for _, s := range c.Mods {
		if s.Src == src {
			return true
		}
	}
	return false
}

// lfo routes a slow LFO (1 or 2, rate in Hz) to a destination, keeping the rate the preset has for it if it already uses that LFO
func (c *Config) lfo(n int, rate float64, dest string, amount float64) {
	if n == 1 {
		if !c.uses(modmatrix.LFO1) {
			c.LFO1Rate = rate
		}
		c.add(modmatrix.LFO1, dest, amount)
		return
	}
	if !c.uses(modmatrix.LFO2) {
		c.LFO2Rate = rate
	}
	c.add(modmatrix.LFO2, dest, amount)
}

// bright makes a harder note brighter: the velocity opens the filter by amount (times six octaves), and the cutoff of the preset, made for a velocity of
// 0.8, is lowered so that it is as it was at that velocity
func (c *Config) bright(amount float64) {
	if c.add(modmatrix.Velocity, "cutoff", amount) { // (with no slot free the cutoff stays: nothing would open it again)
		c.Cutoff *= math.Exp2(-amount * 6 * 0.8)
	}
}

func names(n ...string) map[string]bool {
	m := map[string]bool{}
	for _, s := range n {
		m[s] = true
	}
	return m
}

// modulated says what to add to the presets by group, and what the rest get (see modulate)
var (
	padKinds  = names("driftingStringPad", "glassStepPad", "choirStepPad", "sweepPad", "bowedStringsBody", "gateChordPad", "breathingMotionPad", "phasingPad")
	bassKinds = names("growlBass", "octaveSubBass", "vowelWobbleBass", "reeseDriftBass", "eighthPulseBass", "arpBass", "squareHopBass", "phasingBass")
	leadKinds = names("pingPongLead", "growlLead", "syncSweepLead", "oohAahLead")
	keyKinds  = names("tineEPianoKeys", "harpPluckSeq", "clavStepKeys", "tableTurnsKeys", "rotaryOrganStep", "biteBrassSwell", "stutterPluck", "steelPan")
	bellKinds = names("tubularBells", "musicBoxBell", "celestaBells", "templeGong", "echoBellKeys", "churchBell", "gamelanPair", "windChimes", "phasingBells", "phasingGlass", "phasingMarimba")
	// the presets that have their own matrix (made for it) or that are the way they are: nothing is added
	leave = names("driftingClouds", "windInTrees", "phasingFigure", "phasingMallet",
		"icarusBellFigure", "foldSweepBass", "vsMorphPad", "harmBloomPad", "pulsePhaseLead", "terraBendPluck",
		"stringBloom", "pipeBreathLead", "glassLattice", "bellGarden", "colorWheel", "metalPlate", "dawnSub", "terraKeys", "phasingPipes", "weaveStrings") // (the wav table presets have their own)
)

// modulate adds the routes of a preset's group (the ones that have none of their own are given a slow movement of the position and a velocity)
func modulate(name string, c *Config) {
	if leave[name] {
		return
	}
	switch {
	case padKinds[name]:
		c.lfo(1, 0.17, "cutoff", 0.25)
		c.lfo(2, 0.11, "position", 0.12)
		c.add(modmatrix.Random, "detune", 0.1)
		c.bright(0.15)
	case bassKinds[name]:
		c.bright(0.2)
		switch name {
		case "reeseDriftBass":
			c.lfo(2, 0.2, "detune", 0.25)
		case "growlBass":
			c.lfo(2, 0.1, "rate", 0.08)
		case "vowelWobbleBass":
			c.lfo(2, 0.15, "position", 0.1)
		case "phasingBass":
		default:
			c.lfo(2, 0.13, "position", 0.08)
		}
	case leadKinds[name]:
		c.bright(0.15)
		c.lfo(2, 0.25, "position", 0.1)
		c.add(modmatrix.Random, "pitch", 0.004)
	case keyKinds[name]:
		c.bright(0.2)
		c.add(modmatrix.Random, "position", 0.06)
		c.lfo(2, 0.3, "position", 0.08)
	case bellKinds[name]:
		c.bright(0.2)
		c.add(modmatrix.Random, "detune", 0.1)
		c.lfo(1, 0.1, "cutoff", 0.15)
		if len(c.StepsB) > 0 {
			c.lfo(2, 0.09, "levelB", 0.25)
		}
	default:
		switch name {
		case "starfield":
			c.lfo(1, 0.05, "rate", 0.06)
			c.lfo(2, 0.07, "levelB", 0.3)
		case "waterDrops":
			c.lfo(2, 0.06, "levelB", 0.25)
			c.lfo(1, 0.09, "cutoff", 0.2)
		case "brook":
			c.lfo(1, 0.3, "position", 0.12)
			c.lfo(2, 0.13, "levelB", 0.2)
		case "gentleRain":
			c.lfo(2, 0.07, "levelB", 0.3)
			c.add(modmatrix.Random, "cutoff", 0.2)
		case "birdsong":
			c.add(modmatrix.Random, "pitch", 0.03)
			c.lfo(2, 0.11, "levelB", 0.2)
		case "distantThunder":
			c.lfo(1, 0.08, "cutoff", 0.2)
		case "shootingStar":
			c.bright(0.2)
		case "nightCrickets":
			c.lfo(2, 0.1, "rateB", 0.006)
		default: // the figures, morphs, chops, polymeters and ratchets: a velocity, and a slow move of the place in the table
			c.bright(0.15)
			c.lfo(2, 0.2, "position", 0.08)
		}
	}
}
