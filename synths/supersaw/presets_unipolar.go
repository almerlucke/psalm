package supersaw

import "github.com/almerlucke/psalm/blocks/modmatrix"

// The presets of this file use an LFO as a unipolar source (a slot with Unipolar: the LFO is taken as 0 to 1, so the setting is only
// moved one way from where it is set: a filter that only opens, a detune that only grows, a level that only dips).

// uni makes a slot unipolar
func uni(s modmatrix.Slot) modmatrix.Slot {
	s.Unipolar = true
	return s
}

func init() {
	Presets["unipolarWahSaw"] = UnipolarWahSaw
	Presets["unipolarTremSaw"] = UnipolarTremSaw
	Presets["unipolarRise"] = UnipolarRise
}

// UnipolarWahSaw is a wah on a supersaw: the filter rests dark and the first LFO only opens it, never below; the wheel speeds the wah
// up, the velocity and the key brighten it
func UnipolarWahSaw() Config {
	return Config{Detune: 0.2, Mix: 0.6, Stereo: 0.7, Cutoff: 400, Resonance: 0.35, KeyTrack: 0.6, LFORate: 0.9,
		AmpEnv: env(10, 300, 0.9, 250), Level: 0.7990,
		Mods: slots(uni(mod(modmatrix.LFO1, "cutoff", 0.35)), mod(modmatrix.Wheel, "lfoRate", 0.3),
			mod(modmatrix.Velocity, "cutoff", 0.2), mod(modmatrix.Key, "cutoff", 0.15))}
}

// UnipolarTremSaw is a supersaw with a tremolo that only dips: the level rests at full and the second LFO takes it down; the wheel
// widens the saws, the velocity and the key open the filter
func UnipolarTremSaw() Config {
	return Config{Detune: 0.25, Mix: 0.65, Stereo: 0.9, Cutoff: 2200, Resonance: 0.12, KeyTrack: 0.6, LFO2Rate: 5,
		AmpEnv: env(80, 300, 0.9, 400), Level: 1.1848,
		Mods: slots(uni(mod(modmatrix.LFO2, "level", -0.45)), mod(modmatrix.Wheel, "detune", 0.3),
			mod(modmatrix.Velocity, "cutoff", 0.2), mod(modmatrix.Key, "cutoff", 0.2))}
}

// UnipolarRise is a unison that breathes apart: the detune and the stereo width rest tight and the slow LFO only widens them, so
// the saws pull apart and come back together to one; the wheel opens the filter, the velocity and the key follow
func UnipolarRise() Config {
	return Config{Detune: 0.02, Mix: 0.8, Stereo: 0.2, Cutoff: 1500, Resonance: 0.1, KeyTrack: 0.6, LFORate: 0.15,
		AmpEnv: env(500, 400, 0.9, 1200), Level: 0.9495,
		Mods: slots(uni(mod(modmatrix.LFO1, "detune", 0.9)), uni(mod(modmatrix.LFO1, "stereo", 0.8)),
			mod(modmatrix.Wheel, "cutoff", 0.3), mod(modmatrix.Velocity, "cutoff", 0.15), mod(modmatrix.Key, "cutoff", 0.1))}
}
